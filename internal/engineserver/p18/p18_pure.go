package p18

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p17"
	"math"
	"unsafe"
)

func Fn151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, cs, b, a1, T, U, V, W, X, O, Y, au, ct, a2, cu, cv int32
	var cw, cx, p, a3, E, a4, C, w, x, D, cy, a5, cz, a6, a7, av int32
	var Z, cA, cB, cC, cD, aa, cE, cF, ab, a8, a9, ba, I, cG, cH, cI int32
	var cJ, cK, bb, bc, cL, cM, bd, aw, ax, P, be, cN, cO, bf, cP, bg int32
	var cQ, bh, bi, ac, ad, ae, af, ag, ah, ay, cR, az, aA, cS, bj, cT int32
	var cU, cV, bk, aB, aC, Q, bl, cW, cX, bm, cY, bn, cZ, bo, bp, g int32
	var i, j, c, f, ai, aj, bq, br, n, o, c0, c1, bs, c2, ak, J int32
	var c3, c4, d, bt, aD, c5, c6, c7, bu, bv, bw, bx, aE, c8, aF, aG int32
	var c9, da, db, dc, dd, de, R, aH, df, dg, dh, al, di, by, K, dj int32
	var dk, e, bz, aI, dl, dm, dn, bA, bB, bC, bD, aJ, do, aK, aL, dp int32
	var dq, S, aM, dr, ds, dt, am, du, dv, dw, dx, dy, dz, bE, dA, dB int32
	var dC, dD, bF, dE, y, r, s, z, q, bG, L, A, bH, dF, dG, dH int32
	var dI, aN, dJ, dK, dL, an, aO, dM, dN, dO, dP, dQ, dR, bI, aP, dS int32
	var dT, dU, bJ, bK, aQ, bL, bM, dV, aR, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4 int32
	var bN, N, ao, t, d5, F, d6, ap, aq, k, h, d7, bO, bP, d8, d9 float64
	var ea, bQ, eb, ec, bR, bS, bT, bU, aS, ed, ee, ef, bV, bW, bX, bY float64
	var bZ, b0, aT, eg, eh, ei, ej, ek, u, v, b1, el, b2, b3, b4, b5 float64
	var aU, em, en, eo float64
	var l, b6, ep, eq, er, es, et, b7, b8, eu, ev, b9, ca, ew, ex, ey int64
	var ez, cb, eA, eB, eC, eD, eE, eF, ar, eG, eH, eI, eJ, eK, aV, eL int64
	var as, eM, eN, eO, eP, eQ, eR, cc, eS, eT, cd, G, ce, cf, eU, eV int64
	var eW, eX, eY, cg, eZ, e0, aW, e1, e2, e3, aX, e4, e5, e6, e7, ch int64
	var H, ci, cj, e8, e9, fa, fb, fc, ck, fd, fe, ff, fg, aY, fh, fi int64
	var fj, aZ, cl, cm, fk, fl, fm, fn, fo, fp, cn, co, fq, fr, fs, ft int64
	var fu, fv, fw, at, fx, fy, fz, fA, fB, fC, fD, fE, cp, fF, fG, a0 int64
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, cq, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, cr int64
	_, _, _, _, _, _, _, _ = cK, cM, cN, cS, cV, cW, dy, dE
	B = 0
	bN = float64(0)
	cs = m.G0
	b = cs - 3200
	m.G0 = b
	a1 = -1
	N = bN
	T = B
	U = B
	V = B
	W = B
	X = B
	ao = bN
	O = B
	Y = B
	au = B
y:
	switch a1 + -1 {
	case 0:
		ap = N
		ac = T
		ad = U
		ae = V
		af = W
		ag = X
		aq = ao
		ah = O
		ay = au
		goto m
	case 1:
		k = N
		g = T
		i = U
		j = V
		c = W
		f = X
		h = ao
		ai = O
		aj = Y
		bq = au
		goto n
	default:
	}
	if 33030144 <= uint32(b+1104) {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ct-(b+1104)) < 131073 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = ao
	a2 = 1
	cu = O & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(cu)
	cv = Y & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(cv)
	Fn390(m, b+1104)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
o:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	p = cx + l1
	d5 = *(*float64)(unsafe.Add(a, uint32(p)+184))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(p)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d5
	a3 = 1
	E = Y & a3
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	a4 = O & a3
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(a4)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	C = b + 1064
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	w = p + 192
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	x = p + 184
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	D = b + 1080
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b6
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ep
	Fn1867(m, b+1040, b+616, 67504, 1069248)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = er
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(a4)
	a5 = b + 1072
	cz = 2
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[3]))))
	av = a6 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[5])))
	if uint32(cA) <= uint32(Z) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4]))) = Z + a7
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	cC = 7
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(Z)>>4)))) = uint8(cC)
	aa = Z
A:
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_convert_i32_u(aa)
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = cF + aa
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(cz)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cE)
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = 65536
	a8 = aa + 16
	a9 = 2147483647
	if uint32(a8) < uint32(a9) {
		goto B
	}
	ba = a9
C:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ba
	es = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = et
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1096)))
	b8 = 7
	I = base.B2i32(b7 == b8)
	F = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if b7 != b8 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto E
	}
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ev
	Fn1867(m, b+896, b+600, 68976, 1069320)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b9
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ez
	Fn529(m, b+880, b+584, 68976, b+568, 1052904, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cb
	d6 = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d6
	if cb != 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	Fn1758(m, 42, 67216)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 0 {
		goto I
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fZ
J:
	m.G0 = b + 3200
	return
a:
	dU = int32(m.ExcTag)
	fX = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dU == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	return
p:
	A = bG & 1
	if A != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
N:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	dF = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dF)
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fE
	Fn1867(m, b+688, b+120, 68976, 1052976)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+688))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.B2i32(dH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(el) != 0))
O:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(cp+-1) {
		goto P
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = v
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cq
	em = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = em
	if cq != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	dQ = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dQ)
	Fn1758(m, 42, 67216)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto g
R:
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = az + -1
	fB = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fB
	fC = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fC
	u = ap
	y = ac
	r = ad
	s = ae
	z = af
	q = ag
	v = aq
	bG = ah
	L = aA
	goto p
n:
	if bq != 0 {
		goto S
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	br = 1
	n = aj & br
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	o = ai & br
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	Fn1170(m, b+992, b+472, b+456)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(g))) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	d7 = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d7
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eK
	Fn1867(m, b+832, b+440, 67512, 1069464)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aV
	eL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eL
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_wrap_i64(aV) == 7 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
U:
	*(*int64)(unsafe.Add(a, uint32(g))) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bO
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eR
	Fn1166(m, b+800, b+424, b+408, b+392, b+376)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
V:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	ak = base.I32_wrap_i64(cc)
	if ak != 33 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eT
	J = b + 784
	c3 = 0
	c4 = m.G0
	d = c4 - 48
	m.G0 = d
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*float64)(unsafe.Add(a, uint32(b+360)))
	aD = bt + base.I32_trunc_sat_f64_u(d8)
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c5 == c3 {
		goto X
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if c6 != 0 {
		goto Y
	}
X:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cd
b:
	cf = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cf
	eU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eU
	bu = base.I32_wrap_i64(cf)
	if bu == 33 {
		goto Z
	}
	if bu != 6 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665131079630323712
r:
	m.G0 = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	eX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eY
	bv = b + 344
	bw = 7664
	bx = 6
	cg = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	if cg&-129 == 67 {
		goto ab
	}
	R = 0
c:
	bQ = base.F64_convert_i32_s(R)
ac:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bQ
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e0
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_eq(eb, float64(0)) != 0 {
		goto ad
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.B2i32(cc&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ec) != 0))
ad:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aW
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e1
	if 1 < uint64(aW+-1) {
		goto ae
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto s
	}
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aY
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fh
	if 1 < uint64(aY+-1) {
		goto af
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto t
	}
d:
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = dx + -1
ag:
	*(*int32)(unsafe.Add(a, _consts[7])) = bF + -1
	u = k
	y = g
	r = i
	s = j
	z = c
	q = f
	v = h
	bG = ai
	L = aj
	goto p
m:
	cR = 0
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = base.B2i32(ay == cR)
	if ay != 0 {
		goto R
	}
	cS = 0
	bj = az + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = bj
	cT = *(*int32)(unsafe.Add(a, _consts[10]))
	if az < cT {
		bn = bj
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = aq
	cU = ah & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(cU)
	cV = 0
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	if bk <= aB {
		bl = aB
		goto ah
	}
	aC = aB
ai:
	if aC != 0 {
		goto aj
	}
	Q = 8
ak:
	if Q < bk {
		aC = Q
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = Q
	bl = Q
ah:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[11]))
	bm = Fn386(m, cX, bl*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = bm
	if bm != 0 {
		goto al
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cD = Fn1760(m, a7, 7)
	a = m.M
	aa = cD
	goto A
B:
	ba = a8
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
	goto F
G:
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eD
	Fn529(m, b+864, b+552, 67504, b+536, 1069392, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = 0
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	bc = bb + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = bc
	eE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eF
	cL = *(*int32)(unsafe.Add(a, _consts[10]))
	if bb < cL {
		bg = bc
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(E)
	cM = 0
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	if bd <= aw {
		be = aw
		goto am
	}
	ax = aw
an:
	if ax != 0 {
		goto ao
	}
	P = 8
ap:
	if P < bd {
		ax = P
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = P
	be = P
am:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[11]))
	bf = Fn386(m, cO, be*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = bf
	if bf != 0 {
		goto aq
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cQ = *(*int32)(unsafe.Add(a, _consts[11]))
	bh = cQ + bg*164 + -164
	bi = b + 636
	if bi == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ap = F
	ac = C
	ad = w
	ae = x
	af = p
	ag = D
	aq = t
	ah = I
	ay = 0
	goto m
aq:
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = cP
	goto v
ao:
	P = ax << 1
	goto ap
ar:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cZ = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = cZ + bn*164 + -164
	bp = b + 636
	if bp == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	k = ap
	g = ac
	i = ad
	j = ae
	c = af
	f = ag
	h = aq
	ai = ah
	aj = aA
	bq = 0
	goto n
al:
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	bn = cY
	goto u
aj:
	Q = aC << 1
	goto ak
as:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(g))) = fw
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = dz + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	ek = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ek
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	bE = 1
	dA = aj & bE
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dA)
	dB = ai & bE
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(dB)
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	fz = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fz
	fA = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fA
	Fn1159(m, b+704, b+520, b+504, b+488)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = dD
	goto ag
T:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	bs = base.I32_trunc_sat_f64_u(bO)
	if bs != 0 {
		goto at
	}
	bP = float64(0)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bP
	if bs == 0 {
		goto V
	}
	goto U
at:
	bP = float64(1)
	goto au
W:
	bQ = base.F64_convert_i32_u(base.B2i32(2 < uint32(ak&-5)) & base.B2i32(ak&-129 != 67))
	goto ac
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	G = *(*int64)(unsafe.Add(a, uint32(bt+c7)))
	if G == 0 {
		ce = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ce
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ce
		goto b
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
		goto b
	}
	if G&4398046511104 != 0 {
		Fn1739(m, d+32, G)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665148671816368128
	goto r
Z:
	eV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eW
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	d9 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d9))
	goto r
ab:
	ea = *(*float64)(unsafe.Add(a, uint32(bv)))
	aE = base.I32_trunc_sat_f64_u(ea)
	if bw == aE {
		R = 1
		goto c
	}
	c8 = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = aF + aE
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c9 != bx {
		goto av
	}
	if cg == 195 {
		goto aw
	}
	da = Fn1848(m, bw, aE, bx)
	a = m.M
	R = da
	goto c
av:
	R = c8
	goto c
aw:
	db = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	dd = *(*int32)(unsafe.Add(a, uint32(aG+6)))
	de = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[13])))
	R = base.B2i32(db == dc) & base.B2i32(dd == de)
	goto c
s:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e5
	Fn1867(m, b+976, b+312, 31320, 1069536)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if by != 33 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e7
	K = b + 768
	dj = 0
	dk = m.G0
	e = dk - 48
	m.G0 = e
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = *(*float64)(unsafe.Add(a, uint32(b+296)))
	aI = bz + base.I32_trunc_sat_f64_u(ed)
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dl == dj {
		goto ay
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if dm != 0 {
		goto az
	}
ay:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ch
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ch
e:
	cj = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cj
	e8 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = e8
	bA = base.I32_wrap_i64(cj)
	if bA == 33 {
		goto aA
	}
	if bA != 6 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665131079630323712
w:
	m.G0 = e + 48
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	fb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fc
	bB = b + 280
	bC = 7648
	bD = 8
	ck = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	if ck&-129 == 67 {
		goto aC
	}
	S = 0
f:
	bW = base.F64_convert_i32_s(S)
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bW
	goto i
ae:
	if aW == 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e3
	aH = b + 328
	aX = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if aX != 1 {
		goto aE
	}
	bT = *(*float64)(unsafe.Add(a, uint32(aH)))
	bU = float64(0)
	al = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
j:
	if al == 0 {
		goto i
	}
	goto s
aE:
	aS = *(*float64)(unsafe.Add(a, uint32(aH)))
	if aX&-129 == 67 {
		df = 0
		dg = *(*int32)(unsafe.Add(a, _consts[1]))
		dh = *(*int32)(unsafe.Add(a, uint32(dg+base.I32_trunc_sat_f64_u(aS))))
		al = base.B2i32(dh != df)
		goto j
	}
	if aX == 4 {
		al = base.F64_ne(aS, float64(0))
		goto j
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(aS) != 0)
	goto j
ax:
	if by == 6 {
		goto aF
	}
	bV = float64(0)
aG:
	bW = bV
	goto aD
az:
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	H = *(*int64)(unsafe.Add(a, uint32(bz+dn)))
	if H == 0 {
		ci = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ci
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ci
		goto e
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
		goto e
	}
	if H&4398046511104 != 0 {
		Fn1739(m, e+32, H)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto e
aB:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665148671816368128
	goto w
aA:
	e9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fa
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	ee = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ee))
	goto w
aC:
	ef = *(*float64)(unsafe.Add(a, uint32(bB)))
	aJ = base.I32_trunc_sat_f64_u(ef)
	if bC == aJ {
		S = 1
		goto f
	}
	do = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = aK + aJ
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dp != bD {
		goto aH
	}
	if ck == 195 {
		goto aI
	}
	dq = Fn1848(m, bC, aJ, bD)
	a = m.M
	S = dq
	goto f
aH:
	S = do
	goto f
aI:
	fd = *(*int64)(unsafe.Add(a, uint32(aL+4)))
	fe = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	ff = *(*int64)(unsafe.Add(a, uint32(aL+4)))
	fg = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	S = base.B2i32(fd == fe) & base.B2i32(ff == fg)
	goto f
aF:
	bV = float64(1)
	goto aG
t:
	if ak != 32 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cl
	eg = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = eg
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	eh = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = eh
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	fn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cm
	Fn734(m, b+752, b+168, b+152, b+136)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto d
af:
	if aY == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fj
	aM = b + 264
	aZ = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if aZ != 1 {
		goto aK
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(aM)))
	b0 = float64(0)
	am = base.F64_gt(bZ, b0) | base.F64_lt(bZ, b0)
k:
	if am == 0 {
		goto d
	}
	goto t
aK:
	aT = *(*float64)(unsafe.Add(a, uint32(aM)))
	if aZ&-129 == 67 {
		dr = 0
		ds = *(*int32)(unsafe.Add(a, _consts[1]))
		dt = *(*int32)(unsafe.Add(a, uint32(ds+base.I32_trunc_sat_f64_u(aT))))
		am = base.B2i32(dt != dr)
		goto k
	}
	if aZ == 4 {
		am = base.F64_ne(aT, float64(0))
		goto k
	}
	am = base.B2i32(base.I32_trunc_sat_f64_u(aT) != 0)
	goto k
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fp
	Fn1867(m, b+960, b+248, 31320, 1255080)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = c
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cn
	ei = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ei
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = co
	ej = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ej
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = h
	fq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cn
	fv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	Fn1166(m, b+736, b+232, b+216, b+200, b+184)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto d
M:
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	bH = base.I32_trunc_sat_f64_u(u)
	if bH != 0 {
		goto aL
	}
	b1 = float64(0)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = b1
	if bH == 0 {
		goto O
	}
	goto N
aL:
	b1 = float64(1)
	goto aM
q:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fI
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	aO = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fK
	Fn1867(m, b+672, b+88, 68976, 1053048)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fM
	dN = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if dN != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aO)
	Fn1758(m, 42, 67216)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto g
P:
	if cp == 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	dI = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(dI)
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	aN = b + 104
	a0 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if a0 != 1 {
		goto aO
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(aN)))
	b5 = float64(0)
	an = base.F64_gt(b4, b5) | base.F64_lt(b4, b5)
l:
	if an == 0 {
		goto h
	}
	goto q
aO:
	aU = *(*float64)(unsafe.Add(a, uint32(aN)))
	if a0&-129 == 67 {
		dJ = 0
		dK = *(*int32)(unsafe.Add(a, _consts[1]))
		dL = *(*int32)(unsafe.Add(a, uint32(dK+base.I32_trunc_sat_f64_u(aU))))
		an = base.B2i32(dL != dJ)
		goto l
	}
	if a0 == 4 {
		an = base.F64_ne(aU, float64(0))
		goto l
	}
	an = base.B2i32(base.I32_trunc_sat_f64_u(aU) != 0)
	goto l
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	Fn529(m, b+656, b+72, 68976, b+56, 1069608, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto h
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	bI = 1
	aP = L & bI
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	fR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fU
	Fn529(m, b+640, b+40, 67504, b+24, 1069680, bI)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if aP != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+3159)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+3158)) = uint8(aP)
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	Fn1756(m, b+8)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto g
K:
	bJ = int32(fX)
	m.G0 = b
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = b + 636
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bM == 0 {
		goto x
	}
	if bL == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dV == bL {
		goto aP
	}
	aR = 0
aQ:
	if aR != 0 {
		en = *(*float64)(unsafe.Add(a, uint32(b)+3192))
		dW = *(*int32)(unsafe.Add(a, uint32(b)+3188))
		dX = *(*int32)(unsafe.Add(a, uint32(b)+3184))
		dY = *(*int32)(unsafe.Add(a, uint32(b)+3180))
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+3176))
		d0 = *(*int32)(unsafe.Add(a, uint32(b)+3172))
		eo = *(*float64)(unsafe.Add(a, uint32(b)+3160))
		d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3159)))
		d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3158)))
		a1 = aR
		N = eo
		T = d0
		U = dZ
		V = dY
		W = dX
		X = dW
		ao = en
		O = d1
		Y = d2
		au = bK
		goto y
	}
	Fn22(m, aQ, bK)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	aR = bM
	goto aQ
I:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto J
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ce, b, cf, cg, av, ch, ci, N, cj, ck, cl, aw, ax, ay, O, u int32
	var cm, cn, co, o, v, az, cp, aA, cq, P, aB, aC, cr, cs, aD, ct int32
	var cu, cv, cw, d, aE, p, aF, w, cx, cy, cz, cA, cB, cC, x, cD int32
	var cE, cF, cG, cH, cI, cJ, aG, Q, y, R, cK, aH, aI, S, T, U int32
	var h, i, V, W, cL, cM, cN, aJ, cO, cP, cQ, cR, cS, X, cT, cU int32
	var cV, z, Y, cW, cX, cY, A, cZ, c0, c1, c2, c3, Z, c4, c5, c6 int32
	var B, c7, c8, c9, da, db, n, dc, e, aK, aL, dd, aa, de, aM, aN int32
	var aO, j, df, dg, dh, aP, di, dj, dk, dl, aQ, aR, aS, ab, dm, ac int32
	var ad, dn, do, q, aT, aU, aV, ae, dp, aW, aX, dq, dr, af, ag, ah int32
	var aY, aZ, a0, a1, ai, C, ds, a2, dt, du, dv, dw, dx, a3, a4, a5 int32
	var aj, D, dy, dz, dA, E, F, dB, dC, dD, dE, a6, dF, dG, dH, dI int32
	var a7, a8, a9, ak, G, dJ, dK, dL, r, H, ba, dM, bb, dN, al, bc int32
	var bd, dO, dP, be, dQ, dR, dS, dT, dU int32
	var c, dV, I, dW, dX, dY, dZ, d0, d1, bf, bg, d2, d3, d4, d5, d6 int64
	var d7, bh, bi, bj, bk, bl, J, bm, bn, d8, d9, ea, eb, ec, ed, ee int64
	var ef, bo, bp, eg, eh, ei, ej, am, bq, ek, br, bs, el, em, en, eo int64
	var k, bt, bu, ep, eq, er, es, et, eu, bv, ev, ew, an, ex, ey, bw int64
	var ez, eA, bx, eB, eC, ao, by, bz, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, bA, bB, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, bC, e5, e6, ap, e7, e8, s, bD, e9, fa int64
	var fb, fc, fd, fe, l, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, bE, bF, fy, bG, fz, fA, fB, fC int64
	var fD, fE, fF, bH, fG, fH, bI, fI, fJ, fK, fL, fM, fN, bJ, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var bK, bL, bM, f6, f7, f8, f9, ga, bN, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, bO, bP, bQ, bR, gk, gl, gm, gn, gp, gq, gr, gs, gt, K int64
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, aq, ar, gD, gE, gF, gG, gH int64
	var gI, bS, bT, bU, bV, bW, L, bX, bY, gJ, gK, gL, gM, gN, bZ, b0 int64
	var gO, gP, gQ, gR, gS, gT int64
	var gU, f, gV, gW, gX, gY, gZ, b1, b2, b3, b4, as, g0, b5, b6, b7 float64
	var b8, at, b9, ca, cb, cc, au, g1, g2, cd, g3, t, g4, g5, g6, g7 float64
	var g8, g9, g float64
	_, _ = cz, cG
	ce = m.G0
	b = ce - 3520
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cf-(b+1472)) < 131073 {
		goto s
	}
	Fn390(m, b+1472)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
s:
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
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	if I == c {
		goto t
	}
	gU = *(*float64)(unsafe.Add(a, uint32(l0)))
	av = base.I32_trunc_sat_f64_u(gU)
	if I != 7 {
		goto G
	}
	if av == 0 {
		goto t
	}
G:
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dX
	Fn223(m, b+1456, l1, b+1152)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if base.I32_wrap_i64(I) != 72 {
		goto H
	}
	ci = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*int32)(unsafe.Add(a, uint32(N+av)+12))
	if cj == ci {
		goto I
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d1
	Fn1867(m, b+1408, b+1072, 68168, 1186248)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bf
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d2
	Fn1159(m, b+1296, b+1056, b+1040, b+1024)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
J:
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gV
	d = N
K:
	am = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = am
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = bq
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = am
	aE = 0
	bs = br & 4294967295
	if bs != am {
		x = aE
		goto h
	}
	gW = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = base.I32_trunc_sat_f64_u(gW)
	aF = d + p
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+6)))
	if w == 0 {
		x = p
		goto h
	}
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = em
	cx = Fn826(m, b+960)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		x = p
		goto h
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = *(*int32)(unsafe.Add(a, _consts[15]))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cA+cB+w*24)+22)))
	if cC == 0 {
		goto L
	}
	x = p
h:
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eo
	Fn846(m, b+1456, b+944)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gX))))
	aG = aE
	Q = x
	y = 65536
	R = cE
M:
	cK = *(*int32)(unsafe.Add(a, _consts[16]))
	if R == 0 {
		goto N
	}
	aH = d + l1
	aI = d + Q
	gY = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = base.I32_trunc_sat_f64_u(gY)
	T = d + S
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = aG + d + 9
	i = 0
	V = d
O:
	if y != 65536 {
		goto P
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	W = d + base.I32_trunc_sat_f64_u(gZ)
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cL) <= uint32(i) {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(cM) <= uint32(i) {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	k = *(*int64)(unsafe.Add(a, uint32(V+cN)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = k
j:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eq
R:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+6)))
	if y == cQ {
		goto d
	}
	if bs != 7 {
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, _consts[16]))
	if cR == cK {
		goto d
	}
S:
	er = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eu
	Fn713(m, b+1264, b+928, b+912)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(bv+-1) {
		goto T
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto d
	}
b:
	a2 = i + 1
	if R != a2 {
		h = h + 12
		i = a2
		V = V + 8
		goto O
	}
N:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f1
	Fn217(m, b+1296, l1, b+416, b+400)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if du != 72 {
		goto U
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(g7))+12))
	if dv == 0 {
		goto V
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f5
	Fn1867(m, b+1296, b+320, 68168, 1186392)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g8
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bL
	bM = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f7
	Fn1159(m, b+1296, b+304, b+288, b+272)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ga
W:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gh
X:
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gs
	Fn125(m, b+1296, l1, b+224, b+208, b+192)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if gt&4294967167 != 67 {
		goto Y
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = K
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gu
	if K == 0 {
		goto u
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	a6 = base.I32_trunc_sat_f64_u(g9)
	if K != 7 {
		goto Z
	}
	if a6 == 0 {
		goto u
	}
Z:
	gv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gw
	Fn252(m, b+1296, l1, b+176)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gy
	if base.I32_wrap_i64(K) != 72 {
		goto aa
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d+a6)+12))
	if dG == 0 {
		goto ab
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gC
	Fn1867(m, b+1296, b+96, 68168, 1186464)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	Fn1159(m, b+1424, b+80, b+64, b+48)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
ac:
	m.G0 = b + 3520
	return
a:
	return
t:
	Fn1758(m, 42, 68032)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ef
	Fn1867(m, b+1344, b+1136, 68168, 1280640)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bp
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eg
	Fn1159(m, b+1440, b+1120, b+1104, b+1088)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	d = cw
	goto K
I:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ax = 72
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	O = aw * 12
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(cm) <= uint32(u) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = u + ay
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(u)>>4)))) = uint8(ax)
	o = u
ae:
	v = N + o
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d7
	az = b + 1008
	f = *(*float64)(unsafe.Add(a, uint32(az)))
	bh = *(*int64)(unsafe.Add(a, uint32(az)+8))
	bi = bh + -1
	if 3 < uint64(bi) {
		goto k
	}
	switch base.I32_wrap_i64(bi) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto af
	}
	bj = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bj) {
		goto ag
	}
	bk = bj
ah:
	J = bk
w:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = cs + o
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	if J == 0 {
		goto ai
	}
	bm = J
aj:
	*(*int64)(unsafe.Add(a, uint32(aD+cr)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(o)
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d8
	Fn804(m, b+1296, b+992, b+976)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto J
ad:
	co = Fn1760(m, ay, ax)
	a = m.M
	o = co
	goto ae
k:
	J = bh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto w
af:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto k
	}
ak:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	aC = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
al:
	J = base.I64_extend_i32_u(aC) | -2212217395085312
	goto w
ag:
	bk = 9221120237041090560
	goto ah
x:
	cp = 0
	aA = Fn1738(m, cp, 4)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aA + cq
	bl = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(f, float64(0))
	if uint64(bl) < 4294967296 {
		goto am
	}
	aB = 2
an:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aB
	aC = aA
	goto al
am:
	aB = 1
	goto an
ai:
	bm = -2243003720663040
	goto aj
L:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = *(*int32)(unsafe.Add(a, _consts[15]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH+cI+w*24)+8))
	aG = cJ + 8
	Q = p
	y = w
	R = cF
	goto M
i:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bu
	goto j
P:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if cO&4 == 0 {
		goto b
	}
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bt == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bt
	cP = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(cP)
	goto R
Q:
	if k&4398046511104 != 0 {
		aJ = b + 1296
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
d:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ey
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+32)))
	g0 = *(*float64)(unsafe.Add(a, uint32(aH)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bw
	if bw != 6 {
		goto ao
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eA
	Fn993(m, b+1248, b+800)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(bx+-1) {
		goto ap
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto y
	}
z:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eX
	Fn1159(m, b+1296, b+688, b+672, b+656)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e2
aq:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e4
ar:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bC+-1) {
		goto as
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto A
	}
	goto b
T:
	if bv == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ew
	X = b + 896
	an = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if an != 1 {
		goto at
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(X)))
	b4 = float64(0)
	z = base.F64_gt(b3, b4) | base.F64_lt(b3, b4)
l:
	if z == 0 {
		goto b
	}
	goto d
at:
	as = *(*float64)(unsafe.Add(a, uint32(X)))
	if an&-129 == 67 {
		cT = 0
		cU = *(*int32)(unsafe.Add(a, _consts[1]))
		cV = *(*int32)(unsafe.Add(a, uint32(cU+base.I32_trunc_sat_f64_u(as))))
		z = base.B2i32(cV != cT)
		goto l
	}
	if an == 4 {
		z = base.F64_ne(as, float64(0))
		goto l
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(as) != 0)
	goto l
ao:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eM
	Fn1867(m, b+1312, b+880, 66696, 1280712)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eR
	Fn1166(m, b+1296, b+864, b+848, b+832, b+816)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eW
	goto ar
y:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	Fn1867(m, b+1328, b+768, 66696, 1186320)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eH
	Fn1166(m, b+1392, b+752, b+736, b+720, b+704)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aq
ap:
	if bx == 0 {
		goto z
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eC
	Y = b + 784
	ao = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if ao != 1 {
		goto au
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(Y)))
	b8 = float64(0)
	A = base.F64_gt(b7, b8) | base.F64_lt(b7, b8)
m:
	if A == 0 {
		goto z
	}
	goto y
au:
	at = *(*float64)(unsafe.Add(a, uint32(Y)))
	if ao&-129 == 67 {
		cW = 0
		cX = *(*int32)(unsafe.Add(a, _consts[1]))
		cY = *(*int32)(unsafe.Add(a, uint32(cX+base.I32_trunc_sat_f64_u(at))))
		A = base.B2i32(cY != cW)
		goto m
	}
	if ao == 4 {
		A = base.F64_ne(at, float64(0))
		goto m
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto m
A:
	if U == 72 {
		goto av
	}
	if U != 7 {
		goto aw
	}
	if Q != S {
		goto c
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+6)))
	if y != c7 {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if c8 != base.I32_trunc_sat_f64_u(g1) {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c9 != da {
		goto c
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if db&1 != 0 {
		goto c
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e8
	n = b + 1296
	dc = m.G0
	e = dc - 48
	m.G0 = e
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	g2 = *(*float64)(unsafe.Add(a, uint32(b+576)))
	aL = aK + base.I32_trunc_sat_f64_u(g2)
	dd = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aa = aK + dd
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+6)))
	if de != 0 {
		goto ax
	}
	aM = aa + i*20
	cd = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	if s != 58 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = s
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bD
	*(*int64)(unsafe.Add(a, uint32(e))) = bD
	Fn1847(m, e+32, e)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = fa
B:
	m.G0 = e + 48
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fd
az:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if bH == 0 {
		goto b
	}
	if bH != 7 {
		goto aA
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(g4) == 0 {
		goto b
	}
aA:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fH
	aQ = b + 496
	aR = 69144
	aS = 8
	bI = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if bI&-129 == 67 {
		goto aB
	}
	q = 0
e:
	if q != 0 {
		goto aC
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fN
	aT = b + 480
	aU = 80520
	aV = 23
	bJ = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if bJ&-129 == 67 {
		goto aD
	}
	C = 0
n:
	if C == 0 {
		goto aE
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fP
	goto b
as:
	if bC == 0 {
		goto b
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e6
	Z = b + 640
	ap = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if ap != 1 {
		goto aF
	}
	cb = *(*float64)(unsafe.Add(a, uint32(Z)))
	cc = float64(0)
	B = base.F64_gt(cb, cc) | base.F64_lt(cb, cc)
o:
	if B == 0 {
		goto b
	}
	goto A
aF:
	au = *(*float64)(unsafe.Add(a, uint32(Z)))
	if ap&-129 == 67 {
		c4 = 0
		c5 = *(*int32)(unsafe.Add(a, _consts[1]))
		c6 = *(*int32)(unsafe.Add(a, uint32(c5+base.I32_trunc_sat_f64_u(au))))
		B = base.B2i32(c6 != c4)
		goto o
	}
	if ap == 4 {
		B = base.F64_ne(au, float64(0))
		goto o
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	goto o
f:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fF
	goto az
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bF
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fy
	if base.I32_wrap_i64(bF) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(S)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fz
	Fn1040(m, b+1296, b+592, j)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fB
aG:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fD
	goto f
p:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bE
	goto g
c:
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fv
	Fn1160(m, b+1296, b+560, b+544)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fx
	goto f
aw:
	if U&-129 != 67 {
		goto c
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if fl != 1 {
		goto c
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fp
	Fn584(m, b+1296, b+528, b+512)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fr
	goto f
av:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if fe != 1 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto C
	}
	j = base.I32_trunc_sat_f64_u(t)
aH:
	if 2147483646 < uint32(j) {
		goto D
	}
	if base.F64_ne(t, base.F64_convert_i32_u(j)) != 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(df) <= uint32(j) {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dg) <= uint32(j) {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+dh+j<<3)))
	if l == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(l) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = l
	goto g
ax:
	aN = i << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(aa+i+aN&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fb
	g3 = *(*float64)(unsafe.Add(a, uint32(aa+aN+i&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = g3
	goto B
ay:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(n))) = cd
	goto B
C:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aJ
	}
	aO = 0
aK:
	j = aO
	goto aH
aJ:
	aO = -1
	goto aK
D:
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fi
	Fn1160(m, b+1296, b+624, b+608)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fk
	goto f
aI:
	if l&4398046511104 != 0 {
		aP = b + 1296
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
aC:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fX
	goto b
aB:
	g5 = *(*float64)(unsafe.Add(a, uint32(aQ)))
	ab = base.I32_trunc_sat_f64_u(g5)
	if aR == ab {
		q = 1
		goto e
	}
	dm = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = ac + ab
	dn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dn != aS {
		goto aL
	}
	if bI == 195 {
		goto aM
	}
	do = Fn1848(m, aR, ab, aS)
	a = m.M
	q = do
	goto e
aL:
	q = dm
	goto e
aM:
	fI = *(*int64)(unsafe.Add(a, uint32(ad+4)))
	fJ = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	fK = *(*int64)(unsafe.Add(a, uint32(ad+4)))
	fL = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	q = base.B2i32(fI == fJ) & base.B2i32(fK == fL)
	goto e
aE:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fV
	Fn221(m, b+1296, l1, b+464, b+448, b+432)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
aD:
	g6 = *(*float64)(unsafe.Add(a, uint32(aT)))
	ae = base.I32_trunc_sat_f64_u(g6)
	if aU == ae {
		C = 1
		goto n
	}
	dp = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = aW + ae
	dq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dq != aV {
		ai = dp
		goto q
	}
	if bJ == 195 {
		goto aN
	}
	dr = Fn1848(m, aU, ae, aV)
	a = m.M
	C = dr
	goto n
q:
	C = ai
	goto n
aN:
	af = aX + 4
	ag = aW + 80524
	ah = 22
aO:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a0 = base.B2i32(aY == aZ)
	if aY != aZ {
		ai = a0
		goto q
	}
	a1 = 1
	if ah != 0 {
		af = af + a1
		ag = ag + a1
		ah = ah + -1
		goto aO
	}
	ai = a0
	goto q
U:
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gj
	Fn1867(m, b+1296, b+384, 68168, 1280784)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bQ
	bR = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bO
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gk
	Fn1159(m, l0, b+368, b+352, b+336)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto X
V:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a4 = 72
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[3]))))
	aj = a3 * 12
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4])))
	dy = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	if uint32(dy) <= uint32(D) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4]))) = D + a5
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(D)>>4)))) = uint8(a4)
	E = D
aQ:
	F = d + E
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = -536561674272240
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(E)
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gb
	Fn804(m, b+1296, b+256, b+240)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gf
	goto W
aP:
	dA = Fn1760(m, a5, a4)
	a = m.M
	E = dA
	goto aQ
u:
	Fn1758(m, 42, 68032)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gT
	goto ac
aa:
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gN
	Fn1867(m, b+1296, b+160, 68168, 1280856)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gO
	Fn1159(m, b+1296, b+144, b+128, b+112)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto v
ab:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[3]))))
	ak = a7 * 12
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	if uint32(dJ) <= uint32(G) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4]))) = G + a9
	dK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dK+int32(uint32(G)>>4)))) = uint8(a8)
	r = G
aS:
	H = d + r
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gI
	ba = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(ba)))
	bS = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	bT = bS + -1
	if 3 < uint64(bT) {
		goto r
	}
	switch base.I32_wrap_i64(bT) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aT
	}
	bU = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bU) {
		goto aU
	}
	bV = bU
aV:
	L = bV
E:
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	be = dP + r
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if L == 0 {
		goto aW
	}
	bX = L
aX:
	*(*int64)(unsafe.Add(a, uint32(be+dO)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(r)
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gJ
	Fn804(m, b+1424, b+16, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto v
aR:
	dL = Fn1760(m, a9, a8)
	a = m.M
	r = dL
	goto aS
r:
	L = bS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto E
aT:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto r
	}
aY:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aZ:
	L = base.I64_extend_i32_u(bd) | -2212217395085312
	goto E
aU:
	bV = 9221120237041090560
	goto aV
F:
	dM = 0
	bb = Fn1738(m, dM, 4)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bb + dN
	bW = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(g, float64(0))
	if uint64(bW) < 4294967296 {
		goto a0
	}
	bc = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bc
	bd = bb
	goto aZ
a0:
	bc = 1
	goto a1
aW:
	bX = -2243003720663040
	goto aX
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, ay, z, az, i, h, aA, f, A, B int32
	var aB, l, aC, aD, aE, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO int32
	var r, aP, aQ, aR, n, aS, aT, aU, D, E, F, s, o, aV, aW, aX int32
	var j, p, G, aY, H, aZ, t, I, J, a0, a1, K, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb int32
	var c, bc, bd, L, be, bf, bg, bh, bi, bj, bk, bl, bm, u, N, bn int64
	var bo, k, bp, v, bq, br, O, P, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, Q, R, bF, bG, bH, bI, S, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, T, U, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, V, W, X, Y, Z, b4, b5, w, b6, b7, b8, b9, ca int64
	var cb, aa, ab, ac, ad, ae, af, ag, q, ah, g, ai, aj, ak, cc, al int64
	var am, d, cd, ce, cf, cg, ch, ci, an, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, x, cA, cB, cC, cD, cE, cF, ao, ap, aq, ar, y, e, cG float64
	var cH float64
	_ = az
	as = m.G0
	b = as - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+1184)) < 131073 {
		goto h
	}
	Fn390(m, b+1184)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	c = 0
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
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	Fn1867(m, b+1152, b+784, 82840, 1101144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = be
	if base.I32_wrap_i64(L) != 7 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.I32_trunc_sat_f64_u(cy) != 0 {
		goto i
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn285(m, l0, l1, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 3232
	return
a:
	return
i:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bm
	Fn1867(m, b+1008, b+768, 82392, 1101648)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = u
	N = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	if base.I32_wrap_i64(u) != 7 {
		goto r
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
r:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bo
	Fn1867(m, b+1008, b+752, 68192, 1101720)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = k
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	x = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if k != 1 {
		goto s
	}
	if base.F64_eq(x, float64(1)) != 0 {
		goto j
	}
	if base.F64_ne(x, float64(5)) != 0 {
		goto c
	}
t:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	Fn1867(m, b+1120, b+704, 83216, 1103088)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if a6 != 7 {
		goto u
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto k
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ci
	Fn1867(m, b+1008, b+688, 68192, 1103160)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = an
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cj
	if an != 1 {
		goto d
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_ne(cH, float64(1)) != 0 {
		goto d
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	Fn1867(m, b+1104, b+672, 80136, 1103232)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	Fn1867(m, b+1072, b+656, 83768, 1103304)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	Fn265(m, b+1008, b+640, b+624)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	Fn285(m, l0, l1, b+608, b+592, b+576)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
j:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	Fn1867(m, b+1120, b+560, 80136, 1102728)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	Fn1867(m, b+1088, b+544, 83728, 1102800)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	Fn265(m, b+1008, b+528, b+512)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Q
	R = 4680397248826179584
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = R
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	Fn941(m, b+1072, b+496, b+480, -381565839, 1102872)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	Fn1867(m, b+1056, b+464, 82376, 1259760)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	C = base.I32_wrap_i64(S)
	switch C + -58 {
	case 0, 9:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto l
	default:
	}
	if C != 195 {
		goto l
	}
w:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	Fn1068(m, b+1040, b+448, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if aK != 58 {
		goto x
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	U = 4680397248826179584
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	Fn1051(m, b+1024, b+352, b+336, -381565839, b+320, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
y:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	Fn1867(m, b+1008, b+304, 83744, 1103016)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn1160(m, l3, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(Z+-1) {
		goto z
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
o:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	D = 72
	E = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	s = E * 12
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aV) <= uint32(o) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = o + F
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(o)>>4)))) = uint8(D)
	j = o
B:
	p = aU + j
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aa = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	G = b + 192
	e = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = *(*int64)(unsafe.Add(a, uint32(G)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto e
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	ae = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ae) {
		goto D
	}
	af = ae
E:
	q = af
p:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = a1 + j
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	if q == 0 {
		goto F
	}
	ah = q
G:
	*(*int64)(unsafe.Add(a, uint32(K+a0)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	ai = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(j)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	Fn214(m, b+1008, b+176, b+160, b+144, b+128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = am
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	Fn471(m, b+848, b+112, b+96, b+80, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	Fn1756(m, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	O = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	i = b + 736
	h = b + 720
	aA = m.G0
	f = aA - 32
	m.G0 = f
	P = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if P != v {
		goto H
	}
	bs = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cA = *(*float64)(unsafe.Add(a, uint32(i)))
	cB = *(*float64)(unsafe.Add(a, uint32(h)))
	l = base.B2i32(bs == 1) & base.F64_eq(cA, cB)
f:
	m.G0 = f + 32
	if l == 0 {
		goto d
	}
	goto k
s:
	z = base.I32_trunc_sat_f64_u(x)
	az = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto I
	}
	if z == 1 {
		goto j
	}
I:
	if base.I32_wrap_i64(k) != 1 {
		goto c
	}
	if z == 5 {
		goto t
	}
	goto c
H:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = base.I32_wrap_i64(P)
	if B&-129 != 67 {
		goto J
	}
	if A&-129 == 67 {
		bt = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bv
		bw = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bw
		aB = Fn1850(m, f+16, f)
		a = m.M
		l = aB
		goto f
	}
J:
	if B != A {
		l = 0
		goto f
	}
	cC = *(*float64)(unsafe.Add(a, uint32(i)))
	cD = *(*float64)(unsafe.Add(a, uint32(h)))
	l = base.B2i32(base.I32_trunc_sat_f64_u(cC) == base.I32_trunc_sat_f64_u(cD))
	goto f
v:
	Fn1758(m, 42, 67216)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if S != 1 {
		goto K
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if bN == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		cE = *(*float64)(unsafe.Add(a, uint32(b)+1072))
		cF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
		*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_add(cE, cF)
		goto m
	}
K:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	Fn1037(m, b+1040, b+416, b+400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto m
x:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bZ
	Fn529(m, b+1024, b+384, 82376, b+368, 1102944, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
n:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	Fn285(m, l0, l1, b+240, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
z:
	if Z == 0 {
		goto o
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	r = b + 256
	w = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if w != 1 {
		goto L
	}
	aq = *(*float64)(unsafe.Add(a, uint32(r)))
	ar = float64(0)
	n = base.F64_gt(aq, ar) | base.F64_lt(aq, ar)
g:
	if n == 0 {
		goto o
	}
	goto n
L:
	y = *(*float64)(unsafe.Add(a, uint32(r)))
	if w&-129 == 67 {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[1]))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(y))))
		n = base.B2i32(aR != aP)
		goto g
	}
	if w == 4 {
		n = base.F64_ne(y, float64(0))
		goto g
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto g
A:
	aX = Fn1760(m, F, D)
	a = m.M
	j = aX
	goto B
e:
	q = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
C:
	if base.F64_ge(e, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
M:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
N:
	q = base.I64_extend_i32_u(J) | -2212217395085312
	goto p
D:
	af = 9221120237041090560
	goto E
q:
	aY = 0
	H = Fn1738(m, aY, 4)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	t = H + aZ
	ag = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(ag) < 4294967296 {
		goto O
	}
	I = 2
P:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	J = H
	goto N
O:
	I = 1
	goto P
F:
	ah = -2243003720663040
	goto G
}
func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, as, p, at, au, av, i, aw, ax int32
	var C, ay, az, aA, aB, aC, D, E, F, q, j, aD, aE, aF, h, k int32
	var G, aG, H, aH, r, I, J, aI, aJ, K, aK, aL, aM, aN, s, aO int32
	var aP, aQ, aR, aS, aT, L, N, f, O, t, aU, aV, aW, P, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, l int32
	var c, a5, a6, a7, a8, u, a9, ba, v, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, Q, R, S, T, U int64
	var n, V, W, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, X, bM, bN, bO, bP, w, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, Y, bZ, g, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, Z, aa, ci, ab, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, x, cs, o, ct, cu, cv, cw, cx int64
	var cy, ac, ad, y, ae, af, ag, z, cz, d, e, cA, cB, A, cC, cD float64
	var ah, ai, aj, ak, B float64
	al = m.G0
	b = al - 2784
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+720)) < 131073 {
		goto j
	}
	Fn390(m, b+720)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	Fn1867(m, b+704, b+512, 83688, 1101216)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ap != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(cy))))
	ac = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ac
	y = ac
t:
	ae = float64(0)
	if base.F64_gt(y, ae)|base.F64_lt(y, ae) == 1 {
		goto k
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	e = float64(0)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = e
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	Fn1867(m, b+2768, b+240, 69144, 1101504)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
	if base.I32_wrap_i64(X) != 72 {
		goto v
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aP = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(cA))))
	w = 1
	A = base.F64_convert_i32_u(aP)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = A
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bQ != 1 {
		goto l
	}
	if w != 1 {
		goto l
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_lt(cC, A) != 0 {
		goto m
	}
x:
	m.G0 = b + 2784
	return
a:
	return
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aw != 72 {
		goto y
	}
	ax = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	cz = *(*float64)(unsafe.Add(a, uint32(l4)))
	ay = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(cz))+12))
	if ay == ax {
		goto z
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	Fn1867(m, b+624, b+384, 68168, 1101288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
	Fn1867(m, b+592, b+368, 83688, 1101360)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	Fn1159(m, b+656, b+352, b+336, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
A:
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	goto b
B:
	if u == 0 {
		goto b
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	p = b + 480
	v = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if v != 1 {
		goto C
	}
	af = *(*float64)(unsafe.Add(a, uint32(p)))
	ag = float64(0)
	i = base.F64_gt(af, ag) | base.F64_lt(af, ag)
c:
	if i == 0 {
		goto b
	}
	goto k
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	Fn1167(m, b+688, b+496)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+688))
	u = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = ad
	if 1 < uint64(u+-1) {
		goto B
	}
	y = ad
	goto t
C:
	z = *(*float64)(unsafe.Add(a, uint32(p)))
	if v&-129 == 67 {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[1]))
		av = *(*int32)(unsafe.Add(a, uint32(au+base.I32_trunc_sat_f64_u(z))))
		i = base.B2i32(av != at)
		goto c
	}
	if v == 4 {
		i = base.F64_ne(z, float64(0))
		goto c
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto c
y:
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	Fn1867(m, b+576, b+464, 68168, 1259616)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	Fn1867(m, b+560, b+448, 83688, 1259688)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bG
	Fn1159(m, b+672, b+432, b+416, b+400)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
z:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	Fn1867(m, b+640, b+304, 83688, 1101432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	q = D * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(aD) <= uint32(j) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = j + F
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(j)>>4)))) = uint8(E)
	h = j
E:
	k = C + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	G = b + 288
	d = *(*float64)(unsafe.Add(a, uint32(G)))
	Q = *(*int64)(unsafe.Add(a, uint32(G)+8))
	R = Q + -1
	if 3 < uint64(R) {
		goto d
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto F
	}
	S = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(S) {
		goto G
	}
	T = S
H:
	n = T
n:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aJ + h
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	if n == 0 {
		goto I
	}
	V = n
J:
	*(*int64)(unsafe.Add(a, uint32(K+aI)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(h)
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	Fn804(m, b+2768, b+272, b+256)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	goto A
D:
	aF = Fn1760(m, F, E)
	a = m.M
	h = aF
	goto E
d:
	n = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto n
F:
	if base.F64_ge(d, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
K:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
L:
	n = base.I64_extend_i32_u(J) | -2212217395085312
	goto n
G:
	T = 9221120237041090560
	goto H
o:
	aG = 0
	H = Fn1738(m, aG, 4)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	r = H + aH
	U = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(U) < 4294967296 {
		goto M
	}
	I = 2
N:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	J = H
	goto L
M:
	I = 1
	goto N
I:
	V = -2243003720663040
	goto J
v:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	Fn1167(m, b+2768, b+224)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	w = bP
	A = cB
	goto w
m:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bY
	Fn1867(m, b+2768, b+176, 69144, 1101576)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = e
	L = base.I32_wrap_i64(Y)
	if L != 72 {
		goto O
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(e)
P:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+656))
	O = base.I32_trunc_sat_f64_u(cD)
	t = s + O
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aU) <= uint32(f) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aV) <= uint32(f) {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(s+aW+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = g
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ci
	if base.I32_wrap_i64(aa) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(O)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	cj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	Fn1040(m, b+608, b+64, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
R:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
g:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	Fn284(m, b+2768, l1, b+48, b+32, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	if 1 < uint64(x+-1) {
		goto S
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto h
	}
r:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	e = base.F64_add(e, float64(1))
	goto u
l:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	aR = Fn1862(m, b+208, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != -1 {
		goto x
	}
	goto m
e:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Z
	goto f
O:
	if L&-129 != 67 {
		goto T
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	Fn584(m, b+2768, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	goto g
p:
	if base.F64_gt(e, float64(0)) != 0 {
		goto U
	}
	N = 0
V:
	f = N
	goto P
U:
	N = -1
	goto V
q:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	Fn1160(m, b+2768, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b5
	goto g
Q:
	if g&4398046511104 != 0 {
		P = b + 2768
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
T:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	Fn1160(m, b+2768, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ch
	goto g
h:
	cu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	goto r
S:
	if x == 0 {
		goto h
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	ct = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	if o != 1 {
		goto W
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)))
	ak = float64(0)
	l = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
i:
	if l != 0 {
		goto r
	}
	goto h
W:
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	if o&-129 == 67 {
		a2 = 0
		a3 = *(*int32)(unsafe.Add(a, _consts[1]))
		a4 = *(*int32)(unsafe.Add(a, uint32(a3+base.I32_trunc_sat_f64_u(B))))
		l = base.B2i32(a4 != a2)
		goto i
	}
	if o == 4 {
		l = base.F64_ne(B, float64(0))
		goto i
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto i
}
func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dP, b, dQ, dR, dS, P, t, dT, dU, A, u, dV, k, aP, aQ, dW int32
	var Q, B, v, dX, l, aR, aS, dY, R, C, w, dZ, n, aT, aU, d0 int32
	var S, D, x, d1, o, aV, aW, d2, T, E, y, d3, p, aX, aY, d4 int32
	var U, F, z, d5, q, aZ, a0, d6, V, d7, a1, a2, a3, au, W, d8 int32
	var d9, ea, G, X, a4, eb, a5, ec, av, a6, a7, ed, ee, a8, ef, eg int32
	var eh, ei, ej, a9, ek, el, em, ba, bb, bc, aw, Y, en, eo, ep, H int32
	var Z, bd, eq, be, er, ax, bf, bg, es, et, bh, eu, ev, ew, ex, ey int32
	var bi, ez, eA, eB, bj, bk, bl, ay, aa, eC, eD, eE, I, ab, bm, eF int32
	var bn, eG, az, bo, bp, eH, eI, bq, eJ, eK, eL, eM, eN, br, eO, eP int32
	var eQ, bs, bt, bu, aA, ac, eR, eS, eT, J, ad, bv, eU, bw, eV, aB int32
	var bx, by, eW, eX, bz, eY, eZ, e0, e1, e2, bA, e3, e4, e5, bB, bC int32
	var bD, aC, ae, e6, e7, e8, K, af, bE, e9, bF, fa, aD, bG, bH, fb int32
	var fc, bI, fd, fe, ff, fg, fh, bJ, fi, fj, fk, bK, bL, bM, aE, ag int32
	var fl, fm, fn, L, ah, bN, fo, bO, fp, aF, bP, bQ, fq, fr, bR, fs int32
	var ft, fu, fv, fw, bS, fx, fy, fz, bT, bU, bV, aG, ai, fA, fB, fC int32
	var N, aj, bW, fD, bX, fE, aH, bY, bZ, fF, fG, b0, fH, fI, fJ, fK int32
	var fL, b1, fM, fN, fO, b2, b3, b4, aI, ak, fP, fQ, fR, al, am, b5 int32
	var fS, fT, fU int32
	var r, fV, fW, b6, aJ, fX, fY, b7, b8, fZ, f0, f1, f2, f3, aK, f4 int64
	var f5, b9, ca, f6, f7, f8, f9, ga, aL, gb, gc, cb, cc, gd, ge, gf int64
	var gg, gh, aM, gi, gj, cd, ce, gk, gl, gm, gn, gp, aN, gq, gr, cf int64
	var cg, gs, gt, gu, gv, gw, aO, gx, gy, ch, ci, gz, gA, gB, gC, gD int64
	var cj, ck, cl, cm, cn, co, cp, an, cq, s, cr, cs, ct, gE, c, gF int64
	var gG, gH, gI, gJ, gK, cu, cv, gL, gM, gN, gO, cw, cx, cy, cz, cA int64
	var cB, cC, ao, cD, cE, gP, gQ, gR, gS, gT, gU, gV, cF, cG, gW, gX int64
	var gY, gZ, g0, g1, cH, cI, g2, g3, g4, g5, cJ, cK, cL, cM, cN, cO int64
	var cP, ap, cQ, cR, g6, g7, g8, g9, ha, hb, hc, cS, cT, hd, he, hf int64
	var hg, hh, hi, cU, cV, hj, hk, hl, hm, cW, cX, cY, cZ, c0, c1, c2 int64
	var aq, c3, c4, hn, ho, hp, hq, hr, hs, ht, c5, c6, hu, hv, hw, hx int64
	var hy, hz, c7, c8, hA, hB, hC, hD, c9, da, db, dc, dd, de, df, ar int64
	var dg, dh, hE, hF, hG, hH, hI, hJ, hK, di, dj, hL, hM, hN, hO, hP int64
	var hQ, dk, dl, hR, hS, hT, hU, dm, dn, do, dp, dq, dr, ds, as, dt int64
	var du, hV, hW, hX, hY, hZ, h0, h1, dv, dw, h2, h3, h4, h5, h6, h7 int64
	var dx, dy, h8, h9, ia, ib, dz, dA, dB, dC, dD, dE, dF, at, dG, dH int64
	var ic, id, ie, ig, ih, ii, ij, dI, dJ, ik, il, im, in, io, ip, dK int64
	var dL, iq, ir, is, it, dM, iu, iv, iw, ix, iy, iz, iA, dN, dO, iB int64
	var iC, iD, iE, iF, iG int64
	var O, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV float64
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, d, i5, e, i6, f, i7, g float64
	var i8, h, i9, i, ja, j, jb float64
	_, _ = dT, dU
	dP = m.G0
	b = dP - 4384
	m.G0 = b
	if 33030144 <= uint32(b+2336) {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dQ-(b+2336)) < 131073 {
		goto r
	}
	Fn390(m, b+2336)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
r:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = r
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fW
	Fn1867(m, b+2320, b+1568, 85144, 1125192)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if b6 != 1 {
		goto G
	}
	if base.F64_eq(O, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(O, float64(1)) != 0 {
		goto c
	}
	if base.F64_eq(O, float64(3)) != 0 {
		goto c
	}
	if base.F64_ne(O, float64(2)) != 0 {
		goto d
	}
c:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fK != 72 {
		goto H
	}
	fL = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	jb = *(*float64)(unsafe.Add(a, uint32(l2)))
	fM = *(*int32)(unsafe.Add(a, uint32(b1+base.I32_trunc_sat_f64_u(jb))+12))
	if fM == fL {
		goto I
	}
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ip
	Fn1867(m, b+2272, b+80, 68168, 1125264)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dK
	dL = 4680610004326154240
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dL
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = is
	Fn1159(m, b+2288, b+64, b+48, b+32)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
J:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iy
b:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	m.G0 = b + 4384
	return
a:
	return
d:
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aJ
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fY
	b7 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aJ
	A = b + 1552
	u = b + 1536
	dV = m.G0
	k = dV - 32
	m.G0 = k
	b8 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if b8 != aJ {
		goto K
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	iH = *(*float64)(unsafe.Add(a, uint32(A)))
	iI = *(*float64)(unsafe.Add(a, uint32(u)))
	Q = base.B2i32(fZ == 1) & base.F64_eq(iH, iI)
e:
	m.G0 = k + 32
	if Q != 0 {
		goto L
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aK
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f5
	b9 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aK
	B = b + 1344
	v = b + 1328
	dX = m.G0
	l = dX - 32
	m.G0 = l
	ca = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if ca != aK {
		goto M
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	iL = *(*float64)(unsafe.Add(a, uint32(B)))
	iM = *(*float64)(unsafe.Add(a, uint32(v)))
	R = base.B2i32(f6 == 1) & base.F64_eq(iL, iM)
f:
	m.G0 = l + 32
	if R != 0 {
		goto N
	}
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aL
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gc
	cb = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aL
	C = b + 1136
	w = b + 1120
	dZ = m.G0
	n = dZ - 32
	m.G0 = n
	cc = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if cc != aL {
		goto O
	}
	gd = *(*int64)(unsafe.Add(a, uint32(w)+8))
	iP = *(*float64)(unsafe.Add(a, uint32(C)))
	iQ = *(*float64)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(gd == 1) & base.F64_eq(iP, iQ)
g:
	m.G0 = n + 32
	if S != 0 {
		goto P
	}
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aM
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gj
	cd = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aM
	D = b + 928
	x = b + 912
	d1 = m.G0
	o = d1 - 32
	m.G0 = o
	ce = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if ce != aM {
		goto Q
	}
	gk = *(*int64)(unsafe.Add(a, uint32(x)+8))
	iT = *(*float64)(unsafe.Add(a, uint32(D)))
	iU = *(*float64)(unsafe.Add(a, uint32(x)))
	T = base.B2i32(gk == 1) & base.F64_eq(iT, iU)
h:
	m.G0 = o + 32
	if T != 0 {
		goto R
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gr
	cf = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	E = b + 720
	y = b + 704
	d3 = m.G0
	p = d3 - 32
	m.G0 = p
	cg = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if cg != aN {
		goto S
	}
	gs = *(*int64)(unsafe.Add(a, uint32(y)+8))
	iX = *(*float64)(unsafe.Add(a, uint32(E)))
	iY = *(*float64)(unsafe.Add(a, uint32(y)))
	U = base.B2i32(gs == 1) & base.F64_eq(iX, iY)
i:
	m.G0 = p + 32
	if U != 0 {
		goto T
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aO
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gy
	ch = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aO
	F = b + 512
	z = b + 496
	d5 = m.G0
	q = d5 - 32
	m.G0 = q
	ci = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if ci != aO {
		goto U
	}
	gz = *(*int64)(unsafe.Add(a, uint32(z)+8))
	i1 = *(*float64)(unsafe.Add(a, uint32(F)))
	i2 = *(*float64)(unsafe.Add(a, uint32(z)))
	V = base.B2i32(gz == 1) & base.F64_eq(i1, i2)
j:
	m.G0 = q + 32
	if V != 0 {
		goto V
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = 72
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[3]))))
	au = a2 * 12
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	if uint32(d8) <= uint32(W) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4]))) = W + a3
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(W)>>4)))) = uint8(a1)
	G = W
X:
	X = d7 + G
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	cj = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cj
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	a4 = b + 304
	d = *(*float64)(unsafe.Add(a, uint32(a4)))
	cl = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	cm = cl + -1
	if 3 < uint64(cm) {
		goto k
	}
	switch base.I32_wrap_i64(cm) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto Y
	}
	cn = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cn) {
		goto Z
	}
	co = cn
aa:
	an = co
s:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = ee + G
	*(*int32)(unsafe.Add(a, uint32(a8))) = 1
	if an == 0 {
		goto ab
	}
	cq = an
ac:
	*(*int64)(unsafe.Add(a, uint32(a8+ed)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = s
	cr = 4645691714051244032
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = s
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(G)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gE
	Fn214(m, b+2304, b+288, b+272, b+256, b+240)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gG
	Fn471(m, b+1632, b+224, b+208, b+192, b+176)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gI
	Fn1756(m, b+160)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	P = base.I32_trunc_sat_f64_u(O)
	t = base.I32_wrap_i64(b6)
	dT = base.B2i32(t != 1)
	if t != 1 {
		goto ad
	}
	if P == 0 {
		goto c
	}
ad:
	if t != 1 {
		goto ae
	}
	if P == 1 {
		goto c
	}
ae:
	dU = base.B2i32(t != 1)
	if t != 1 {
		goto af
	}
	if P == 3 {
		goto c
	}
af:
	if t != 1 {
		goto d
	}
	if P == 2 {
		goto c
	}
	goto d
V:
	fv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fv != 72 {
		goto ag
	}
	fw = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	ja = *(*float64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int32)(unsafe.Add(a, uint32(bS+base.I32_trunc_sat_f64_u(ja))+12))
	if fx == fw {
		goto ah
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h7
	Fn1867(m, b+2272, b+416, 68168, 1125696)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dx
	dy = 4680617700907548672
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dy
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ia
	Fn1159(m, b+2288, b+400, b+384, b+368)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
ai:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ih
	goto b
T:
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fg != 72 {
		goto aj
	}
	fh = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	i9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int32)(unsafe.Add(a, uint32(bJ+base.I32_trunc_sat_f64_u(i9))+12))
	if fi == fh {
		goto ak
	}
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hQ
	Fn1867(m, b+2272, b+624, 68168, 1125624)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dk
	dl = 4680616051640107008
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dl
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hT
	Fn1159(m, b+2288, b+608, b+592, b+576)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
al:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hZ
	goto b
R:
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e1 != 72 {
		goto am
	}
	e2 = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	i8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bA+base.I32_trunc_sat_f64_u(i8))+12))
	if e3 == e2 {
		goto an
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hz
	Fn1867(m, b+2272, b+832, 68168, 1125552)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c7
	c8 = 4680614402372665344
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c8
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hC
	Fn1159(m, b+2288, b+816, b+800, b+784)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
ao:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hI
	goto b
P:
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eM != 72 {
		goto ap
	}
	eN = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	i7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eO = *(*int32)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(i7))+12))
	if eO == eN {
		goto aq
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hi
	Fn1867(m, b+2272, b+1040, 68168, 1125480)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cU
	cV = 4680613302861037568
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cV
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hl
	Fn1159(m, b+2288, b+1024, b+1008, b+992)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
ar:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hr
	goto b
N:
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ex != 72 {
		goto as
	}
	ey = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	i6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int32)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(i6))+12))
	if ez == ey {
		goto at
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g1
	Fn1867(m, b+2272, b+1248, 68168, 1125408)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cH
	cI = 4680612203349409792
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cI
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g4
	Fn1159(m, b+2288, b+1232, b+1216, b+1200)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
au:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ha
	goto b
L:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ei != 72 {
		goto av
	}
	ej = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	i5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int32)(unsafe.Add(a, uint32(a9+base.I32_trunc_sat_f64_u(i5))+12))
	if ek == ej {
		goto aw
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gK
	Fn1867(m, b+2272, b+1456, 68168, 1125336)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cu
	cv = 4680611103837782016
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cv
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gN
	Fn1159(m, b+2288, b+1440, b+1424, b+1408)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
ax:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gT
	goto b
K:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = base.I32_wrap_i64(b8)
	if aQ&-129 != 67 {
		goto ay
	}
	if aP&-129 == 67 {
		f0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = f0
		f1 = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = f1
		f2 = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(k))) = f2
		f3 = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = f3
		dW = Fn1850(m, k+16, k)
		a = m.M
		Q = dW
		goto e
	}
ay:
	if aQ != aP {
		Q = 0
		goto e
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(A)))
	iK = *(*float64)(unsafe.Add(a, uint32(u)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(iJ) == base.I32_trunc_sat_f64_u(iK))
	goto e
M:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = base.I32_wrap_i64(ca)
	if aS&-129 != 67 {
		goto az
	}
	if aR&-129 == 67 {
		f7 = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = f7
		f8 = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = f8
		f9 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(l))) = f9
		ga = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = ga
		dY = Fn1850(m, l+16, l)
		a = m.M
		R = dY
		goto f
	}
az:
	if aS != aR {
		R = 0
		goto f
	}
	iN = *(*float64)(unsafe.Add(a, uint32(B)))
	iO = *(*float64)(unsafe.Add(a, uint32(v)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(iN) == base.I32_trunc_sat_f64_u(iO))
	goto f
O:
	aT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aU = base.I32_wrap_i64(cc)
	if aU&-129 != 67 {
		goto aA
	}
	if aT&-129 == 67 {
		ge = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(n))) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = gh
		d0 = Fn1850(m, n+16, n)
		a = m.M
		S = d0
		goto g
	}
aA:
	if aU != aT {
		S = 0
		goto g
	}
	iR = *(*float64)(unsafe.Add(a, uint32(C)))
	iS = *(*float64)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(iR) == base.I32_trunc_sat_f64_u(iS))
	goto g
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aW = base.I32_wrap_i64(ce)
	if aW&-129 != 67 {
		goto aB
	}
	if aV&-129 == 67 {
		gl = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(o))) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = gp
		d2 = Fn1850(m, o+16, o)
		a = m.M
		T = d2
		goto h
	}
aB:
	if aW != aV {
		T = 0
		goto h
	}
	iV = *(*float64)(unsafe.Add(a, uint32(D)))
	iW = *(*float64)(unsafe.Add(a, uint32(x)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(iV) == base.I32_trunc_sat_f64_u(iW))
	goto h
S:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aY = base.I32_wrap_i64(cg)
	if aY&-129 != 67 {
		goto aC
	}
	if aX&-129 == 67 {
		gt = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = gt
		gu = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = gu
		gv = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(p))) = gv
		gw = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = gw
		d4 = Fn1850(m, p+16, p)
		a = m.M
		U = d4
		goto i
	}
aC:
	if aY != aX {
		U = 0
		goto i
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(E)))
	i0 = *(*float64)(unsafe.Add(a, uint32(y)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(iZ) == base.I32_trunc_sat_f64_u(i0))
	goto i
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a0 = base.I32_wrap_i64(ci)
	if a0&-129 != 67 {
		goto aD
	}
	if aZ&-129 == 67 {
		gA = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = gA
		gB = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(q))) = gC
		gD = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = gD
		d6 = Fn1850(m, q+16, q)
		a = m.M
		V = d6
		goto j
	}
aD:
	if a0 != aZ {
		V = 0
		goto j
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(F)))
	i4 = *(*float64)(unsafe.Add(a, uint32(z)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(i3) == base.I32_trunc_sat_f64_u(i4))
	goto j
W:
	ea = Fn1760(m, a3, a1)
	a = m.M
	G = ea
	goto X
k:
	an = cl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto s
Y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto k
	}
aE:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aF:
	an = base.I64_extend_i32_u(a7) | -2212217395085312
	goto s
Z:
	co = 9221120237041090560
	goto aa
t:
	eb = 0
	a5 = Fn1738(m, eb, 4)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	av = a5 + ec
	cp = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(d, float64(0))
	if uint64(cp) < 4294967296 {
		goto aG
	}
	a6 = 2
aH:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6
	a7 = a5
	goto aF
aG:
	a6 = 1
	goto aH
ab:
	cq = -2243003720663040
	goto ac
av:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gV
	Fn1867(m, b+2256, b+1520, 68168, 1266240)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cF
	cG = 4680611103837782016
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cG
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gY
	Fn1159(m, b+2304, b+1504, b+1488, b+1472)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto b
aw:
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bb = 72
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[3]))))
	aw = ba * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	en = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[5])))
	if uint32(en) <= uint32(Y) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4]))) = Y + bc
	eo = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(Y)>>4)))) = uint8(bb)
	H = Y
aJ:
	Z = a9 + H
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	cw = 4680611103837782016
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cw
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cw
	bd = b + 1392
	e = *(*float64)(unsafe.Add(a, uint32(bd)))
	cy = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	cz = cy + -1
	if 3 < uint64(cz) {
		goto l
	}
	switch base.I32_wrap_i64(cz) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aK
	}
	cA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cA) {
		goto aL
	}
	cB = cA
aM:
	ao = cB
u:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = et + H
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1
	if ao == 0 {
		goto aN
	}
	cD = ao
aO:
	*(*int64)(unsafe.Add(a, uint32(bh+es)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(H)
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gP
	Fn804(m, b+2288, b+1376, b+1360)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto ax
aI:
	ep = Fn1760(m, bc, bb)
	a = m.M
	H = ep
	goto aJ
l:
	ao = cy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto u
aK:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto l
	}
aP:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	bg = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aQ:
	ao = base.I64_extend_i32_u(bg) | -2212217395085312
	goto u
aL:
	cB = 9221120237041090560
	goto aM
v:
	eq = 0
	be = Fn1738(m, eq, 4)
	a = m.M
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = be + er
	cC = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(e, float64(0))
	if uint64(cC) < 4294967296 {
		goto aR
	}
	bf = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bf
	bg = be
	goto aQ
aR:
	bf = 1
	goto aS
aN:
	cD = -2243003720663040
	goto aO
as:
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hc
	Fn1867(m, b+2256, b+1312, 68168, 1266312)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cS
	cT = 4680612203349409792
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cT
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hf
	Fn1159(m, b+2304, b+1296, b+1280, b+1264)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto b
at:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bk = 72
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[3]))))
	ay = bj * 12
	aa = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[5])))
	if uint32(eC) <= uint32(aa) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4]))) = aa + bl
	eD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(aa)>>4)))) = uint8(bk)
	I = aa
aU:
	ab = bi + I
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	cJ = 4680612203349409792
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cJ
	bm = b + 1184
	f = *(*float64)(unsafe.Add(a, uint32(bm)))
	cL = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	cM = cL + -1
	if 3 < uint64(cM) {
		goto m
	}
	switch base.I32_wrap_i64(cM) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aV
	}
	cN = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cN) {
		goto aW
	}
	cO = cN
aX:
	ap = cO
w:
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = eI + I
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	if ap == 0 {
		goto aY
	}
	cQ = ap
aZ:
	*(*int64)(unsafe.Add(a, uint32(bq+eH)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	cR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(I)
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g6
	Fn804(m, b+2288, b+1168, b+1152)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto au
aT:
	eE = Fn1760(m, bl, bk)
	a = m.M
	I = eE
	goto aU
m:
	ap = cL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto w
aV:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto m
	}
a0:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a1:
	ap = base.I64_extend_i32_u(bp) | -2212217395085312
	goto w
aW:
	cO = 9221120237041090560
	goto aX
x:
	eF = 0
	bn = Fn1738(m, eF, 4)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, _consts[1]))
	az = bn + eG
	cP = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(f, float64(0))
	if uint64(cP) < 4294967296 {
		goto a2
	}
	bo = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bo
	bp = bn
	goto a1
a2:
	bo = 1
	goto a3
aY:
	cQ = -2243003720663040
	goto aZ
ap:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ht
	Fn1867(m, b+2256, b+1104, 68168, 1266384)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c5
	c6 = 4680613302861037568
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c6
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hw
	Fn1159(m, b+2304, b+1088, b+1072, b+1056)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto b
aq:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bt = 72
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[3]))))
	aA = bs * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	eR = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
	if uint32(eR) <= uint32(ac) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4]))) = ac + bu
	eS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eS+int32(uint32(ac)>>4)))) = uint8(bt)
	J = ac
a5:
	ad = br + J
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	cW = 4680613302861037568
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cW
	bv = b + 976
	g = *(*float64)(unsafe.Add(a, uint32(bv)))
	cY = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	cZ = cY + -1
	if 3 < uint64(cZ) {
		goto n
	}
	switch base.I32_wrap_i64(cZ) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto a6
	}
	c0 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(c0) {
		goto a7
	}
	c1 = c0
a8:
	aq = c1
y:
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = eX + J
	*(*int32)(unsafe.Add(a, uint32(bz))) = 1
	if aq == 0 {
		goto a9
	}
	c3 = aq
ba:
	*(*int64)(unsafe.Add(a, uint32(bz+eW)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	c4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c4
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(J)
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hn
	Fn804(m, b+2288, b+960, b+944)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto ar
a4:
	eT = Fn1760(m, bu, bt)
	a = m.M
	J = eT
	goto a5
n:
	aq = cY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto y
a6:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto n
	}
bb:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	by = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bc:
	aq = base.I64_extend_i32_u(by) | -2212217395085312
	goto y
a7:
	c1 = 9221120237041090560
	goto a8
z:
	eU = 0
	bw = Fn1738(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = bw + eV
	c2 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(g, float64(0))
	if uint64(c2) < 4294967296 {
		goto bd
	}
	bx = 2
be:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bx
	by = bw
	goto bc
bd:
	bx = 1
	goto be
a9:
	c3 = -2243003720663040
	goto ba
am:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hK
	Fn1867(m, b+2256, b+896, 68168, 1266456)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = di
	dj = 4680614402372665344
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dj
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hN
	Fn1159(m, b+2304, b+880, b+864, b+848)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto b
an:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bC = 72
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[3]))))
	aC = bB * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	if uint32(e6) <= uint32(ae) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4]))) = ae + bD
	e7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(e7+int32(uint32(ae)>>4)))) = uint8(bC)
	K = ae
bg:
	af = bA + K
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	c9 = 4680614402372665344
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c9
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c9
	bE = b + 768
	h = *(*float64)(unsafe.Add(a, uint32(bE)))
	db = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	dc = db + -1
	if 3 < uint64(dc) {
		goto o
	}
	switch base.I32_wrap_i64(dc) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bh
	}
	dd = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(dd) {
		goto bi
	}
	de = dd
bj:
	ar = de
A:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = fc + K
	*(*int32)(unsafe.Add(a, uint32(bI))) = 1
	if ar == 0 {
		goto bk
	}
	dg = ar
bl:
	*(*int64)(unsafe.Add(a, uint32(bI+fb)+16)) = dg
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	dh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(K)
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hE
	Fn804(m, b+2288, b+752, b+736)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto ao
bf:
	e8 = Fn1760(m, bD, bC)
	a = m.M
	K = e8
	goto bg
o:
	ar = db<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto A
bh:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto o
	}
bm:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	bH = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bn:
	ar = base.I64_extend_i32_u(bH) | -2212217395085312
	goto A
bi:
	de = 9221120237041090560
	goto bj
B:
	e9 = 0
	bF = Fn1738(m, e9, 4)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = bF + fa
	df = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(h, float64(0))
	if uint64(df) < 4294967296 {
		goto bo
	}
	bG = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bG
	bH = bF
	goto bn
bo:
	bG = 1
	goto bp
bk:
	dg = -2243003720663040
	goto bl
aj:
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h1
	Fn1867(m, b+2256, b+688, 68168, 1266528)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dv
	dw = 4680616051640107008
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dw
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h4
	Fn1159(m, b+2304, b+672, b+656, b+640)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto b
ak:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bL = 72
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[3]))))
	aE = bK * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	fl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	if uint32(fl) <= uint32(ag) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4]))) = ag + bM
	fm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fm+int32(uint32(ag)>>4)))) = uint8(bL)
	L = ag
br:
	ah = bJ + L
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	dm = 4680616051640107008
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dm
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dm
	bN = b + 560
	i = *(*float64)(unsafe.Add(a, uint32(bN)))
	do = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	dp = do + -1
	if 3 < uint64(dp) {
		goto p
	}
	switch base.I32_wrap_i64(dp) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bs
	}
	dq = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(dq) {
		goto bt
	}
	dr = dq
bu:
	as = dr
C:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = fr + L
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	if as == 0 {
		goto bv
	}
	dt = as
bw:
	*(*int64)(unsafe.Add(a, uint32(bR+fq)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(L)
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hV
	Fn804(m, b+2288, b+544, b+528)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto al
bq:
	fn = Fn1760(m, bM, bL)
	a = m.M
	L = fn
	goto br
p:
	as = do<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto C
bs:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto p
	}
bx:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	bQ = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
by:
	as = base.I64_extend_i32_u(bQ) | -2212217395085312
	goto C
bt:
	dr = 9221120237041090560
	goto bu
D:
	fo = 0
	bO = Fn1738(m, fo, 4)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bO + fp
	ds = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(i, float64(0))
	if uint64(ds) < 4294967296 {
		goto bz
	}
	bP = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bP
	bQ = bO
	goto by
bz:
	bP = 1
	goto bA
bv:
	dt = -2243003720663040
	goto bw
ag:
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ij
	Fn1867(m, b+2256, b+480, 68168, 1266600)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dI
	dJ = 4680617700907548672
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dJ
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	in = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = im
	Fn1159(m, b+2304, b+464, b+448, b+432)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto b
ah:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bU = 72
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[3]))))
	aG = bT * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	fA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5])))
	if uint32(fA) <= uint32(ai) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4]))) = ai + bV
	fB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(ai)>>4)))) = uint8(bU)
	N = ai
bC:
	aj = bS + N
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	dz = 4680617700907548672
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dz
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dz
	bW = b + 352
	j = *(*float64)(unsafe.Add(a, uint32(bW)))
	dB = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	dC = dB + -1
	if 3 < uint64(dC) {
		goto q
	}
	switch base.I32_wrap_i64(dC) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bD
	}
	dD = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dD) {
		goto bE
	}
	dE = dD
bF:
	at = dE
E:
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = fG + N
	*(*int32)(unsafe.Add(a, uint32(b0))) = 1
	if at == 0 {
		goto bG
	}
	dG = at
bH:
	*(*int64)(unsafe.Add(a, uint32(b0+fF)+16)) = dG
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	dH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dH
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(N)
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ic
	Fn804(m, b+2288, b+336, b+320)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto ai
bB:
	fC = Fn1760(m, bV, bU)
	a = m.M
	N = fC
	goto bC
q:
	at = dB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto E
bD:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto q
	}
bI:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bZ = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bJ:
	at = base.I64_extend_i32_u(bZ) | -2212217395085312
	goto E
bE:
	dE = 9221120237041090560
	goto bF
F:
	fD = 0
	bX = Fn1738(m, fD, 4)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = bX + fE
	dF = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(j, float64(0))
	if uint64(dF) < 4294967296 {
		goto bK
	}
	bY = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bY
	bZ = bX
	goto bJ
bK:
	bY = 1
	goto bL
bG:
	dG = -2243003720663040
	goto bH
H:
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iA
	Fn1867(m, b+2256, b+144, 68168, 1266168)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	dN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dN
	dO = 4680610004326154240
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dO
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iD
	Fn1159(m, b+2304, b+128, b+112, b+96)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto b
I:
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	b3 = 72
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[3]))))
	aI = b2 * 12
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	fP = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	if uint32(fP) <= uint32(ak) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4]))) = ak + b4
	fQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fQ+int32(uint32(ak)>>4)))) = uint8(b3)
	al = ak
bN:
	am = b1 + al
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = -536561674269216
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 2
	b5 = 16
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al + b5
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	dM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dM
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(al)
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iu
	Fn804(m, b+2288, b+b5, b)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto J
bM:
	fR = Fn1760(m, b4, b3)
	a = m.M
	al = fR
	goto bN
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, c, d, j int32
	var e, f, k, l, n, o, p, q, g int64
	var r float64
	h = m.G0
	a = h - 112
	m.G0 = a
	e = 4644477853214179328
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	k = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn807(m, a+96, a+48, a+32, 132808088)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+104))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+96))
	d = 0
	if base.B2i32(c != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != d) == d {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn816(m, a+64, a+16, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 112
	return
b:
	return
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, cq, r, J, ak, h, al, cr, cs, am, an, ct, cu, K, ao int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ap, v, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aq, ar, as, cT, cU, at int64
	var cV, cW, cX, au, av, aw, cY, cZ, ax, ay, c0, c1, az, aA, c2, c3 int64
	var aB, aC, c4, c5, c6, c7, aD, aE, c8, c9, aF, aG, da, db, dc, dd int64
	var de, df, aH, aI, dg, dh, aJ, aK, aL, aM, di, dj, aN, aO, dk, dl int64
	var aP, dm, dn, aQ, aR, do, dp, aS, aT, dq, dr, aU, ds, dt, aV, aW int64
	var du, dv, aX, aY, aZ, a0, dw, dx, dy, dz, a1, a2, dA, dB, L, dC int64
	var dD, dE, N, a3, a4, a5, dF, dG, dH, dI, dJ, a6, a7, dK, dL, O int64
	var dM, dN, dO, P, a8, a9, ba, dP, dQ, dR, dS, dT, bb, bc, dU, dV int64
	var Q, dW, dX, dY, R, bd, be, bf, dZ, d0, d1, d2, d3, bg, d4, d5 int64
	var bh, bi, d6, d7, S, bj, d8, d9, bk, bl, ea, eb, T, bm, bn, ec int64
	var ed, bo, bp, bq, br, bs, ee, ef, eg, eh, ei, bt, bu, ej, ek, el int64
	var em, bv, bw, en, eo, bx, by, ep, eq, bz, er, es, et, eu, ev, bA int64
	var bB, ew, ex, bC, ey, ez, eA, eB, eC, eD, eE int64
	var eF, b, U, i, eG, eH, eI, bD, eJ, eK, eL, bE, eM, eN, eO, w int32
	var eP, eQ, bF, eR, eS, eT, eU, eV, eW, eX, eY, bG, eZ, bH, bI, V int32
	var x, e0, e1, e2, e3, y, e4, e5, z, bJ, bK, bL, e6, bM, bN, bO int32
	var e7, bP, bQ, bR, bS, e8, bT, bU, bV, e9, bW, bX, bY, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, W, fq, fr int32
	var fs, A, X, ft, fu, Y, fv, fw, fx, B, Z, fy, fz, aa, fA, fB int32
	var fC, C, ab, fD, fE, fF, fG, ac, fH, fI, fJ, D, fK, fL, ad, fM int32
	var fN, fO, E, fP, s, j, fQ, d, bZ, b0, fR, F, fS, fT, t, k int32
	var fU, e, b1, b2, fV, G, u, l, fW, f, b3, b4, fX, H, fY, fZ int32
	var f0, f1, f2 int32
	var f3, f4, I, ae, b5, f5, f6, f7, f8, f9, n, o, p, q, ga, gb float64
	var b6, b7, b8, b9, af, ca, cb, cc, cd, ag, ce, cf, cg, ch, ah, gc float64
	var gd, ci, cj, ck, cl, ai, cm, cn, co, cp, aj, ge, gf, gg, gh, gi float64
	var gj, gk, gl, gm, gn, gp, gq float64
	c = 0
	eF = m.G0
	b = eF - 2080
	m.G0 = b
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
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	f3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = U + base.I32_trunc_sat_f64_u(f3)
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(eG) < 2 {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(eH) < 2 {
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int64)(unsafe.Add(a, uint32(U+eI)+8))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	ae = base.F64_reinterpret_i64(g)
	J = 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = ae
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if eJ == 0 {
		goto F
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eK != 0 {
		goto G
	}
F:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ak
d:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cs
	am = 4675521464512806912
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = an
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = an
	Fn723(m, b+2064, b+1312, b+1296)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	K = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	ao = K & 4294967295
	if ao != 0 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(b5) != 0 {
		goto t
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	Fn809(m, l0, b+16, b)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
e:
	m.G0 = b + 2080
	return
H:
	Fn1758(m, 42, 47600)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1758(m, 42, 47496)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1758(m, 42, 47288)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn1758(m, 42, 47224)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1758(m, 42, 47128)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = b + 2000
	eZ = 2
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[3]))))
	V = bH * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(e0) <= uint32(x) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = x + bI
	e1 = *(*int32)(unsafe.Add(a, _consts[6]))
	e2 = 7
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(x)>>4)))) = uint8(e2)
	y = x
N:
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bG))) = base.F64_convert_i32_u(y)
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = e5 + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(eZ)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(e4)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	bJ = y + 16
	bK = 2147483647
	if uint32(bJ) < uint32(bK) {
		goto O
	}
	bL = bK
P:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 7
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(f9))
	av = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cZ
	Fn616(m, b+2064, b+1152, b+1136)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto u
	}
	bO = base.I32_trunc_sat_f64_s(n)
Q:
	ax = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ay
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ay
	Fn616(m, b+1872, b+1120, b+1104)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto v
	}
	bR = base.I32_trunc_sat_f64_s(o)
R:
	bS = bR | bO
	if bS == 0 {
		goto S
	}
	az = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aA
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aA
	Fn616(m, b+2064, b+1088, b+1072)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto w
	}
	bV = base.I32_trunc_sat_f64_s(p)
T:
	aB = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aC
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	Fn616(m, b+1872, b+1056, b+1040)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bY = base.I32_trunc_sat_f64_s(q)
U:
	if bY|bV != 0 {
		goto L
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c7
	aD = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aE
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	Fn807(m, b+1984, b+1024, b+1008, -1892672149)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aF
	aG = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	da = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dd
	Fn810(m, b+2064, b+992, b+976, b+960, -1892672149)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = df
	aH = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dh
	Fn807(m, b+2064, b+944, b+928, 1512546099)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aK
	aL = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	di = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	Fn810(m, b+2064, b+912, b+896, b+880, 1512546099)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aN = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dl
	Fn807(m, b+1744, b+864, b+848, -1892672149)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if ff != 0 {
		goto V
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(ga) == 0 {
		goto W
	}
V:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dn
	aQ = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	Fn807(m, b+1712, b+832, b+816, -1892672149)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if fh != 6 {
		goto K
	}
W:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aR
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dp
	aS = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	Fn807(m, b+1680, b+800, b+784, 1512546099)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if fj != 0 {
		goto X
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(gb) == 0 {
		goto g
	}
X:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aT
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dr
	aU = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aT
	Fn807(m, b+1648, b+768, b+752, 1512546099)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if fl == 6 {
		goto g
	}
	Fn1758(m, 42, 47256)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1758(m, 42, 47040)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1758(m, 42, 46960)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 46880)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1758(m, 42, 7248)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if g&4398046511104 == 0 {
		goto aa
	}
	bD = b + 2064
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	I = f4
	r = cq
ab:
	if r == 0 {
		goto c
	}
	if r != 7 {
		ae = I
		J = r
		goto s
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
	ae = I
	J = r
	goto s
aa:
	I = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	r = int64(uint64(g)>>43) & 255
	goto ab
G:
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = *(*int64)(unsafe.Add(a, uint32(U+eL)))
	if h == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = al
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = al
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		bE = b + 2064
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return
t:
	if ao != 6 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = K
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cF
	Fn1166(m, b+2000, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cG
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ap
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	w = base.I32_trunc_sat_f64_u(f5)
	v = ap & 4294967295
	if v != 0 {
		goto y
	}
	if w != 0 {
		goto y
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cK
	Fn809(m, b+2064, b+1184, b+1168)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cM
	if w != 0 {
		goto f
	}
ad:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if eS != 0 {
		goto z
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(f6) != 0 {
		goto z
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto e
y:
	bF = base.I32_wrap_i64(v)
	if bF&-129 == 67 {
		goto h
	}
	if bF < 6 {
		goto h
	}
	if base.B2i32(v == 7)&base.B2i32(w == 0) != 0 {
		goto h
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cQ
	Fn809(m, b+2064, b+1216, b+1200)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cS
	if v != 0 {
		goto f
	}
	if w != 0 {
		goto f
	}
	goto ad
ac:
	Fn1758(m, 42, 46808)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ar = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = as
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn807(m, b+2064, b+64, b+48, 378559351)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = at
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cV
	if base.I32_wrap_i64(at) != 2 {
		goto ae
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(f7) == 0 {
		goto Z
	}
ae:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	Fn497(m, b+2064, b+32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(f8, float64(0)) != 0 {
		goto Y
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
M:
	e3 = Fn1760(m, bI, 7)
	a = m.M
	y = e3
	goto N
O:
	bL = bJ
	goto P
u:
	if base.F64_lt(n, float64(0)) != 0 {
		goto af
	}
	bM = 2147483647
ag:
	if base.F64_ne(n, n) != 0 {
		goto ah
	}
	bN = bM
ai:
	bO = bN
	goto Q
af:
	bM = -2147483648
	goto ag
ah:
	bN = 0
	goto ai
v:
	if base.F64_lt(o, float64(0)) != 0 {
		goto aj
	}
	bP = 2147483647
ak:
	if base.F64_ne(o, o) != 0 {
		goto al
	}
	bQ = bP
am:
	bR = bQ
	goto R
aj:
	bP = -2147483648
	goto ak
al:
	bQ = 0
	goto am
g:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dJ
	a6 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a7
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	Fn807(m, b+2064, b+560, b+544, -2091850227)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = O
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dM
	if 1 < uint64(O+-1) {
		goto an
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cb = float64(0)
	Z = base.F64_gt(ca, cb) | base.F64_lt(ca, cb)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(Z)
	a8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a8
	a9 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ba
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dR
	Fn810(m, b+2064, b+512, b+496, b+480, -2091850227)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dT
	bb = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dV
	Fn807(m, b+2064, b+464, b+448, 378559351)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Q
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dW
	if 1 < uint64(Q+-1) {
		goto ao
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cf = float64(0)
	ab = base.F64_gt(ce, cf) | base.F64_lt(ce, cf)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(ab)
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bd
	be = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bf
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d1
	Fn810(m, b+2064, b+416, b+400, b+384, 378559351)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d3
	Fn497(m, b+2064, b+368)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if fF != 0 {
		goto C
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(gc) != 0 {
		goto C
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(gd, float64(0)) != 0 {
		goto J
	}
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bg
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d5
	bh = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	Fn807(m, b+1488, b+112, b+96, 378559351)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(bi+-1) {
		goto ap
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) != 1 {
		goto i
	}
b:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eE
	goto e
S:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dt
	aV = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aW
	du = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	Fn807(m, b+2064, b+736, b+720, 344506837)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aY
	aZ = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	Fn810(m, b+2064, b+704, b+688, b+672, 344506837)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dz
	a1 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dB
	Fn807(m, b+2064, b+656, b+640, 1217607948)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = L
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dC
	if 1 < uint64(L+-1) {
		goto aq
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	b7 = float64(0)
	X = base.F64_gt(b6, b7) | base.F64_lt(b6, b7)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(X)
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a3
	a4 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a5
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dH
	Fn810(m, b+2064, b+608, b+592, b+576, 1217607948)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto g
w:
	if base.F64_lt(p, float64(0)) != 0 {
		goto ar
	}
	bT = 2147483647
as:
	if base.F64_ne(p, p) != 0 {
		goto at
	}
	bU = bT
au:
	bV = bU
	goto T
ar:
	bT = -2147483648
	goto as
at:
	bU = 0
	goto au
x:
	if base.F64_lt(q, float64(0)) != 0 {
		goto av
	}
	bW = 2147483647
aw:
	if base.F64_ne(q, q) != 0 {
		goto ax
	}
	bX = bW
ay:
	bY = bX
	goto U
av:
	bW = -2147483648
	goto aw
ax:
	bX = 0
	goto ay
aq:
	if base.B2i32(L == 0) != 0 {
		X = 0
		goto D
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dE
	W = b + 624
	N = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if N != 1 {
		goto az
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(W)))
	b9 = float64(0)
	A = base.F64_gt(b8, b9) | base.F64_lt(b8, b9)
j:
	X = A
	goto D
az:
	af = *(*float64)(unsafe.Add(a, uint32(W)))
	if N&-129 == 67 {
		fq = 0
		fr = *(*int32)(unsafe.Add(a, _consts[1]))
		fs = *(*int32)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(af))))
		A = base.B2i32(fs != fq)
		goto j
	}
	if N == 4 {
		A = base.F64_ne(af, float64(0))
		goto j
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(af) != 0)
	goto j
an:
	if base.B2i32(O == 0) != 0 {
		Z = 0
		goto A
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	Y = b + 528
	P = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if P != 1 {
		goto aA
	}
	cc = *(*float64)(unsafe.Add(a, uint32(Y)))
	cd = float64(0)
	B = base.F64_gt(cc, cd) | base.F64_lt(cc, cd)
k:
	Z = B
	goto A
aA:
	ag = *(*float64)(unsafe.Add(a, uint32(Y)))
	if P&-129 == 67 {
		fv = 0
		fw = *(*int32)(unsafe.Add(a, _consts[1]))
		fx = *(*int32)(unsafe.Add(a, uint32(fw+base.I32_trunc_sat_f64_u(ag))))
		B = base.B2i32(fx != fv)
		goto k
	}
	if P == 4 {
		B = base.F64_ne(ag, float64(0))
		goto k
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto k
ao:
	if base.B2i32(Q == 0) != 0 {
		ab = 0
		goto B
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dY
	aa = b + 432
	R = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if R != 1 {
		goto aB
	}
	cg = *(*float64)(unsafe.Add(a, uint32(aa)))
	ch = float64(0)
	C = base.F64_gt(cg, ch) | base.F64_lt(cg, ch)
l:
	ab = C
	goto B
aB:
	ah = *(*float64)(unsafe.Add(a, uint32(aa)))
	if R&-129 == 67 {
		fA = 0
		fB = *(*int32)(unsafe.Add(a, _consts[1]))
		fC = *(*int32)(unsafe.Add(a, uint32(fB+base.I32_trunc_sat_f64_u(ah))))
		C = base.B2i32(fC != fA)
		goto l
	}
	if R == 4 {
		C = base.F64_ne(ah, float64(0))
		goto l
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0)
	goto l
C:
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bj
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	bk = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	Fn807(m, b+1456, b+352, b+336, 378559351)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bl+-1) {
		goto aC
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) != 1 {
		goto m
	}
	goto b
i:
	Fn1758(m, 42, 47384)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if bi == 0 {
		goto i
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	ac = b + 80
	S = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if S != 1 {
		goto aD
	}
	ck = *(*float64)(unsafe.Add(a, uint32(ac)))
	cl = float64(0)
	D = base.F64_gt(ck, cl) | base.F64_lt(ck, cl)
n:
	if D != 0 {
		goto b
	}
	goto i
aD:
	ai = *(*float64)(unsafe.Add(a, uint32(ac)))
	if S&-129 == 67 {
		fH = 0
		fI = *(*int32)(unsafe.Add(a, _consts[1]))
		fJ = *(*int32)(unsafe.Add(a, uint32(fI+base.I32_trunc_sat_f64_u(ai))))
		D = base.B2i32(fJ != fH)
		goto n
	}
	if S == 4 {
		D = base.F64_ne(ai, float64(0))
		goto n
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto n
m:
	bm = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bn
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	Fn807(m, b+2064, b+304, b+288, 378559351)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bq
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	s = b + 272
	j = b + 256
	fQ = m.G0
	d = fQ - 32
	m.G0 = d
	bs = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if bs != 1 {
		goto aE
	}
	ee = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ge = *(*float64)(unsafe.Add(a, uint32(s)))
	gf = *(*float64)(unsafe.Add(a, uint32(j)))
	F = base.B2i32(ee == 1) & base.F64_eq(ge, gf)
o:
	m.G0 = d + 32
	if F == 0 {
		goto I
	}
	bt = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bu
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn807(m, b+2064, b+240, b+224, 1217607948)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = em
	bv = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	en = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eo
	Fn807(m, b+1376, b+208, b+192, 1217607948)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bx
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eq
	t = b + 176
	k = b + 160
	fU = m.G0
	e = fU - 32
	m.G0 = e
	bz = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if bz != 1 {
		goto aF
	}
	er = *(*int64)(unsafe.Add(a, uint32(k)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(t)))
	gj = *(*float64)(unsafe.Add(a, uint32(k)))
	G = base.B2i32(er == 1) & base.F64_eq(gi, gj)
p:
	m.G0 = e + 32
	bA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bA
	bB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ex
	u = b + 144
	l = b + 128
	fW = m.G0
	f = fW - 32
	m.G0 = f
	bC = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if bC != 1 {
		goto aG
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l)+8))
	gm = *(*float64)(unsafe.Add(a, uint32(u)))
	gn = *(*float64)(unsafe.Add(a, uint32(l)))
	H = base.B2i32(ey == 1) & base.F64_eq(gm, gn)
q:
	m.G0 = f + 32
	if G == 0 {
		goto b
	}
	if H == 0 {
		goto b
	}
	if bS == 0 {
		goto H
	}
	goto b
aC:
	if bl == 0 {
		goto m
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eb
	ad = b + 320
	T = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if T != 1 {
		goto aH
	}
	co = *(*float64)(unsafe.Add(a, uint32(ad)))
	cp = float64(0)
	E = base.F64_gt(co, cp) | base.F64_lt(co, cp)
r:
	if E != 0 {
		goto b
	}
	goto m
aH:
	aj = *(*float64)(unsafe.Add(a, uint32(ad)))
	if T&-129 == 67 {
		fM = 0
		fN = *(*int32)(unsafe.Add(a, _consts[1]))
		fO = *(*int32)(unsafe.Add(a, uint32(fN+base.I32_trunc_sat_f64_u(aj))))
		E = base.B2i32(fO != fM)
		goto r
	}
	if T == 4 {
		E = base.F64_ne(aj, float64(0))
		goto r
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto r
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b0 = base.I32_wrap_i64(bs)
	if b0&-129 != 67 {
		goto aI
	}
	if bZ&-129 == 67 {
		ef = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = ef
		eg = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d))) = eh
		ei = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = ei
		fR = Fn1850(m, d+16, d)
		a = m.M
		F = fR
		goto o
	}
aI:
	if b0 != bZ {
		F = 0
		goto o
	}
	gg = *(*float64)(unsafe.Add(a, uint32(s)))
	gh = *(*float64)(unsafe.Add(a, uint32(j)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(gg) == base.I32_trunc_sat_f64_u(gh))
	goto o
aF:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b2 = base.I32_wrap_i64(bz)
	if b2&-129 != 67 {
		goto aJ
	}
	if b1&-129 == 67 {
		es = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = es
		et = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e))) = eu
		ev = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ev
		fV = Fn1850(m, e+16, e)
		a = m.M
		G = fV
		goto p
	}
aJ:
	if b2 != b1 {
		G = 0
		goto p
	}
	gk = *(*float64)(unsafe.Add(a, uint32(t)))
	gl = *(*float64)(unsafe.Add(a, uint32(k)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(gk) == base.I32_trunc_sat_f64_u(gl))
	goto p
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b4 = base.I32_wrap_i64(bC)
	if b4&-129 != 67 {
		goto aK
	}
	if b3&-129 == 67 {
		ez = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = eC
		fX = Fn1850(m, f+16, f)
		a = m.M
		H = fX
		goto q
	}
aK:
	if b4 != b3 {
		H = 0
		goto q
	}
	gp = *(*float64)(unsafe.Add(a, uint32(u)))
	gq = *(*float64)(unsafe.Add(a, uint32(l)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(gp) == base.I32_trunc_sat_f64_u(gq))
	goto q
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, aS, aT int64
	var du, dv, dw, dx, aU, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, aV, dM, dN, aW, d, aX, dO, dP, dQ, dR, aY, aZ, dS int64
	var dT, a0, dU, dV, a1, dW, dX, dY, dZ, d0, a2, d1, d2, d3, a3, d4 int64
	var d5, d6, d7, d8, d9, ea, ab, eb, ec, r, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, a4, a5, a6, a7, er, es, et, eu int64
	var a8, a9, ev, ew, ba, ex, ey, bb, ez, eA, eB, eC, eD, bc, eE, eF int64
	var ac, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, ad, eS, ae int64
	var eT, eU, eV, eW, bd, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, be, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, bf, fk, fl int64
	var bg, fm, fn, af, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, ag, fy int64
	var fz, fA, fB int64
	var fC, b, i, fD, fE, bh, fF, fG, fH, bi, bj, bk, fI, fJ, fK, fL int32
	var bl, c, j, F, fM, ah, s, bm, bn, bo, bp, G, bq, fN, fO, br int32
	var bs, t, ai, fP, bt, fQ, bu, bv, fR, bw, H, fS, aj, ak, I, bx int32
	var by, fT, J, al, K, fU, bz, u, bA, bB, fV, bC, bD, fW, bE, am int32
	var fX, fY, bF, an, bG, bH, v, bI, fZ, f0, ao, ap, aq, f1, bJ, f2 int32
	var k, f3, bK, f4, f5, f6, L, ar, f7, f8, bL, bM, bN, bO, bP, N int32
	var f9, as, at, ga, bQ, bR, gb, O, bS, gc, bT, bU, gd, bV, bW, au int32
	var bX, ge, gf, gg, bY, gh, bZ, gi, gj, gk, b0, gl, gm, b1, gn, gp int32
	var l, b2, b3, av, n, P, gq, aw, w, b4, Q, b5, gr, gs, b6, b7 int32
	var x, ax, gt, b8, gu, b9, ca, gv, cb, R, gw, ay, az, S, cc, cd int32
	var gx, T, aA, U, gy, ce, y, cf, cg, gz, ch, ci, gA, cj, aB, gB int32
	var gC, ck, aC, cl, cm, z, cn, gD, gE, aD, aE, aF, gF, co, gG, o int32
	var gH, cp, gI, gJ, gK, aG, V, gL, gM, cq, cr, cs, ct, cu, W, gN int32
	var aH, aI, gO, cv, cw, gP, X, cx, gQ, cy, cz, gR, cA, cB, aJ, cC int32
	var gS, gT, gU, cD, gV, cE, gW, gX, cF, cG, Y, gY, cH, aK, cI, gZ int32
	var A, cJ, cK, cL, g0, g1, cM, cN, g2, g3, aL, B, g4, cO, aM, cP int32
	var g5, cQ, cR, cS, g6, g7, cT, cU, g8, cV, g9, aN, ha, hb, hc, Z int32
	var hd, he, hf, hg, hh, C, g, cW, cX, hi, cY, cZ, c0, hj, c1, c2 int32
	var hk, c3, c4, hl, hm, hn, c5, ho, hp, aO, hq, hr, hs, aP, ht, hu int32
	var c6, hv, hw, hx int32
	var hy, e, hz, c7, f, hA, D, p, hB, hC, hD, c8, c9, hE, da, aQ float64
	var hF, E, q, hG, db, hH, hI, hJ, hK, dc, dd, de, df, aR, hL, aa float64
	var hM, dg float64
	h = 0
	fC = m.G0
	b = fC - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 33 {
		goto P
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn800(m, b+944, b+48, b+32, b+16, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
b:
	m.G0 = b + 960
	return
P:
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ds
	if i != 9 {
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	hy = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = fE + base.I32_trunc_sat_f64_u(hy)
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+20)))
	if fF != 0 {
		goto e
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt&4294967167 != 67 {
		goto e
	}
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aS
	aT = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aT
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	fG = Fn1850(m, b+832, b+816)
	a = m.M
	if fG == 0 {
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fH != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(e, base.F64_trunc(e)) != 0 {
		goto e
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto Q
	}
	if base.F64_lt(base.F64_div(float64(1), e), float64(0)) != 0 {
		goto e
	}
Q:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	bk = base.I32_trunc_sat_f64_s(e)
R:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bk
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	goto b
a:
	return
e:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(aU) == 7 {
		aW = aU
		goto o
	}
	if 11 < uint32(i+-80) {
		goto S
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dD
	Fn828(m, l0, b+752, b+736, b+720)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto b
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto T
	}
	bi = 2147483647
U:
	if base.F64_ne(e, e) != 0 {
		goto V
	}
	bj = bi
W:
	bk = bj
	goto R
T:
	bi = -2147483648
	goto U
V:
	bj = 0
	goto W
o:
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bl = base.I32_trunc_sat_f64_u(c7)
	if bl == 0 {
		goto X
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + bl
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if F != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c7
	fM = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = fM * 20
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bm = ah + s
	if base.I32_wrap_i64(d) != 5 {
		goto Z
	}
	if ah < 1 {
		goto d
	}
	bn = base.I32_trunc_sat_f64_u(f)
	bo = 2147483647
	if uint32(bn) < uint32(bo) {
		goto aa
	}
	bp = bo
ab:
	G = s
ac:
	bq = c + G
	fN = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if fN != bp {
		goto ad
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bq+18))))
	if fO&255 == 5 {
		k = G
		goto h
	}
ad:
	br = G + 20
	if br < bm {
		G = br
		goto ac
	}
d:
	if i != 7 {
		goto ae
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dW
	bX = base.I32_wrap_i64(a1)
	if bX == 7 {
		goto p
	}
	if bX != 33 {
		goto af
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dY
	Fn799(m, b+928, b+512)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
q:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d3
ag:
	r = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	ed = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ed
	if r == 0 {
		goto g
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if r != 7 {
		goto ah
	}
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto g
	}
ah:
	b1 = base.I32_wrap_i64(r)
	if b1 == 7 {
		a4 = r
		da = c9
		goto r
	}
	if b1 != 33 {
		goto ai
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = el
	Fn800(m, b+944, b+480, b+464, b+448, b+432)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = en
	goto b
S:
	if i != 36 {
		goto s
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dH
	Fn651(m, b+848, b+800, b+784)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if fK != 0 {
		goto aj
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(hz) == 0 {
		goto s
	}
aj:
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	goto b
s:
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dL
	Fn797(m, b+896, b+768)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(aV) == 7 {
		aW = aV
		goto o
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dN
	goto b
t:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fx
	hM = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = base.I32_trunc_sat_f64_u(hM)
	cW = c + g
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dg = *(*float64)(unsafe.Add(a, uint32(l3)))
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(cW)+6)))
	if hi != 0 {
		goto ak
	}
	cY = c + cX + C*20
	*(*uint8)(unsafe.Add(a, uint32(cY)+17)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(cY)+8)) = dg
al:
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto f
	}
	if g == 0 {
		goto f
	}
	hj = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c1 == hj {
		goto f
	}
	c2 = int32(uint32(g) >> 4)
	if uint32(g) < uint32(c1) {
		goto am
	}
	hk = *(*int32)(unsafe.Add(a, _consts[20]))
	c3 = int32(uint32(g) >> 5)
	c4 = hk + c3&134217472 + c3&224
	fy = *(*int64)(unsafe.Add(a, uint32(c4)))
	fz = *(*int64)(unsafe.Add(a, uint32(c4)+16))
	if fy&(int64(1)<<(uint(base.I64_extend_i32_u(c2))%64))&(fz^-1) == 0 {
		goto an
	}
am:
	hl = *(*int32)(unsafe.Add(a, _consts[21]))
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(hl+int32(uint32(g)>>9)))) = uint8(hm)
an:
	hn = *(*int32)(unsafe.Add(a, _consts[6]))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(hn+c2))))
	if c5 == 7 {
		goto f
	}
	if c5 == 246 {
		goto f
	}
	ho = 7
	hp = *(*int32)(unsafe.Add(a, _consts[22]))
	aO = int32(uint32(g) >> 13)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp+aO))))
	switch hq + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
f:
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fB
	goto b
g:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fj
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bf
	cV = base.I32_wrap_i64(bf)
	if cV == 7 {
		goto u
	}
	if cV != 33 {
		goto aq
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fl
	Fn501(m, b+944, b+128)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(bg+-1) {
		goto ar
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+944))
	dd = float64(0)
	aa = base.F64_convert_i32_u(base.F64_gt(dc, dd) | base.F64_lt(dc, dd) ^ 1)
k:
	if base.F64_eq(aa, float64(0)) != 0 {
		goto v
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	goto b
w:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e7
	g4 = *(*int32)(unsafe.Add(a, _consts[15]))
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cO = c + base.I32_trunc_sat_f64_u(hJ)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(cO)+6)))
	if aM != 0 {
		goto as
	}
	cP = cO + 12
at:
	g5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if aM != 0 {
		goto au
	}
	cQ = 20
av:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c+g5+B*cQ+16))))
	if cR&1 == 0 {
		goto aw
	}
	hK = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cS = c + base.I32_trunc_sat_f64_u(hK)
	g6 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+6)))
	if g7 != 0 {
		goto ax
	}
	cT = B*20 + 8
ay:
	cU = *(*int32)(unsafe.Add(a, uint32(c+cT+g6)+4))
	if cU != 0 {
		goto az
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e9
	goto b
l:
	B = aL + -1
	goto w
X:
	Fn1758(m, 42, 6328)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eU
	gY = *(*int32)(unsafe.Add(a, _consts[15]))
	hH = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cH = c + base.I32_trunc_sat_f64_u(hH)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+6)))
	if aK != 0 {
		goto aA
	}
	cI = cH + 12
aB:
	gZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	A = Y + -1
	if aK != 0 {
		goto aC
	}
	cJ = 20
aD:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c+gZ+A*cJ+16))))
	if cK&1 == 0 {
		goto aE
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cL = c + base.I32_trunc_sat_f64_u(hI)
	g0 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(cL)+6)))
	if g1 != 0 {
		goto aF
	}
	cM = A*20 + 8
aG:
	cN = *(*int32)(unsafe.Add(a, uint32(c+cM+g0)+4))
	if cN != 0 {
		goto aH
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
	goto b
aI:
	Y = ar + 1
	goto j
x:
	if au != 0 {
		Y = au
		goto j
	}
	goto d
y:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aJ
	}
	bV = 2147483647
aK:
	if base.F64_ne(p, p) != 0 {
		goto aL
	}
	bW = bV
aM:
	au = bW
	goto x
Y:
	if base.I32_wrap_i64(d) != 5 {
		goto aN
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bK == 0 {
		goto d
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[15]))
	f6 = *(*int32)(unsafe.Add(a, uint32(c+f5+F*24)+8))
	L = f6 + c + 17
	ar = f4
aO:
	f7 = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if f7 != base.I32_trunc_sat_f64_u(f) {
		goto aP
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if f8&255 == 5 {
		goto aI
	}
aP:
	bL = ar + 1
	if bK != bL {
		L = L + 12
		ar = bL
		goto aO
	}
	goto d
h:
	if k == 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-f3), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto y
	}
	au = base.I32_trunc_sat_f64_s(p)
	goto x
Z:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bs&8 != 0 {
		goto aQ
	}
	if ah < 1 {
		goto d
	}
	t = s
aR:
	ai = c + t
	fP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fP != l4 {
		goto aS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bt == base.I32_trunc_sat_f64_u(f) {
		k = t
		goto h
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(ai+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	dO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dP
	fQ = Fn1850(m, b+624, b+608)
	a = m.M
	if fQ != 0 {
		k = t
		goto h
	}
aS:
	bu = t + 20
	if bu < bm {
		t = bu
		goto aR
	}
	goto d
aa:
	bp = bn
	goto ab
aQ:
	if bs&32 == 0 {
		goto aT
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dR
	bv = b + 944
	fR = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	hA = *(*float64)(unsafe.Add(a, uint32(b+672)))
	H = bw + base.I32_trunc_sat_f64_u(hA)
	fS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = bw + fS
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+19)))
	I = ak & 31
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	by = int32(1) << (uint(ak) % 32)
	if by < 16 {
		J = fR
		goto z
	}
	if 15 < uint32(I) {
		goto aU
	}
	D = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
aV:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto A
	}
	J = base.I32_trunc_sat_f64_s(D)
z:
	al = int32(int64(aj) + int64(int32(20)<<(uint(ak)%32)))
	if J == 0 {
		goto aW
	}
	base.MemoryFill(m, al, int32(0), J)
aW:
	if bx < 1 {
		goto aX
	}
	K = 0
aY:
	fU = *(*int32)(unsafe.Add(a, uint32(aj+K*20)))
	bz = fU
aZ:
	u = bz & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if by < 32769 {
		goto a0
	}
	bA = 2
	bB = al + int32(uint32(u)>>(uint(bA)%32))*20 + u<<(uint(bA)%32)&12
	fV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if fV != 0 {
		goto B
	}
	bC = K + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	am = bC
a1:
	if am != bx {
		K = am
		goto aY
	}
aX:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(bv))) = aY
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = aY
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	fY = fX & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(fY)
aT:
	bF = c + s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+19)))
	bG = int32(int64(bF) + int64(int32(20)<<(uint(an)%32)))
	bH = l4
a2:
	v = bH & int32(int64(int32(2)<<(uint(an)%32))+int64(int32(-1)))
	if int32(1)<<(uint(an)%32) < 32769 {
		goto a3
	}
	bI = 2
	fZ = *(*int32)(unsafe.Add(a, uint32(bG+int32(uint32(v)>>(uint(bI)%32))*20+v<<(uint(bI)%32)&12)))
	ao = fZ
a4:
	if ao == 0 {
		goto d
	}
	ap = s + -20 + ao*20
	aq = c + ap
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if f1 != l4 {
		goto a5
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bJ == base.I32_trunc_sat_f64_u(f) {
		k = ap
		goto h
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bJ)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aZ
	dS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dT
	f2 = Fn1850(m, b+656, b+640)
	a = m.M
	if f2 != 0 {
		k = ap
		goto h
	}
a5:
	bH = v + 1
	goto a2
A:
	fT = Fn1747(m, D)
	a = m.M
	J = fT
	goto z
aU:
	D = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto aV
a6:
	bE = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(bE)
	am = bE
	goto a1
B:
	bz = u + 1
	goto aZ
a0:
	bD = al + u>>3*20 + u<<1&14
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if fW == 0 {
		goto a6
	}
	goto B
a3:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(bG+v>>3*20+v<<1&14))))
	ao = f0
	goto a4
aN:
	if F == 1 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, _consts[15]))
	bN = F * 24
	bO = bM + bN
	bP = c + bO
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+6)))
	if 11 < uint32(N) {
		goto a7
	}
	if N == 0 {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	as = c + f9 + 8
	at = 0
a8:
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if ga == l4 {
		goto a9
	}
	bQ = at + 1
	if N != bQ {
		as = as + 12
		at = bQ
		goto a8
	}
	goto d
C:
	gc = *(*int32)(unsafe.Add(a, uint32(c+bS+bN)+8))
	bT = c + gc + O*12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU == base.I32_trunc_sat_f64_u(f) {
		Y = O
		goto j
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(bT+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bU)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a0
	dU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dV
	gd = Fn1850(m, b+704, b+688)
	a = m.M
	if gd == 0 {
		goto d
	}
	Y = O
	goto j
a9:
	O = at + 1
	bS = bM
	goto C
a7:
	bR = Fn942(m, bO, N, l4)
	a = m.M
	if bR == 0 {
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, _consts[15]))
	O = bR
	bS = gb
	goto C
aJ:
	bV = -2147483648
	goto aK
aL:
	bW = 0
	goto aM
ae:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d4
	bZ = base.I32_wrap_i64(a3)
	if bZ == 7 {
		goto D
	}
	if bZ != 33 {
		goto ba
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d6
	Fn799(m, b+928, b+544)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ab = d7
	c8 = hC
bb:
	if base.I32_wrap_i64(ab) == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c8
bc:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ec
	goto ag
p:
	hB = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bY = c + base.I32_trunc_sat_f64_u(hB)
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d1
	gh = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(gh)
	goto q
af:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d0
	Fn797(m, b+944, b+496)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if gg == 7 {
		goto p
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a2
	goto q
E:
	Fn714(m, b+944, i)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto bc
D:
	hD = *(*float64)(unsafe.Add(a, uint32(b)+944))
	b0 = c + base.I32_trunc_sat_f64_u(hD)
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(b0)+5)))
	gl = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ab = ea
	c8 = base.F64_convert_i32_s(gl)
	goto bb
ba:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	Fn797(m, b+944, b+528)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if gk != 7 {
		goto E
	}
	goto D
r:
	l = base.I32_trunc_sat_f64_u(f)
	b2 = 2147483647
	if uint32(l) < uint32(b2) {
		goto bd
	}
	b3 = b2
be:
	a5 = d & 4294967295
	a6 = a4
	aQ = da
bf:
	av = base.I32_trunc_sat_f64_u(aQ)
	if av == 0 {
		goto c
	}
	n = c + av
	P = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if P != 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aQ
	gq = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = gq * 20
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b4 = aw + w
	if a5 != 5 {
		goto bh
	}
	if aw < 1 {
		goto c
	}
	Q = w
bi:
	b5 = c + Q
	gr = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	if gr != b3 {
		goto bj
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b5+18))))
	if gs&255 == 5 {
		o = Q
		goto i
	}
bj:
	b6 = Q + 20
	if b6 < b4 {
		Q = b6
		goto bi
	}
c:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	ez = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ez
	cC = base.I32_wrap_i64(bb)
	if cC == 7 {
		goto F
	}
	if cC != 33 {
		goto bk
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eB
	Fn799(m, b+928, b+240)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
G:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eF
	ac = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	cE = base.I32_wrap_i64(ac)
	if cE == 7 {
		ae = ac
		goto H
	}
	if cE != 33 {
		goto bl
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eN
	Fn800(m, b+944, b+208, b+192, b+176, b+160)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eP
	goto b
ai:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	Fn797(m, b+880, b+416)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	hE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a4 = eq
	da = hE
	goto r
bd:
	b3 = l
	goto be
I:
	if aJ != 0 {
		aL = aJ
		goto l
	}
	goto c
J:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bm
	}
	cA = 2147483647
bn:
	if base.F64_ne(q, q) != 0 {
		goto bo
	}
	cB = cA
bp:
	aJ = cB
	goto I
bg:
	if a5 != 5 {
		goto bq
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if cp == 0 {
		goto c
	}
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[15]))
	gK = *(*int32)(unsafe.Add(a, uint32(c+gJ+P*24)+8))
	aG = gI
	V = c + 17 + gK
br:
	gL = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if gL != l {
		goto bs
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gM&255 == 5 {
		B = aG
		goto w
	}
bs:
	cq = aG + 1
	if cp != cq {
		aG = cq
		V = V + 12
		goto br
	}
	goto c
i:
	if o == 0 {
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-gH), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aJ = base.I32_trunc_sat_f64_s(q)
	goto I
bh:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if b7&8 != 0 {
		goto bt
	}
	if aw < 1 {
		goto c
	}
	x = w
bu:
	ax = c + x
	gt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gt != l4 {
		goto bv
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if b8 == l {
		o = x
		goto i
	}
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a7
	er = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	gu = Fn1850(m, b+320, b+304)
	a = m.M
	if gu != 0 {
		o = x
		goto i
	}
bv:
	b9 = x + 20
	if b9 < b4 {
		x = b9
		goto bu
	}
	goto c
bt:
	if b7&32 == 0 {
		goto bw
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	ca = b + 944
	gv = 0
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	hF = *(*float64)(unsafe.Add(a, uint32(b+368)))
	R = cb + base.I32_trunc_sat_f64_u(hF)
	gw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ay = cb + gw
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+19)))
	S = az & 31
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	cd = int32(1) << (uint(az) % 32)
	if cd < 16 {
		T = gv
		goto K
	}
	if 15 < uint32(S) {
		goto bx
	}
	E = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
by:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto L
	}
	T = base.I32_trunc_sat_f64_s(E)
K:
	aA = int32(int64(ay) + int64(int32(20)<<(uint(az)%32)))
	if T == 0 {
		goto bz
	}
	base.MemoryFill(m, aA, int32(0), T)
bz:
	if cc < 1 {
		goto bA
	}
	U = 0
bB:
	gy = *(*int32)(unsafe.Add(a, uint32(ay+U*20)))
	ce = gy
bC:
	y = ce & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if cd < 32769 {
		goto bD
	}
	cf = 2
	cg = aA + int32(uint32(y)>>(uint(cf)%32))*20 + y<<(uint(cf)%32)&12
	gz = *(*int32)(unsafe.Add(a, uint32(cg)))
	if gz != 0 {
		goto M
	}
	ch = U + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	aB = ch
bE:
	if aB != cc {
		U = aB
		goto bB
	}
bA:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(ca))) = a8
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = a8
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	gC = gB & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(gC)
bw:
	ck = c + w
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+19)))
	cl = int32(int64(ck) + int64(int32(20)<<(uint(aC)%32)))
	cm = l4
bF:
	z = cm & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aC)%32) < 32769 {
		goto bG
	}
	cn = 2
	gD = *(*int32)(unsafe.Add(a, uint32(cl+int32(uint32(z)>>(uint(cn)%32))*20+z<<(uint(cn)%32)&12)))
	aD = gD
bH:
	if aD == 0 {
		goto c
	}
	aE = w + -20 + aD*20
	aF = c + aE
	gF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gF != l4 {
		goto bI
	}
	co = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if co == l {
		o = aE
		goto i
	}
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(co)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a9
	ev = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	gG = Fn1850(m, b+352, b+336)
	a = m.M
	if gG != 0 {
		o = aE
		goto i
	}
bI:
	cm = z + 1
	goto bF
L:
	gx = Fn1747(m, E)
	a = m.M
	T = gx
	goto K
bx:
	E = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto by
bJ:
	cj = U + 1
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(cj)
	aB = cj
	goto bE
M:
	ce = y + 1
	goto bC
bD:
	ci = aA + y>>3*20 + y<<1&14
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if gA == 0 {
		goto bJ
	}
	goto M
bG:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cl+z>>3*20+z<<1&14))))
	aD = gE
	goto bH
bq:
	if P == 1 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, _consts[15]))
	cs = P * 24
	ct = cr + cs
	cu = c + ct
	W = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+6)))
	if 11 < uint32(W) {
		goto bK
	}
	if W == 0 {
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	aH = 0
	aI = c + gN + 8
bL:
	gO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gO == l4 {
		goto bM
	}
	cv = aH + 1
	if W != cv {
		aH = cv
		aI = aI + 12
		goto bL
	}
	goto c
N:
	gQ = *(*int32)(unsafe.Add(a, uint32(c+cx+cs)+8))
	cy = c + gQ + X*12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == l {
		aL = X
		goto l
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(cy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(cz)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	ex = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ey
	gR = Fn1850(m, b+400, b+384)
	a = m.M
	if gR == 0 {
		goto c
	}
	aL = X
	goto l
bM:
	X = aH + 1
	cx = cr
	goto N
bK:
	cw = Fn942(m, ct, W, l4)
	a = m.M
	if cw == 0 {
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, _consts[15]))
	X = cw
	cx = gP
	goto N
bm:
	cA = -2147483648
	goto bn
bo:
	cB = 0
	goto bp
F:
	hG = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cD = c + base.I32_trunc_sat_f64_u(hG)
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(cD)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eE
	gV = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(gV)
	goto G
bk:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eD
	Fn797(m, b+944, b+224)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if gU == 7 {
		goto F
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bc
	goto G
H:
	db = *(*float64)(unsafe.Add(a, uint32(b)+880))
	cF = base.I32_trunc_sat_f64_u(db)
	if cF == av {
		goto g
	}
	cG = 0
	if base.B2i32(ae == 7)&base.B2i32(cF == cG) == cG {
		a6 = ae
		aQ = db
		goto bf
	}
	goto g
bl:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	Fn797(m, b+944, b+144)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ad
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eS
	if ad == 0 {
		goto g
	}
	ae = ad
	goto H
aE:
	if cK&8 != 0 {
		C = A
		goto t
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	goto b
aA:
	cI = c + gY + aK*24 + 8
	goto aB
aC:
	cJ = 12
	goto aD
aF:
	cM = A<<3 + A&-8 + 8
	goto aG
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(cN)
	bd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	eX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e1
	Fn1159(m, b+944, b+592, b+576, b+560)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto b
aw:
	if cR&8 != 0 {
		goto g
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fi
	goto b
as:
	cP = c + g4 + aM*24 + 8
	goto at
au:
	cQ = 12
	goto av
ax:
	cT = B<<3 + B&-8 + 8
	goto ay
az:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(cU)
	be = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	fa = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fe
	Fn1159(m, b+944, b+288, b+272, b+256)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
	goto b
v:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	hg = Fn502(m, b+80, b+64, l4, 14)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	C = hg
	goto t
u:
	hL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hL))+4)))
	aa = base.F64_convert_i32_u(hf & 1)
	goto k
aq:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fp
	Fn797(m, b+928, b+96)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if he != 7 {
		goto v
	}
	goto u
ar:
	if base.B2i32(bg == 0) != 0 {
		aa = base.F64_convert_i32_u(int32(1))
		goto k
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	aN = b + 112
	af = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if af != 1 {
		goto bN
	}
	de = *(*float64)(unsafe.Add(a, uint32(aN)))
	df = float64(0)
	Z = base.F64_gt(de, df) | base.F64_lt(de, df)
m:
	aa = base.F64_convert_i32_u(base.B2i32(Z == 0))
	goto k
bN:
	aR = *(*float64)(unsafe.Add(a, uint32(aN)))
	if af&-129 == 67 {
		ha = 0
		hb = *(*int32)(unsafe.Add(a, _consts[1]))
		hc = *(*int32)(unsafe.Add(a, uint32(hb+base.I32_trunc_sat_f64_u(aR))))
		Z = base.B2i32(hc != ha)
		goto m
	}
	if af == 4 {
		Z = base.F64_ne(aR, float64(0))
		goto m
	}
	Z = base.B2i32(base.I32_trunc_sat_f64_u(aR) != 0)
	goto m
ak:
	cZ = c + cX
	c0 = C << 3
	*(*float64)(unsafe.Add(a, uint32(cZ+c0+C&-8+8))) = dg
	*(*uint8)(unsafe.Add(a, uint32(cZ+C+c0&-64))) = uint8(ag)
	goto al
O:
	hx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hx+int32(uint32(g)>>4)))) = uint8(ho)
	goto f
ap:
	if g&8191 != 0 {
		goto f
	}
	goto O
ao:
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = hs + aO*12
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	if ht&8 == hr {
		c6 = aO
		goto bO
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	c6 = hu
bO:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	hw = base.I32_rem_u_s(g-c6<<13, hv)
	if hw == 0 {
		goto O
	}
	goto f
	goto f
}
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, cM, a1, cN, cO, cP, cQ, cR, a2, cS, cT, a3, cU, a4, cV, cW int64
	var cX, cY, cZ, c0, c1, a5, c2, c3, a6, R, c4, c5, c6, a7, S, c7 int64
	var c8, c9, da, db, dc, a8, dd, de, df, dg, dh, di, dj, t, a9, dk int64
	var dl, dm, ba, bb, dn, do, dp, dq, dr, ds, dt, bc, du, dv, bd, dw int64
	var dx, be, T, dy, dz, dA, bf, U, dB, dC, dD, dE, bg, bh, u, bi int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var as, dV, dW, dX, dY, dZ, d0, d1, d2, bj, d3, d4, bk, d5, bl, bm int64
	var V, d6, d7, bn, bo, W, d8, d9, ea, eb, bp, X, ec, ed, ee, bq int64
	var Y, ef, eg, eh, br, bs, ei, ej, ek, el, em, en, eo, ep, bt, Z int64
	var eq, er, es, bu, aa, et, eu, ev, bv, bw, ew, ex int64
	var ey, b, v, h, ab, bx, ez, ac, ad, by, bz, G, at, bA, bB, au int32
	var bC, bD, bE, H, bF, e, bG, eA, ae, af, I, bH, bI, J, av, bJ int32
	var bK, aw, bL, bM, bN, j, ag, bO, d, eB, eC, ah, c, eD, eE, eF int32
	var eG, eH, bP, eI, bQ, f, eJ, eK, eL, eM, bR, eN, bS, bT, K, ai int32
	var bU, eO, aj, ak, L, bV, bW, N, ax, bX, bY, ay, bZ, b0, b1, az int32
	var b2, b3, aA, b4, eP, eQ, O, aB, b5, P, eR, eS, eT, eU, b6, eV int32
	var b7, b8, aC, al, aD, aE, b9, am, an, eW, eX, eY, ca, eZ, cb, aF int32
	var g, e0, e1, e2, e3, cc, e4, e5, e6, e7, cd, aG, e8, e9, ce, cf int32
	var A, o, cg, aH, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, ch int32
	var i, ci, fl, fm, aI, fn, fo, aJ, aK, fp, fq int32
	var cj, ao, B, k, fr, ap, C, l, fs, D, ck, aL, w, p, cl, cm float64
	var aM, cn, co, aN, aO, cp, q, cq, cr, aP, cs, ct, aQ, aR, ft, x float64
	var fu, aq, E, n, F, cu, cv, cw, r, cx, cy, aS, cz, cA, aT, aU float64
	var fv, y, aV, fw, cB, aW, s, cC, aX, cD, cE, aY, aZ, fx, cF, cG float64
	var Q, cH, fy, ar, a0, cI, cJ, cK, cL float64
	_, _, _, _, _, _ = eB, eC, eD, eJ, eR, e0
	z = 0
	ey = m.G0
	b = ey - 1152
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = h + base.I32_trunc_sat_f64_u(cj)
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bx != -1 {
		H = bx
		goto o
	}
	ao = float64(0)
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h+(ez-ac)+-4)))
	if ad < 0 {
		k = ao
		goto d
	}
	if 83 <= v {
		goto ag
	}
	G = 1
j:
	at = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if -1 < at {
		goto ah
	}
	if ad < ac {
		k = ao
		goto d
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ad-ac), base.F64_convert_i32_u(G)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto p
	}
	au = base.I32_trunc_sat_f64_s(B)
ai:
	if au < 0 {
		k = ao
		goto d
	}
	bC = au
aj:
	k = base.F64_convert_i32_u(bC)
d:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	H = base.I32_trunc_sat_f64_s(k)
o:
	fr = *(*float64)(unsafe.Add(a, uint32(l6)))
	bF = base.I32_trunc_sat_f64_u(fr)
	e = h + bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if bG != -1 {
		j = bG
		goto r
	}
	ap = float64(0)
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h+(eA-ae)+-4)))
	if af < 0 {
		l = ap
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 83 <= I {
		goto ak
	}
	J = 1
k:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < av {
		goto al
	}
	if af < ae {
		l = ap
		goto e
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(af-ae), base.F64_convert_i32_u(J)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(C)
am:
	if aw < 0 {
		l = ap
		goto e
	}
	bL = aw
an:
	l = base.F64_convert_i32_u(bL)
e:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_s(l)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	if j < 1 {
		goto ao
	}
	fs = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = h + base.I32_trunc_sat_f64_u(fs)
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	D = base.F64_convert_i32_u(bF)
	ck = base.F64_convert_i32_s(H)
	aL = base.F64_convert_i32_s(l3)
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d = base.I32_wrap_i64(cM)
	eB = base.B2i32(d != 195)
	eC = base.B2i32(d != 67)
	w = cj
	ah = 0
ap:
	c = ah
aq:
	eD = base.B2i32(c < 0)
	if c < 0 {
		goto u
	}
	if d != 195 {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if eE <= c {
		goto v
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+c)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(eF)
ar:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a2
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	a3 = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	bQ = Fn1863(m, b+896, b+880)
	a = m.M
	if bQ != 2 {
		goto as
	}
	i = c + 1
b:
	if i < j {
		c = i
		goto aq
	}
	aK = ah
at:
	if aK != 0 {
		goto au
	}
ao:
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
av:
	m.G0 = b + 1152
	return
ag:
	if !(85 <= uint32(v)) {
		G = 2
		goto j
	}
	if !(87 <= uint32(v)) {
		G = 4
		goto j
	}
	if v == 90 {
		goto aw
	}
	by = 8
ax:
	if v == 89 {
		goto ay
	}
	bz = by
az:
	G = bz
	goto j
aw:
	by = 4
	goto ax
ay:
	bz = 2
	goto az
p:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aA
	}
	bA = 2147483647
aB:
	if base.F64_ne(B, B) != 0 {
		goto aC
	}
	bB = bA
aD:
	au = bB
	goto ai
ah:
	if at*G+ac <= ad {
		bC = at
		goto aj
	}
	k = ao
	goto d
aA:
	bA = -2147483648
	goto aB
aC:
	bB = 0
	goto aD
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aE
	}
	bD = 2147483647
aF:
	if base.F64_ne(k, k) != 0 {
		goto aG
	}
	bE = bD
aH:
	H = bE
	goto o
aE:
	bD = -2147483648
	goto aF
aG:
	bE = 0
	goto aH
ak:
	if !(85 <= uint32(I)) {
		J = 2
		goto k
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto k
	}
	if I == 90 {
		goto aI
	}
	bH = 8
aJ:
	if I == 89 {
		goto aK
	}
	bI = bH
aL:
	J = bI
	goto k
aI:
	bH = 4
	goto aJ
aK:
	bI = 2
	goto aL
s:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aM
	}
	bJ = 2147483647
aN:
	if base.F64_ne(C, C) != 0 {
		goto aO
	}
	bK = bJ
aP:
	aw = bK
	goto am
al:
	if av*J+ae <= af {
		bL = av
		goto an
	}
	l = ap
	goto e
aM:
	bJ = -2147483648
	goto aN
aO:
	bK = 0
	goto aP
t:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aQ
	}
	bM = 2147483647
aR:
	if base.F64_ne(l, l) != 0 {
		goto aS
	}
	bN = bM
aT:
	j = bN
	goto r
aQ:
	bM = -2147483648
	goto aR
aS:
	bN = 0
	goto aT
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cK = base.F64_convert_i32_s(j)
	cL = base.F64_convert_i32_s(aK)
	if d != 195 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	er = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = es
	Fn1001(m, b+992, b+64, b+48, b+32)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ex
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn739(m, l0, b+16, b)
	a = m.M
	goto av
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cI = base.F64_convert_i32_s(c)
	cJ = base.F64_convert_i32_s(ah)
	if d != 195 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	Fn1001(m, b+992, b+224, b+208, b+192)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
aW:
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bs
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	Fn739(m, b+1056, b+176, b+160)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	Fn739(m, b+1088, b+144, b+128)
	a = m.M
	aJ = aI + c
	if aJ < j {
		w = a0
		ah = aJ
		goto ap
	}
	aK = aJ
	goto at
f:
	a0 = ar
	aI = 2
	goto l
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(w))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	if v != 195 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	Fn1001(m, b+992, b+688, b+672, b+656)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aZ:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eb
	ar = w
	goto f
x:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d5
	if base.I32_wrap_i64(bk) != 0 {
		goto y
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(fy) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
y:
	if b9 != 0 {
		goto a0
	}
	ci = 2
a1:
	a0 = w
	aI = ci
	goto l
g:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d4
	goto x
m:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bj
	goto g
c:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if base.I32_wrap_i64(as) != 0 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(cH) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 0
a2:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d2
	ch = g - c + 1
	if ch != 0 {
		a0 = w
		aI = ch
		goto l
	}
	i = f
	goto b
A:
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	Fn584(m, b+1136, b+448, b+432)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
a3:
	Fn1758(m, 42, 32080)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn1758(m, 42, 32080)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn1758(m, 42, 32080)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cR
	goto ar
v:
	p = base.F64_convert_i32_s(c)
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = base.F64_convert_i32_s(eH)
	if c < 0 {
		goto C
	}
	if base.F64_lt(p, cl) == 0 {
		goto C
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		aN = p
		goto D
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bP = 0
		goto a6
	}
	cm = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cm)), p)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto a7
	}
	cn = aM
a8:
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
a6:
	aN = base.F64_convert_i32_s(bP)
D:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aN, D)))+4)))
	aO = base.F64_convert_i32_u(eI)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aO
	goto B
u:
	if d == 195 {
		goto v
	}
	if d != 67 {
		goto a5
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(c)
	cN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	Fn577(m, b+1056, b+928, b+912)
	a = m.M
	eG = m.ExcPending
	if eG == 0 {
		goto B
	}
a:
	return
C:
	co = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		aO = co
		goto E
	}
	if base.F64_ge(p, cl) != 0 {
		aO = co
		goto E
	}
	aN = p
	goto D
a7:
	cn = base.F64_add(aM, cm)
	goto a8
as:
	f = c + 1
	if bQ == 0 {
		i = f
		goto b
	}
	if j <= f {
		i = f
		goto b
	}
	eJ = base.B2i32(c < -1)
	if c < -1 {
		goto F
	}
	if d != 195 {
		goto F
	}
	cU = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if cU <= base.I64_extend_i32_u(f) {
		goto G
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cp = base.F64_convert_i32_u(eK)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cp
	x = cp
a9:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto H
	}
	K = base.I32_trunc_sat_f64_s(x)
ba:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	switch K + -36 {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	default:
	}
	if K == 96 {
		goto aX
	}
bc:
	O = K + -48
	if 9 < uint32(O) {
		goto bf
	}
	aB = 2
	b5 = 1
	P = c + aB
	if P < j {
		goto bg
	}
	al = O
	aD = b5
	aE = aB
I:
	b9 = aD | base.B2i32(al <= bO)
	if b9 != 0 {
		goto bh
	}
	am = O
bi:
	if am == 0 {
		i = f
		goto b
	}
	if bO < am {
		i = f
		goto b
	}
	an = am + -1
	aV = base.F64_convert_i32_u(an)
	if base.F64_ne(aV, aV) != 0 {
		goto bj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(eW) <= uint32(an) {
		goto m
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(eX) <= uint32(an) {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	t = *(*int64)(unsafe.Add(a, uint32(h+eY+an<<3)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	goto g
J:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c1
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	x = ft
	goto a9
G:
	q = base.F64_convert_i32_s(f)
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = base.F64_convert_i32_s(eM)
	if c < -1 {
		goto K
	}
	if base.F64_lt(q, cq) == 0 {
		goto K
	}
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) != 0 {
		aQ = q
		goto L
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bR = 0
		goto bl
	}
	cr = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cr)), q)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto bm
	}
	cs = aP
bn:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
bl:
	aQ = base.F64_convert_i32_s(bR)
L:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aQ, D)))+4)))
	aR = base.F64_convert_i32_u(eN)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aR
	goto J
F:
	if d == 195 {
		goto G
	}
	if d != 67 {
		goto a4
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(f)
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	Fn577(m, b+1136, b+864, b+848)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cZ
	goto J
K:
	ct = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -1 {
		aR = ct
		goto M
	}
	if base.F64_ge(q, cq) != 0 {
		aR = ct
		goto M
	}
	aQ = q
	goto L
bm:
	cs = base.F64_add(aP, cr)
	goto bn
H:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bo
	}
	bS = 2147483647
bp:
	if base.F64_ne(x, x) != 0 {
		goto bq
	}
	bT = bS
br:
	K = bT
	goto ba
bo:
	bS = -2147483648
	goto bp
bq:
	bT = 0
	goto br
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4674567088419897344
	ar = w
	goto f
be:
	fu = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = h + base.I32_trunc_sat_f64_u(fu)
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bU != -1 {
		az = bU
		goto N
	}
	aq = float64(0)
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h+(eO-aj)+-4)))
	if ak < 0 {
		n = aq
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= L {
		goto bs
	}
	N = 1
n:
	ax = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < ax {
		goto bt
	}
	if ak < aj {
		n = aq
		goto h
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(N)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ay = base.I32_trunc_sat_f64_s(E)
bu:
	if ay < 0 {
		n = aq
		goto h
	}
	bZ = ay
bv:
	n = base.F64_convert_i32_u(bZ)
h:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto P
	}
	az = base.I32_trunc_sat_f64_s(n)
N:
	F = base.F64_add(aL, base.F64_convert_i32_s(az))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aA = base.I32_trunc_sat_f64_s(F)
bw:
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cu))
	if aA < H {
		goto bx
	}
	b4 = H
by:
	cv = base.F64_convert_i32_s(b4)
	if v != 195 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	Fn1001(m, b+992, b+784, b+768, b+752)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
bA:
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	ar = cu
	goto f
bd:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	ar = w
	goto f
bs:
	if !(85 <= uint32(L)) {
		N = 2
		goto n
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto n
	}
	if L == 90 {
		goto bB
	}
	bV = 8
bC:
	if L == 89 {
		goto bD
	}
	bW = bV
bE:
	N = bW
	goto n
bB:
	bV = 4
	goto bC
bD:
	bW = 2
	goto bE
O:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bF
	}
	bX = 2147483647
bG:
	if base.F64_ne(E, E) != 0 {
		goto bH
	}
	bY = bX
bI:
	ay = bY
	goto bu
bt:
	if ax*N+aj <= ak {
		bZ = ax
		goto bv
	}
	n = aq
	goto h
bF:
	bX = -2147483648
	goto bG
bH:
	bY = 0
	goto bI
P:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bJ
	}
	b0 = 2147483647
bK:
	if base.F64_ne(n, n) != 0 {
		goto bL
	}
	b1 = b0
bM:
	az = b1
	goto N
bJ:
	b0 = -2147483648
	goto bK
bL:
	b1 = 0
	goto bM
Q:
	if base.F64_lt(F, float64(0)) != 0 {
		goto bN
	}
	b2 = 2147483647
bO:
	if base.F64_ne(F, F) != 0 {
		goto bP
	}
	b3 = b2
bQ:
	aA = b3
	goto bw
bN:
	b2 = -2147483648
	goto bO
bP:
	b3 = 0
	goto bQ
bx:
	b4 = aA
	goto by
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a7 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	Fn634(m, b+992, b+832, b+816, b+800)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bA
bf:
	if K != 60 {
		i = f
		goto b
	}
	fw = *(*float64)(unsafe.Add(a, uint32(l5)))
	cb = base.I32_trunc_sat_f64_u(fw)
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ba != 0 {
		goto bR
	}
	if cb == 0 {
		i = f
		goto b
	}
bR:
	aF = c + 2
	if j <= aF {
		i = f
		goto b
	}
	g = aF
bS:
	e0 = base.B2i32(g < 0)
	if g < 0 {
		goto R
	}
	if d != 195 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = base.F64_convert_i32_s(e1)
	if base.F64_lt(base.F64_convert_i32_u(g), cB) == 0 {
		aW = cB
		goto S
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+g)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(e2)
bT:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	du = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dv
	bd = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	e7 = Fn1863(m, b+608, b+592)
	a = m.M
	switch e7 {
	case 0, 2:
		goto bU
	default:
	}
	if g == -1 {
		i = f
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dx
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fx))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cF = base.F64_convert_i32_s(g)
	cG = base.F64_convert_i32_s(aF)
	if d != 195 {
		goto bV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = be
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	Fn1001(m, b+992, b+528, b+512, b+496)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
bW:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dE
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bg
	if base.I32_wrap_i64(bg) != 1 {
		goto bX
	}
	ce = base.I32_wrap_i64(ba)
	switch ce + -67 {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto bY
	case 5:
		goto bZ
	default:
	}
	if ce == 195 {
		goto A
	}
bY:
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn789(m, b+1136, b+384, b+368)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto c
bg:
	eR = base.B2i32(c < -2)
	if c < -2 {
		goto T
	}
	if d != 195 {
		goto T
	}
	dc = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if dc <= base.I64_extend_i32_u(P) {
		goto U
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e+P)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cw = base.F64_convert_i32_u(eS)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cw
	y = cw
b0:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto V
	}
	aC = base.I32_trunc_sat_f64_s(y)
b1:
	if 9 < uint32(aC+-48) {
		al = O
		aD = b5
		aE = aB
		goto I
	}
	al = O*10 + aC + -48
	aD = 0
	aE = 3
	goto I
W:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	y = fv
	goto b0
U:
	r = base.F64_convert_i32_s(P)
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = base.F64_convert_i32_s(eU)
	if c < -2 {
		goto X
	}
	if base.F64_lt(r, cx) == 0 {
		goto X
	}
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) != 0 {
		aT = r
		goto Y
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b6 = 0
		goto b2
	}
	cy = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cy)), r)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto b3
	}
	cz = aS
b4:
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
b2:
	aT = base.F64_convert_i32_s(b6)
Y:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aT, D)))+4)))
	aU = base.F64_convert_i32_u(eV)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aU
	goto W
T:
	if d == 195 {
		goto U
	}
	if d != 67 {
		goto a3
	}
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_s(P)
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l6)))
	df = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	Fn577(m, b+1136, b+336, b+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	goto W
X:
	cA = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -2 {
		aU = cA
		goto Z
	}
	if base.F64_ge(r, cx) != 0 {
		aU = cA
		goto Z
	}
	aT = r
	goto Y
b3:
	cz = base.F64_add(aS, cy)
	goto b4
V:
	if base.F64_lt(y, float64(0)) != 0 {
		goto b5
	}
	b7 = 2147483647
b6:
	if base.F64_ne(y, y) != 0 {
		goto b7
	}
	b8 = b7
b8:
	aC = b8
	goto b1
b5:
	b7 = -2147483648
	goto b6
b7:
	b8 = 0
	goto b8
bh:
	am = al
	goto bi
bj:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aV
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn789(m, b+1072, b+304, b+288)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto x
bk:
	if t&4398046511104 != 0 {
		ca = b + 1136
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
aa:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dt
	goto bT
b9:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(g)
	dn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dn
	Fn577(m, b+1136, b+640, b+624)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dr
	goto aa
ca:
	Fn1758(m, 42, 32080)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	s = base.F64_convert_i32_s(g)
	if g < 0 {
		goto ab
	}
	if base.F64_gt(aW, s) == 0 {
		goto ab
	}
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) != 0 {
		aY = s
		goto ac
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cc = 0
		goto cb
	}
	cC = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cC)), s)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto cc
	}
	cD = aX
cd:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
cb:
	aY = base.F64_convert_i32_s(cc)
ac:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aY, D)))+4)))
	aZ = base.F64_convert_i32_u(e4)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	goto aa
R:
	if d == 67 {
		goto b9
	}
	if d != 195 {
		goto ca
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.F64_convert_i32_s(e3)
	goto S
ab:
	cE = math.Float64frombits(uint64(0x7ff8000000000000))
	if g < 0 {
		aZ = cE
		goto ad
	}
	if base.F64_le(aW, s) != 0 {
		aZ = cE
		goto ad
	}
	aY = s
	goto ac
cc:
	cD = base.F64_add(aX, cC)
	goto cd
bU:
	cd = g + 1
	if cd < g {
		goto ce
	}
	aG = cd
cf:
	if aG < j {
		g = aG
		goto bS
	}
	i = f
	goto b
ce:
	aG = 2147483647
	goto cf
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	Fn634(m, b+992, b+576, b+560, b+544)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto bW
bX:
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	Fn789(m, b+1136, b+480, b+464)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
bZ:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	A = base.I32_trunc_sat_f64_u(Q)
cg:
	if 2147483646 < uint32(A) {
		goto af
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(A)) != 0 {
		goto af
	}
	o = b + 1136
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = cg + cb
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(fa) <= uint32(A) {
		goto ch
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(A) < uint32(fb) {
		goto ci
	}
ch:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(o))) = bh
i:
	goto c
ae:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto cj
	}
	cf = 0
ck:
	A = cf
	goto cg
cj:
	cf = -1
	goto ck
af:
	dF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	Fn789(m, b+1136, b+416, b+400)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto c
ci:
	fc = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	u = *(*int64)(unsafe.Add(a, uint32(cg+fc+A<<3)))
	if u == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bi
		*(*int64)(unsafe.Add(a, uint32(o))) = bi
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = u
		goto i
	}
	if u&4398046511104 != 0 {
		Fn1739(m, o, u)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	if as&4294967167 != 67 {
		goto cl
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dW
cm:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d0
	goto a2
cl:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dY
	Fn694(m, b+1120, b+352)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto cm
a0:
	ci = aE
	goto a1
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bn
	bo = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d9
	Fn634(m, b+992, b+736, b+720, b+704)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto aZ
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bq = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	Fn634(m, b+992, b+272, b+256, b+240)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aW
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bu
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	et = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	Fn634(m, b+992, b+112, b+96, b+80)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn777(m *base.Module) int32 {
	a := m.M
	var bI, bJ, b, f, Q, bK, ai, bL, bM, aj, bN, c, ak, bO, bP, R int32
	var bQ, al, bR, bS, am, S, bT, an, g, bU, ao, x, T, j, bV, bW int32
	var bX, bY, bZ, b0, b1, r, ap, U, b2, b3, aq, ar, b4, b5, b6, as int32
	var at, au, b7, b8, b9, av, V, ca, cb, aw, W, cc, ax, h, cd, ay int32
	var y, X, k, ce, cf, cg, ch, ci, cj, ck, s, az, Y, cl, cm, aA int32
	var aB, cn, aC, co, aD, cp, aE, cq, cr, z, A, cs, ct, Z, B, cu int32
	var cv, aF, cw, aG, aH, aa, C, cx, cy, cz, cA, D, cB, aI, E, aJ int32
	var cC, aK, cD, aL, F, G, cE, aM, cF, cG, ab, aN, l, cH, cI, cJ int32
	var aO, cK, cL, cM, aP, aQ, aR, aS, aT, aU, aV, aW, cN, cO, aX, ac int32
	var cP, aY, i, cQ, aZ, H, ad, n, cR, cS, cT, cU, cV, cW, cX, t int32
	var a0, ae, cY, cZ, a1, a2, c0, c1, c2, a3, a4, a5, a6, c3, c4, c5 int32
	var c6, a7, a8, c7, a9, c8, ba, bb, af, I, c9, da, db, dc, J, dd int32
	var bc, K, bd, be, bf, ag, L, de, df, dg, dh, N, di, bg, O, bh int32
	var dj, bi, dk, dl, dm, dn, bj, do, dp, bk, dq, dr, ds, dt, du, dv int32
	var dw, dx, o, dy int32
	var ah, bl, bm, bn, dz, u, bo, dA, v, bp, dB, bq, dC, dD, P, dE float64
	var e, dF, d, w, br, dG, dH, dI, bs, bt, bu float64
	var bv, bw, p, q, bx, by, bz, bA, bB, bC, dJ, dK, dL, dM, dN, dO int64
	var bD, dP, bE, bF, bG, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bK, bM, bR, b4, b5, b7, ca, cn, co, cq, cC, cE, cN, c0, c1
	_, _, _, _, _, _ = c3, c5, c6, dj, dn, ds
	bI = 0
	bJ = m.G0
	b = bJ - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[24])) = 1
	*(*int64)(unsafe.Add(a, _consts[25])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if Q <= f {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto w
	}
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, _consts[29]))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bl)+f<<1)+4)))
	c = ai
	bn = bl
	ak = bL
x:
	switch ak&65535 + -91 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
v:
	dw = Fn776(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	o = dw
b:
	m.G0 = b + 224
	return o
i:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = 4677926096442753024
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn749(m, b, b+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bM = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = *(*float64)(unsafe.Add(a, _consts[29]))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(bm)+f)+4)))
	c = aj
	bn = bm
	ak = bN
	goto x
z:
	z = f + 1
	if Q <= z {
		bk = -1
		goto j
	}
	A = c + base.I32_trunc_sat_f64_u(bn)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto A
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(A+z<<1)+4)))
	Z = cs
B:
	if Z != 113 {
		bk = Z
		goto j
	}
	B = f + 2
	*(*int32)(unsafe.Add(a, _consts[26])) = B
	if Q <= B {
		goto i
	}
	if base.F64_eq(ah, float64(0)) != 0 {
		goto C
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(A+B<<1)+4)))
	aF = cu
D:
	if aF != 123 {
		goto i
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = f + 3
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[3]))))
	aa = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if uint32(cx) <= uint32(C) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = C + aH
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	cz = 72
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(C)>>4)))) = uint8(cz)
	D = C
F:
	cB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aI + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aJ = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	base.MemoryFill(m, aI+aJ, int32(0), int32(32))
	cC = 0
	aK = *(*int32)(unsafe.Add(a, _consts[26]))
	cD = *(*int32)(unsafe.Add(a, _consts[27]))
	if cD <= aK {
		goto e
	}
	aL = aK
	F = D
G:
	bq = base.F64_convert_i32_u(F)
	G = aL
H:
	cE = 0
	dC = *(*float64)(unsafe.Add(a, _consts[29]))
	aM = c + base.I32_trunc_sat_f64_u(dC)
	dD = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(dD, float64(0)) != 0 {
		goto I
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1)+4)))
	ab = cF
J:
	if ab&65534 != 124 {
		goto K
	}
	aN = 1
	*(*int32)(unsafe.Add(a, _consts[26])) = G + aN
	l = c + F
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if cH != aN {
		goto L
	}
	P = float64(0)
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cI == 0 {
		e = P
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+cJ)))
	if p == 0 {
		e = float64(0)
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto M
	}
	e = base.F64_reinterpret_i64(p)
d:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if cK == 0 {
		d = P
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cL == 0 {
		d = P
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+cM)))
	if q == 0 {
		d = P
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto N
	}
	d = base.F64_reinterpret_i64(q)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aS = base.I32_trunc_sat_f64_s(e)
O:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aV = base.I32_trunc_sat_f64_s(d)
P:
	aW = b + 208
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[31]))
	aX = (cO + 1) << 3
	ac = *(*int32)(unsafe.Add(a, _consts[32]))
	if aX <= ac {
		goto Q
	}
	if ac != 0 {
		goto R
	}
	w = float64(4096)
S:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aY = base.I32_trunc_sat_f64_s(w)
T:
	i = aY
U:
	if i < aX {
		i = i << 1
		goto U
	}
	if uint32(i) < 8193 {
		goto V
	}
	cQ = Fn1760(m, i, 0)
	a = m.M
	t = cQ
f:
	a0 = 2147483647
	if uint32(t) < uint32(a0) {
		goto W
	}
	ae = a0
X:
	br = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(br, float64(0)) != 0 {
		goto n
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[31]))
	a1 = cZ << 3
	if a1 == cY {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, a2+ae, a2+base.I32_trunc_sat_f64_u(br), a1)
n:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	c0 = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(ae)
	*(*int32)(unsafe.Add(a, _consts[32])) = i
Q:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(aW))) = bx
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[31]))
	dG = *(*float64)(unsafe.Add(a, _consts[33]))
	a3 = c2<<3 + base.I32_trunc_sat_f64_u(dG)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto Y
	}
	a5 = a4
Z:
	a6 = c + a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(a6))) = aS
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = c4 + 1
o:
	if ab != 125 {
		goto aa
	}
	o = -2
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[26])) = f + 1
	bO = Fn778(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, _consts[35]))
	R = c + bO*24 + base.I32_trunc_sat_f64_u(dz)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bQ != 3 {
		goto ab
	}
	al = b + 208
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[31]))
	am = (bS + 1) << 3
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	if am <= S {
		goto ac
	}
	if S != 0 {
		goto ad
	}
	u = float64(4096)
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	an = base.I32_trunc_sat_f64_s(u)
af:
	g = an
ag:
	if g < am {
		g = g << 1
		goto ag
	}
	if uint32(g) < 8193 {
		goto ah
	}
	bU = Fn1760(m, g, 0)
	a = m.M
	r = bU
g:
	ap = 2147483647
	if uint32(r) < uint32(ap) {
		goto ai
	}
	U = ap
aj:
	bo = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = b3 << 3
	if aq == b2 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ar+U, ar+base.I32_trunc_sat_f64_u(bo), aq)
q:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	b4 = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[32])) = g
ac:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(al))) = bv
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[31]))
	dA = *(*float64)(unsafe.Add(a, _consts[33]))
	as = b6<<3 + base.I32_trunc_sat_f64_u(dA)
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto ak
	}
	au = at
al:
	*(*int64)(unsafe.Add(a, uint32(c+au))) = 4785070309113856
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = b8 + 1
	o = -2
	goto b
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = b + 208
	V = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[31]))
	aw = (cb + V) << 3
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	if aw <= W {
		goto am
	}
	if W != 0 {
		goto an
	}
	v = float64(4096)
ao:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ax = base.I32_trunc_sat_f64_s(v)
ap:
	h = ax
aq:
	if h < aw {
		h = h << 1
		goto aq
	}
	if uint32(h) < 8193 {
		goto ar
	}
	cd = Fn1760(m, h, 0)
	a = m.M
	s = cd
h:
	az = 2147483647
	if uint32(s) < uint32(az) {
		goto as
	}
	Y = az
at:
	bp = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto s
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[31]))
	aA = cm << 3
	if aA == cl {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aB+Y, aB+base.I32_trunc_sat_f64_u(bp), aA)
s:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	cn = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, _consts[32])) = h
am:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(av))) = bw
	aC = V << 3
	if aC == 0 {
		goto au
	}
	co = 0
	dB = *(*float64)(unsafe.Add(a, _consts[33]))
	aD = c + base.I32_trunc_sat_f64_u(dB)
	cp = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = 3
	base.MemoryCopy(m, aD+cp<<(uint(aE)%32), aD+b9<<(uint(aE)%32), aC)
au:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = cr + V
	o = -2
	goto b
a:
	return 0
p:
	bT = Fn1747(m, u)
	a = m.M
	an = bT
	goto af
ad:
	u = base.F64_convert_i32_s(S)
	goto ae
ah:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[36]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[3]))))
	T = ao * 12
	j = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if uint32(bV) <= uint32(j) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = j + x
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	bY = 254
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(j)>>4)))) = uint8(bY)
	if x == bW {
		r = j
		goto g
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b0+j, bZ, x)
	r = j
	goto g
av:
	b1 = Fn1760(m, x, 0)
	a = m.M
	r = b1
	goto g
ai:
	U = r
	goto aj
ak:
	au = as
	goto al
r:
	cc = Fn1747(m, v)
	a = m.M
	ax = cc
	goto ap
an:
	v = base.F64_convert_i32_s(W)
	goto ao
ar:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[36]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[3]))))
	X = ay * 12
	k = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(ce) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = k + y
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	ch = 254
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(k)>>4)))) = uint8(ch)
	if y == cf {
		s = k
		goto h
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cj+k, ci, y)
	s = k
	goto h
aw:
	ck = Fn1760(m, y, 0)
	a = m.M
	s = ck
	goto h
as:
	Y = s
	goto at
j:
	*(*int32)(unsafe.Add(a, _consts[26])) = z
	dq = Fn951(m, bk)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq <= -1 {
		goto ax
	}
	o = -2
	goto b
A:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(A+z)+4)))
	Z = ct
	goto B
C:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(A+B)+4)))
	aF = cv
	goto D
E:
	cA = Fn1760(m, aH, 72)
	a = m.M
	D = cA
	goto F
e:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = 4677931594000891904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn749(m, b, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	goto e
I:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aM+G)+4)))
	ab = cG
	goto J
K:
	dl = Fn776(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(dl)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	Fn1842(m, b+208, F, b+96)
	a = m.M
	dn = 0
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	do = *(*int32)(unsafe.Add(a, _consts[27]))
	if bj < do {
		G = bj
		goto H
	}
	goto ay
L:
	c5 = 0
	by = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	c6 = 8
	bz = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	dH = *(*float64)(unsafe.Add(a, _consts[25]))
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[24])))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	a7 = Fn1863(m, b+80, b+64)
	a = m.M
	if a7 != 2 {
		a9 = a7
		goto az
	}
	if bA == 2 {
		goto t
	}
	if bA&4294967167 != 67 {
		goto t
	}
	a8 = base.I32_trunc_sat_f64_u(dH)
	if a8 == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	a9 = base.B2i32(c7 == 0)
az:
	if a9 != 0 {
		goto u
	}
t:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	Fn1066(m, b+128, b+48, b+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(dI, float64(0)) != 0 {
		goto o
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	bs = *(*float64)(unsafe.Add(a, _consts[25]))
	if base.F64_ne(bs, float64(0)) != 0 {
		bu = bs
		goto aA
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[3]))))
	af = ba * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	if uint32(c9) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4]))) = I + bb
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(I)>>4)))) = uint8(db)
	J = I
aC:
	dd = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bc + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bd = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, bc+bd, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[24])) = 72
	bt = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[25])) = bt
	bu = bt
aA:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	Fn1842(m, b+208, base.I32_trunc_sat_f64_u(bu), b+16)
	a = m.M
	goto o
M:
	if p&4398046511104 != 0 {
		aO = b + 208
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		dE = *(*float64)(unsafe.Add(a, uint32(b)+208))
		e = dE
		goto d
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
N:
	if q&4398046511104 != 0 {
		aP = b + 208
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		dF = *(*float64)(unsafe.Add(a, uint32(b)+208))
		d = dF
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto c
k:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aD
	}
	aQ = 2147483647
aE:
	if base.F64_ne(e, e) != 0 {
		goto aF
	}
	aR = aQ
aG:
	aS = aR
	goto O
aD:
	aQ = -2147483648
	goto aE
aF:
	aR = 0
	goto aG
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aH
	}
	aT = 2147483647
aI:
	if base.F64_ne(d, d) != 0 {
		goto aJ
	}
	aU = aT
aK:
	aV = aU
	goto P
aH:
	aT = -2147483648
	goto aI
aJ:
	aU = 0
	goto aK
m:
	cP = Fn1747(m, w)
	a = m.M
	aY = cP
	goto T
R:
	w = base.F64_convert_i32_s(ac)
	goto S
V:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[36]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[3]))))
	ad = aZ * 12
	n = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	if uint32(cR) <= uint32(n) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4]))) = n + H
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	cU = 254
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(n)>>4)))) = uint8(cU)
	if H == cS {
		t = n
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cW+n, cV, H)
	t = n
	goto f
aL:
	cX = Fn1760(m, H, 0)
	a = m.M
	t = cX
	goto f
W:
	ae = t
	goto X
Y:
	a5 = a3
	goto Z
aB:
	dc = Fn1760(m, bb, 72)
	a = m.M
	J = dc
	goto aC
aa:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[3]))))
	ag = be * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	if uint32(de) <= uint32(L) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4]))) = L + bf
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	dg = 72
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(L)>>4)))) = uint8(dg)
	N = L
aN:
	di = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bg + N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	bh = N + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, bg+bh, int32(0), int32(32))
	dj = 0
	bi = *(*int32)(unsafe.Add(a, _consts[26]))
	dk = *(*int32)(unsafe.Add(a, _consts[27]))
	if bi < dk {
		aL = bi
		F = N
		goto G
	}
	goto e
aM:
	dh = Fn1760(m, bf, 72)
	a = m.M
	N = dh
	goto aN
ax:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = dt + -1
	du = Fn775(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	o = du
	goto b
}
func Fn778(m *base.Module) int32 {
	a := m.M
	var gK, gL, b, r, bZ, gM, gN, gO, gP, gQ, gR, b0, b1, b2, s, aJ int32
	var c, gS, gT, gU, gV, gW, gX, b3, b4, S, b5, gY, T, gZ, g0, b6 int32
	var b7, aK, b8, b9, ca, aL, aM, cb, g1, g2, g3, g4, g5, cc, cd, ce int32
	var F, g6, g7, f, h, g8, g9, ha, hb, hc, hd, he, U, aN, hf, hg int32
	var hh, hi, hj, hk, aO, V, k, n, t, hl, u, aP, hm, hn, cf, aQ int32
	var ho, hp, cg, W, hq, hr, ch, ci, hs, aR, aS, cj, v, aT, ck, ht int32
	var cl, G, cm, cn, co, cp, cq, cr, cs, hu, ct, cu, aU, cv, cw, cx int32
	var cy, cz, aV, hv, X, Y, cA, Z, w, cB, aW, aX, cC, cD, cE, hw int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, aa, cN, aY, cO, g, aZ, hx, cP int32
	var hy, hz, cQ, a0, hA, cR, o, hB, cS, ab, a1, x, hC, hD, hE, hF int32
	var hG, hH, hI, H, cT, a2, hJ, hK, cU, cV, hL, hM, hN, cW, cX, cY int32
	var cZ, hO, hP, c0, c1, hQ, c2, hR, hS, a3, c3, hT, a4, a5, c4, y int32
	var a6, c5, hU, c6, I, c7, c8, c9, da, db, dc, dd, hV, de, df, a7 int32
	var dg, dh, di, dj, dk, a8, hW, ac, ad, dl, ae, z, dm, a9, ba, dn int32
	var do, dp, hX, dq, dr, ds, dt, du, dv, dw, dx, af, dy, bb, dz, J int32
	var hY, bc, dA, dB, dC, bd, be, dD, dE, dF, dG, dH, dI, bf, ag, ah int32
	var hZ, bg, h0, h1, dJ, dK, dL, dM, h2, h3, dN, ai, dO, dP, aj, ak int32
	var dQ, dR, h4, bh, bi, dS, al, bj, dT, h5, dU, h6, h7, dV, h8, h9 int32
	var dW, dX, ia, dY, ib, ic, dZ, d0, id, ie, am, l, p, K, ig, an int32
	var d1, ih, ii, d2, bk, ij, ik, d3, d4, d5, il, bl, bm, d6, A, bn int32
	var d7, im, d8, L, d9, ea, eb, ec, ed, ee, ef, in, eg, eh, bo, ei int32
	var ej, ek, el, em, bp, io, ao, ap, en, aq, B, eo, bq, br, ep, eq int32
	var er, ip, es, et, eu, ev, ew, ex, ey, ez, ar, eA, bs, eB, d, bt int32
	var iq, eC, ir, is, eD, bu, it, eE, q, iu, eF, as, bv, C, iv, iw int32
	var ix, iy, iz, iA, iB, N, eG, bw, iC, iD, eH, eI, iE, iF, iG, eJ int32
	var eK, eL, eM, iH, iI, eN, eO, iJ, eP, iK, iL, bx, eQ, iM, by, bz int32
	var eR, D, bA, eS, iN, eT, O, eU, eV, eW, eX, eY, eZ, e0, iO, e1 int32
	var e2, bB, e3, e4, e5, e6, e7, bC, iP, at, au, e8, av, E, e9, bD int32
	var bE, fa, fb, fc, iQ, fd, fe, ff, fg, fh, fi, fj, fk, aw, fl, bF int32
	var fm, iR, ax, bG, iS, ay, iT, fn, az, bH, bI, fo, fp, fq, iU, iV int32
	var fr, fs, ft, fu, fv, iW, iX, fw, aA, fx, fy, bJ, aB, bK, iY, iZ int32
	var i0, fz, fA, fB, fC, i1, i2, fD, fE, fF, P, i3, bL, fG, fH, fI int32
	var bM, bN, fJ, fK, fL, fM, fN, fO, bO, aC, aD, i4, bP, i5, i6, fP int32
	var fQ, fR, fS, i7, i8, fT, aE, fU, fV, aF, aG, fW, fX, i9, bQ, bR int32
	var e, i, j, ja, fY, jb, jc, fZ, jd, f0, f1, je, f2, f3, jf, f4 int32
	var jg, aH, f5, jh, aI, ji, jj, f6, f7, bS, f8, f9, ga, bT, bU, gb int32
	var jk, jl, jm, jn, jo, gc, gd, ge, gf, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG float64
	var jH, jI, jJ, jK, Q, gg, jL, jM, jN, jO, jP, bV, gh, gi, jQ, jR float64
	var jS, jT, jU, jV, jW, jX, R, gj, jY, jZ, j0, j1, j2, bW, gk, gl float64
	var j3, j4, bX, gm, gn, j5, j6, j7, j8, j9, ka, kb, kc, kd float64
	var ke, kf, kg, kh, gp, ki, kj, kk, kl, gq, gr, gs, km, kn, ko, kp int64
	var kq, kr, ks, kt, ku, kv, gt, gu, kw, kx, gv, ky, kz, kA, kB, kC int64
	var kD, kE, kF, gw, gx, gy, gz, gA, kG, kH, bY, kI, kJ, gB, gC, kK int64
	var kL, kM, kN, kO, kP, kQ, kR, gD, kS, kT, gE, gF, kU, kV, kW, kX int64
	var gG, gH, gI, gJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gK, gM, gP, gS, gV, g7, g8, g9, hc, hf, hi, hl, hs, hv, hy, hL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hM, hO, hT, hW, h0, h2, h4, h5, ic, ig, il, io, ir, iE, iF, iH
	_, _, _, _, _, _, _, _, _, _, _ = iM, iP, iU, iW, iY, i1, i5, i7, i9, ja, jc
	gK = 0
	gL = m.G0
	b = gL - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	bZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if r < bZ {
		goto M
	}
	s = r
	aJ = 0
n:
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	if bZ <= s {
		goto o
	}
	ju = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(ju, float64(0)) != 0 {
		goto N
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	jv = *(*float64)(unsafe.Add(a, _consts[29]))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT+base.I32_trunc_sat_f64_u(jv)+s<<1)+4)))
	b3 = gU
O:
	if b3 != 93 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[24])) = 1
	b4 = 0
	*(*int64)(unsafe.Add(a, _consts[25])) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = s + 1
	ke = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	S = Fn754(m, c, b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b5&2 == b4 {
		T = S
		goto p
	}
	if S < 1 {
		T = S
		goto p
	}
	gY = Fn753(m, c, S, base.B2i32(b5&144 == 0))
	a = m.M
	T = gY
p:
	jx = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(jx, float64(0)) != 0 {
		goto P
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = T
	aM = gZ
Q:
	if aL != 1 {
		goto c
	}
	jz = *(*float64)(unsafe.Add(a, _consts[33]))
	cb = aM + base.I32_trunc_sat_f64_u(jz) + c<<3
	g1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if g1 != 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if g2 < 1114111 {
		goto c
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	g4 = Fn859(m, 3, g3)
	a = m.M
	ce = g4
R:
	gf = ce
S:
	m.G0 = b + 496
	return gf
M:
	jr = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(jr, float64(0)) != 0 {
		goto T
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	js = *(*float64)(unsafe.Add(a, _consts[29]))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(gN+base.I32_trunc_sat_f64_u(js)+r<<1)+4)))
	b0 = gO
U:
	if b0 != 94 {
		s = r
		aJ = 0
		goto n
	}
	b1 = 1
	b2 = r + b1
	*(*int32)(unsafe.Add(a, _consts[26])) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	s = b2
	aJ = b1
	goto n
T:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	jt = *(*float64)(unsafe.Add(a, _consts[29]))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(jt)+r)+4)))
	b0 = gR
	goto U
q:
	gI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gI
	gJ = 4673828216606031872
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gI
	Fn749(m, b, b+96)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	gH = 4677960181303214080
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	Fn749(m, b, b+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = Fn779(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	g7 = 0
	kh = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	g8 = base.B2i32(h <= f)
	if h <= f {
		U = -1
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(jB, float64(0)) != 0 {
		goto V
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[1]))
	jC = *(*float64)(unsafe.Add(a, _consts[29]))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(ha+base.I32_trunc_sat_f64_u(jC)+f<<1)+4)))
	U = hb
r:
	aN = f + 1
	if h <= aN {
		goto e
	}
	jE = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(jE, float64(0)) != 0 {
		goto W
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	jF = *(*float64)(unsafe.Add(a, _consts[29]))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(hg+base.I32_trunc_sat_f64_u(jF)+aN<<1)+4)))
	aO = hh
X:
	if U != 38 {
		goto s
	}
	if aO != 38 {
		goto s
	}
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	k = f
	n = F
	t = h
Y:
	hl = 0
	jH = *(*float64)(unsafe.Add(a, _consts[29]))
	u = V + base.I32_trunc_sat_f64_u(jH)
	jI = *(*float64)(unsafe.Add(a, _consts[28]))
	aP = base.F64_eq(jI, float64(0))
	if aP != 0 {
		goto Z
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(u+k<<1)+4)))
	cf = hm
aa:
	if cf != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	aQ = k + 1
	if t <= aQ {
		e = k
		i = n
		j = t
		goto b
	}
	if aP != 0 {
		goto ab
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(u+aQ<<1)+4)))
	cg = ho
ac:
	if cg != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	W = k + 2
	*(*int32)(unsafe.Add(a, _consts[26])) = W
	if t <= W {
		goto ad
	}
	if aP != 0 {
		goto ae
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(u+W<<1)+4)))
	ch = hq
af:
	if ch == 38 {
		goto ag
	}
ad:
	ci = n + c
	if n < 2 {
		goto ah
	}
	hs = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	jJ = *(*float64)(unsafe.Add(a, _consts[33]))
	aS = base.I32_trunc_sat_f64_u(jJ)
	cj = aR + aS
	v = c + 1
ai:
	aT = v << 3
	ck = cj + aT
	ht = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if v <= c {
		aU = aT
		goto t
	}
	G = aT
	cm = v + -1
aj:
	cn = cj + G
	co = *(*int32)(unsafe.Add(a, uint32(cn+-8)))
	if co <= cl {
		aU = G
		goto t
	}
	cp = aS + G
	cq = 2147483647
	if uint32(cp) < uint32(cq) {
		goto ak
	}
	cr = cq
al:
	cs = aR + cr
	hu = *(*int32)(unsafe.Add(a, uint32(cn+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(cs))) = co
	ct = G + -8
	cu = cm + -1
	if c <= cu {
		G = ct
		cm = cu
		goto aj
	}
	aU = ct
t:
	cv = aU + aS
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto am
	}
	cx = cw
an:
	cy = aR + cx
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(cy))) = cl
	cz = v + 1
	if cz < v {
		goto ao
	}
	aV = cz
ap:
	if aV < ci {
		v = aV
		goto ai
	}
ah:
	if n < 1 {
		aY = c
		goto aq
	}
	hv = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	jK = *(*float64)(unsafe.Add(a, _consts[33]))
	Y = base.I32_trunc_sat_f64_u(jK)
	cA = X + Y
	Z = X + (Y + c<<3)
	w = c
	cB = c
ar:
	aW = w << 3
	aX = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if w <= c {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cA+aW+-4)))
	if cD+1 < cC {
		goto u
	}
	if aX <= cD {
		aa = w
		goto v
	}
	cE = aW + -8
	hw = *(*int32)(unsafe.Add(a, uint32(cA+cE)))
	cF = cE + Y
	cG = 2147483647
	if uint32(cF) < uint32(cG) {
		goto as
	}
	cH = cG
at:
	cI = X + cH
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw
	aa = w
v:
	cN = cB + 1
	if cN < ci {
		Z = Z + 8
		w = aa
		cB = cN
		goto ar
	}
	aY = aa
aq:
	*(*int32)(unsafe.Add(a, _consts[31])) = aY
	cO = aY - c
	g = *(*int32)(unsafe.Add(a, _consts[31]))
	aZ = Fn777(m)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if aZ < 0 {
		goto au
	}
	cP = b + 480
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[31]))
	cQ = (hz + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	if cQ <= a0 {
		goto av
	}
	if a0 != 0 {
		goto aw
	}
	Q = float64(4096)
ax:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cR = base.I32_trunc_sat_f64_s(Q)
ay:
	o = cR
az:
	if o < cQ {
		o = o << 1
		goto az
	}
	if uint32(o) < 8193 {
		goto aA
	}
	hB = Fn1760(m, o, 0)
	a = m.M
	H = hB
f:
	cT = 2147483647
	if uint32(H) < uint32(cT) {
		goto aB
	}
	a2 = cT
aC:
	gg = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(gg, float64(0)) != 0 {
		goto x
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[31]))
	cU = hK << 3
	if cU == hJ {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cV+a2, cV+base.I32_trunc_sat_f64_u(gg), cU)
x:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	hL = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[32])) = o
av:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(cP))) = gp
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[31]))
	jL = *(*float64)(unsafe.Add(a, _consts[33]))
	cW = hN<<3 + base.I32_trunc_sat_f64_u(jL)
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto aD
	}
	cY = cX
aE:
	cZ = V + cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aZ
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = hP + 1
au:
	ki = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	kk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kl
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gq
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gq
	jM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	c0 = Fn1863(m, b+176, b+160)
	a = m.M
	if c0 != 2 {
		c2 = c0
		goto aF
	}
	if gs == 2 {
		goto g
	}
	if gs&4294967167 != 67 {
		goto g
	}
	c1 = base.I32_trunc_sat_f64_u(jM)
	if c1 == 0 {
		goto aG
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(V+c1)))
	c2 = base.B2i32(hQ == 0)
aF:
	if c2 == 0 {
		goto g
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
aH:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kt
	hS = *(*int32)(unsafe.Add(a, _consts[31]))
	a3 = hS - g
	c3 = a3 + g
	if a3 < 2 {
		goto aI
	}
	hT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	jN = *(*float64)(unsafe.Add(a, _consts[33]))
	a5 = base.I32_trunc_sat_f64_u(jN)
	c4 = a4 + a5
	y = g + 1
aJ:
	a6 = y << 3
	c5 = c4 + a6
	hU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if y <= g {
		a7 = a6
		goto y
	}
	I = a6
	c7 = y + -1
aK:
	c8 = c4 + I
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+-8)))
	if c9 <= c6 {
		a7 = I
		goto y
	}
	da = a5 + I
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aL
	}
	dc = db
aM:
	dd = a4 + dc
	hV = *(*int32)(unsafe.Add(a, uint32(c8+-4)))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(dd))) = c9
	de = I + -8
	df = c7 + -1
	if g <= df {
		I = de
		c7 = df
		goto aK
	}
	a7 = de
y:
	dg = a7 + a5
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto aN
	}
	di = dh
aO:
	dj = a4 + di
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(dj))) = c6
	dk = y + 1
	if dk < y {
		goto aP
	}
	a8 = dk
aQ:
	if a8 < c3 {
		y = a8
		goto aJ
	}
aI:
	if a3 < 1 {
		bb = g
		goto aR
	}
	hW = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	jO = *(*float64)(unsafe.Add(a, _consts[33]))
	ad = base.I32_trunc_sat_f64_u(jO)
	dl = ac + ad
	ae = ac + (ad + g<<3)
	z = g
	dm = g
aS:
	a9 = z << 3
	ba = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if z <= g {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(dl+a9+-4)))
	if do+1 < dn {
		goto z
	}
	if ba <= do {
		af = z
		goto A
	}
	dp = a9 + -8
	hX = *(*int32)(unsafe.Add(a, uint32(dl+dp)))
	dq = dp + ad
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aT
	}
	ds = dr
aU:
	dt = ac + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dt))) = hX
	af = z
A:
	dy = dm + 1
	if dy < c3 {
		ae = ae + 8
		z = af
		dm = dy
		goto aS
	}
	bb = af
aR:
	*(*int32)(unsafe.Add(a, _consts[31])) = bb
	dz = bb - g
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	hY = m.G0
	bc = hY - 16
	m.G0 = bc
	if cO < 1 {
		aj = J
		goto h
	}
	if dz < 1 {
		aj = J
		goto h
	}
	dA = 0
	jP = *(*float64)(unsafe.Add(a, _consts[33]))
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = J
	bV = jP
	bd = dA
	be = dA
aV:
	dD = dB + base.I32_trunc_sat_f64_u(bV)
	dE = 3
	dF = dD + (be+c)<<(uint(dE)%32)
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = dD + (bd+g)<<(uint(dE)%32)
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI < dG {
		goto aW
	}
	bf = dI
aX:
	ag = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	hZ = base.B2i32(ag < ah)
	if ag < ah {
		goto aY
	}
	bg = ah
aZ:
	if bg < bf {
		ai = dC
		gi = bV
		goto a0
	}
	Fn861(m, bc, 1)
	a = m.M
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[31]))
	gh = *(*float64)(unsafe.Add(a, _consts[33]))
	dJ = h1<<3 + base.I32_trunc_sat_f64_u(gh)
	dK = 2147483647
	if uint32(dJ) < uint32(dK) {
		goto a1
	}
	dL = dK
a2:
	dM = dB + dL
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(dM))) = bf
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[31]))
	dN = h3 + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = dN
	ai = dN
	gi = gh
a0:
	dO = be + hZ
	if cO <= dO {
		aj = ai
		goto h
	}
	dP = bd + base.B2i32(ah <= ag)
	if dP < dz {
		dC = ai
		bV = gi
		bd = dP
		be = dO
		goto aV
	}
	aj = ai
h:
	m.G0 = bc + 16
	ak = aj - J
	dQ = ak << 3
	if dQ == 0 {
		goto a3
	}
	jQ = *(*float64)(unsafe.Add(a, _consts[33]))
	dR = V + base.I32_trunc_sat_f64_u(jQ)
	base.MemoryCopy(m, dR+c<<3, dR+J<<3, dQ)
a3:
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ak + c
	bh = *(*int32)(unsafe.Add(a, _consts[26]))
	bi = *(*int32)(unsafe.Add(a, _consts[27]))
	if bh < bi {
		k = bh
		n = ak
		t = bi
		goto Y
	}
	e = bh
	i = ak
	j = bi
b:
	if j <= e {
		goto q
	}
	j6 = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(j6, float64(0)) != 0 {
		goto a4
	}
	ja = 0
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	j7 = *(*float64)(unsafe.Add(a, _consts[29]))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(j7)+e<<1)+4)))
	f0 = jb
	f1 = fY
a5:
	if f0 != 93 {
		goto q
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = e + 1
	if aJ == je {
		goto B
	}
	gD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gD
	kS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kT
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gD
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	f2 = Fn1863(m, b+80, b+64)
	a = m.M
	if f2 != 2 {
		f4 = f2
		goto a6
	}
	if gF == 2 {
		goto d
	}
	if gF&4294967167 != 67 {
		goto d
	}
	f3 = base.I32_trunc_sat_f64_u(j9)
	if f3 == 0 {
		goto B
	}
	jf = *(*int32)(unsafe.Add(a, uint32(f1+f3)))
	f4 = base.B2i32(jf == 0)
a6:
	if f4 == 0 {
		goto d
	}
B:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kV
	jg = 0
	aH = Fn754(m, c, i)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if f5&2 == jg {
		aI = aH
		goto C
	}
	if aH < 1 {
		aI = aH
		goto C
	}
	jh = Fn753(m, c, aH, base.B2i32(f5&144 == 0))
	a = m.M
	aI = jh
C:
	ka = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ka, float64(0)) != 0 {
		goto a7
	}
	ji = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = aI
	bU = ji
a8:
	if bT != 1 {
		goto i
	}
	kc = *(*float64)(unsafe.Add(a, _consts[33]))
	gb = bU + base.I32_trunc_sat_f64_u(kc) + c<<3
	jk = *(*int32)(unsafe.Add(a, uint32(gb)))
	if jk != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if jl < 1114111 {
		goto i
	}
	jm = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	jn = Fn859(m, 3, jm)
	a = m.M
	ge = jn
a9:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, _consts[24])) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, _consts[25])) = kX
	gf = ge
	goto S
N:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	jw = *(*float64)(unsafe.Add(a, _consts[29]))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(jw)+s)+4)))
	b3 = gX
	goto O
P:
	g0 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = Fn754(m, c, T)
	a = m.M
	aK = Fn756(m, c, b7, 1114111)
	a = m.M
	b8 = aK << 3
	if b8 == g0 {
		goto ba
	}
	jy = *(*float64)(unsafe.Add(a, _consts[33]))
	b9 = b6 + base.I32_trunc_sat_f64_u(jy)
	ca = 3
	base.MemoryCopy(m, b9+c<<(uint(ca)%32), b9+(b7+c)<<(uint(ca)%32), b8)
ba:
	*(*int32)(unsafe.Add(a, _consts[31])) = aK + c
	aL = aK
	aM = b6
	goto Q
c:
	g5 = 0
	cc = Fn859(m, 2, g5)
	a = m.M
	jA = *(*float64)(unsafe.Add(a, _consts[35]))
	cd = aM + cc*24 + base.I32_trunc_sat_f64_u(jA)
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	ce = cc
	goto R
a:
	return 0
V:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[1]))
	jD = *(*float64)(unsafe.Add(a, _consts[29]))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+base.I32_trunc_sat_f64_u(jD)+f)+4)))
	U = he
	goto r
bb:
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	l = f
	p = F
	K = h
bc:
	ig = 0
	jU = *(*float64)(unsafe.Add(a, _consts[29]))
	an = am + base.I32_trunc_sat_f64_u(jU)
	jV = *(*float64)(unsafe.Add(a, _consts[28]))
	d1 = base.F64_eq(jV, float64(0))
	if d1 != 0 {
		goto bd
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(an+l<<1)+4)))
	d2 = ih
be:
	if d2 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	bk = l + 1
	if K <= bk {
		e = l
		i = p
		j = K
		goto b
	}
	if d1 != 0 {
		goto bf
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(an+bk<<1)+4)))
	d3 = ij
bg:
	if d3 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	d4 = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = l + d4
	d5 = p + c
	if p < d4 {
		goto bh
	}
	il = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	jW = *(*float64)(unsafe.Add(a, _consts[33]))
	bm = base.I32_trunc_sat_f64_u(jW)
	d6 = bl + bm
	A = c + 1
bi:
	bn = A << 3
	d7 = d6 + bn
	im = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if A <= c {
		bo = bn
		goto D
	}
	L = bn
	d9 = A + -1
bj:
	ea = d6 + L
	eb = *(*int32)(unsafe.Add(a, uint32(ea+-8)))
	if eb <= d8 {
		bo = L
		goto D
	}
	ec = bm + L
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto bk
	}
	ee = ed
bl:
	ef = bl + ee
	in = *(*int32)(unsafe.Add(a, uint32(ea+-4)))
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(ef))) = eb
	eg = L + -8
	eh = d9 + -1
	if c <= eh {
		L = eg
		d9 = eh
		goto bj
	}
	bo = eg
D:
	ei = bo + bm
	ej = 2147483647
	if uint32(ei) < uint32(ej) {
		goto bm
	}
	ek = ej
bn:
	el = bl + ek
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(el))) = d8
	em = A + 1
	if em < A {
		goto bo
	}
	bp = em
bp:
	if bp < d5 {
		A = bp
		goto bi
	}
bh:
	if p < 1 {
		bs = c
		goto bq
	}
	io = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	jX = *(*float64)(unsafe.Add(a, _consts[33]))
	ap = base.I32_trunc_sat_f64_u(jX)
	en = ao + ap
	aq = ao + (ap + c<<3)
	B = c
	eo = c
br:
	bq = B << 3
	br = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if B <= c {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(en+bq+-4)))
	if eq+1 < ep {
		goto E
	}
	if br <= eq {
		ar = B
		goto F
	}
	er = bq + -8
	ip = *(*int32)(unsafe.Add(a, uint32(en+er)))
	es = er + ap
	et = 2147483647
	if uint32(es) < uint32(et) {
		goto bs
	}
	eu = et
bt:
	ev = ao + eu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ev))) = ip
	ar = B
F:
	eA = eo + 1
	if eA < d5 {
		aq = aq + 8
		B = ar
		eo = eA
		goto br
	}
	bs = ar
bq:
	*(*int32)(unsafe.Add(a, _consts[31])) = bs
	eB = bs - c
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	bt = Fn777(m)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if bt < 0 {
		goto bu
	}
	eC = b + 480
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[31]))
	eD = (is + 1) << 3
	bu = *(*int32)(unsafe.Add(a, _consts[32]))
	if eD <= bu {
		goto bv
	}
	if bu != 0 {
		goto bw
	}
	R = float64(4096)
bx:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto G
	}
	eE = base.I32_trunc_sat_f64_s(R)
by:
	q = eE
bz:
	if q < eD {
		q = q << 1
		goto bz
	}
	if uint32(q) < 8193 {
		goto bA
	}
	iu = Fn1760(m, q, 0)
	a = m.M
	N = iu
j:
	eG = 2147483647
	if uint32(N) < uint32(eG) {
		goto bB
	}
	bw = eG
bC:
	gj = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(gj, float64(0)) != 0 {
		goto H
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[31]))
	eH = iD << 3
	if eH == iC {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, eI+bw, eI+base.I32_trunc_sat_f64_u(gj), eH)
H:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	iE = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(bw)
	*(*int32)(unsafe.Add(a, _consts[32])) = q
bv:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(eC))) = gA
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[31]))
	jY = *(*float64)(unsafe.Add(a, _consts[33]))
	eJ = iG<<3 + base.I32_trunc_sat_f64_u(jY)
	eK = 2147483647
	if uint32(eJ) < uint32(eK) {
		goto bD
	}
	eL = eK
bE:
	eM = am + eL
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(eM))) = bt
	iH = 0
	iI = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = iI + 1
bu:
	kG = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kG
	kH = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	kI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	gB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	eN = Fn1863(m, b+256, b+240)
	a = m.M
	if eN != 2 {
		eP = eN
		goto bF
	}
	if gC == 2 {
		goto k
	}
	if gC&4294967167 != 67 {
		goto k
	}
	eO = base.I32_trunc_sat_f64_u(jZ)
	if eO == 0 {
		goto bG
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(am+eO)))
	eP = base.B2i32(iJ == 0)
bF:
	if eP == 0 {
		goto k
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
bH:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kR
	iL = *(*int32)(unsafe.Add(a, _consts[31]))
	bx = iL - d
	eQ = bx + d
	if bx < 2 {
		goto bI
	}
	iM = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	j0 = *(*float64)(unsafe.Add(a, _consts[33]))
	bz = base.I32_trunc_sat_f64_u(j0)
	eR = by + bz
	D = d + 1
bJ:
	bA = D << 3
	eS = eR + bA
	iN = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if D <= d {
		bB = bA
		goto I
	}
	O = bA
	eU = D + -1
bK:
	eV = eR + O
	eW = *(*int32)(unsafe.Add(a, uint32(eV+-8)))
	if eW <= eT {
		bB = O
		goto I
	}
	eX = bz + O
	eY = 2147483647
	if uint32(eX) < uint32(eY) {
		goto bL
	}
	eZ = eY
bM:
	e0 = by + eZ
	iO = *(*int32)(unsafe.Add(a, uint32(eV+-4)))
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(e0))) = eW
	e1 = O + -8
	e2 = eU + -1
	if d <= e2 {
		O = e1
		eU = e2
		goto bK
	}
	bB = e1
I:
	e3 = bB + bz
	e4 = 2147483647
	if uint32(e3) < uint32(e4) {
		goto bN
	}
	e5 = e4
bO:
	e6 = by + e5
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(e6))) = eT
	e7 = D + 1
	if e7 < D {
		goto bP
	}
	bC = e7
bQ:
	if bC < eQ {
		D = bC
		goto bJ
	}
bI:
	if bx < 1 {
		bF = d
		goto bR
	}
	iP = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	j1 = *(*float64)(unsafe.Add(a, _consts[33]))
	au = base.I32_trunc_sat_f64_u(j1)
	e8 = at + au
	av = at + (au + d<<3)
	E = d
	e9 = d
bS:
	bD = E << 3
	bE = *(*int32)(unsafe.Add(a, uint32(av+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if E <= d {
		goto J
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e8+bD+-4)))
	if fb+1 < fa {
		goto J
	}
	if bE <= fb {
		aw = E
		goto K
	}
	fc = bD + -8
	iQ = *(*int32)(unsafe.Add(a, uint32(e8+fc)))
	fd = fc + au
	fe = 2147483647
	if uint32(fd) < uint32(fe) {
		goto bT
	}
	ff = fe
bU:
	fg = at + ff
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fg))) = iQ
	aw = E
K:
	fl = e9 + 1
	if fl < eQ {
		av = av + 8
		E = aw
		e9 = fl
		goto bS
	}
	bF = aw
bR:
	*(*int32)(unsafe.Add(a, _consts[31])) = bF
	fm = bF - d
	iR = 0
	ax = *(*int32)(unsafe.Add(a, _consts[31]))
	bG = 1114111
	iS = m.G0
	ay = iS - 16
	m.G0 = ay
	if fm < 1 {
		aB = iR
		bK = ax
		goto L
	}
	iT = 0
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	j2 = *(*float64)(unsafe.Add(a, _consts[33]))
	az = fn + d<<3
	bH = d + 1
	bI = iT
	fo = ax
	bW = j2
bV:
	fp = base.I32_trunc_sat_f64_u(bW)
	fq = *(*int32)(unsafe.Add(a, uint32(az+fp)))
	if fq <= bI {
		aA = fo
		gl = bW
		fx = fp
		goto bW
	}
	Fn861(m, ay, 1)
	a = m.M
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[31]))
	gk = *(*float64)(unsafe.Add(a, _consts[33]))
	fr = base.I32_trunc_sat_f64_u(gk)
	fs = iV<<3 + fr
	ft = 2147483647
	if uint32(fs) < uint32(ft) {
		goto bX
	}
	fu = ft
bY:
	fv = fn + fu
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = fq + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = bI
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[31]))
	fw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = fw
	aA = fw
	gl = gk
	fx = fr
bW:
	fy = *(*int32)(unsafe.Add(a, uint32(az+fx+4)))
	bJ = fy + 1
	if bG <= fy {
		aB = bJ
		bK = aA
		goto L
	}
	if bH < fm+d {
		az = az + 8
		bH = bH + 1
		bI = bJ
		fo = aA
		bW = gl
		goto bV
	}
	aB = bJ
	bK = aA
L:
	if bG < aB {
		fE = bK
		goto bZ
	}
	Fn861(m, ay, 1)
	a = m.M
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[1]))
	i0 = *(*int32)(unsafe.Add(a, _consts[31]))
	j3 = *(*float64)(unsafe.Add(a, _consts[33]))
	fz = i0<<3 + base.I32_trunc_sat_f64_u(j3)
	fA = 2147483647
	if uint32(fz) < uint32(fA) {
		goto b0
	}
	fB = fA
b1:
	fC = iZ + fB
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(fC))) = aB
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[31]))
	fD = i2 + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = fD
	fE = fD
bZ:
	m.G0 = ay + 16
	fF = fE - ax
	P = *(*int32)(unsafe.Add(a, _consts[31]))
	i3 = m.G0
	bL = i3 - 16
	m.G0 = bL
	if eB < 1 {
		aF = P
		goto l
	}
	if fF < 1 {
		aF = P
		goto l
	}
	fG = 0
	j4 = *(*float64)(unsafe.Add(a, _consts[33]))
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	fI = P
	bX = j4
	bM = fG
	bN = fG
b2:
	fJ = fH + base.I32_trunc_sat_f64_u(bX)
	fK = 3
	fL = fJ + (bN+c)<<(uint(fK)%32)
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = fJ + (bM+ax)<<(uint(fK)%32)
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO < fM {
		goto b3
	}
	bO = fO
b4:
	aC = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	i4 = base.B2i32(aC < aD)
	if aC < aD {
		goto b5
	}
	bP = aD
b6:
	if bP < bO {
		aE = fI
		gn = bX
		goto b7
	}
	Fn861(m, bL, 1)
	a = m.M
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[31]))
	gm = *(*float64)(unsafe.Add(a, _consts[33]))
	fP = i6<<3 + base.I32_trunc_sat_f64_u(gm)
	fQ = 2147483647
	if uint32(fP) < uint32(fQ) {
		goto b8
	}
	fR = fQ
b9:
	fS = fH + fR
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(fS))) = bO
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[31]))
	fT = i8 + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = fT
	aE = fT
	gn = gm
b7:
	fU = bN + i4
	if eB <= fU {
		aF = aE
		goto l
	}
	fV = bM + base.B2i32(aD <= aC)
	if fV < fF {
		fI = aE
		bX = gn
		bM = fV
		bN = fU
		goto b2
	}
	aF = aE
l:
	m.G0 = bL + 16
	aG = aF - P
	fW = aG << 3
	if fW == 0 {
		goto ca
	}
	j5 = *(*float64)(unsafe.Add(a, _consts[33]))
	fX = am + base.I32_trunc_sat_f64_u(j5)
	base.MemoryCopy(m, fX+c<<3, fX+P<<3, fW)
ca:
	i9 = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = aG + c
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	bR = *(*int32)(unsafe.Add(a, _consts[27]))
	if bQ < bR {
		l = bQ
		p = aG
		K = bR
		goto bc
	}
	e = bQ
	i = aG
	j = bR
	goto b
ag:
	gy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gy
	gz = 4677955783256702976
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	Fn749(m, b, b+16)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h <= f {
		goto cb
	}
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	al = f
	bj = F
	dT = h
cc:
	h5 = 0
	jR = *(*float64)(unsafe.Add(a, _consts[29]))
	dU = dS + base.I32_trunc_sat_f64_u(jR)
	jS = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(jS, float64(0)) != 0 {
		goto cd
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(dU+al<<1)+4)))
	dV = h6
ce:
	if dV == 93 {
		e = al
		i = bj
		j = dT
		goto b
	}
	h8 = Fn779(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ku
	kv = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kv
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gt
	gu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gu
	kw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gt
	jT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	dW = Fn1863(m, b+336, b+320)
	a = m.M
	if dW != 2 {
		dY = dW
		goto cf
	}
	if gv == 2 {
		goto m
	}
	if gv&4294967167 != 67 {
		goto m
	}
	dX = base.I32_trunc_sat_f64_u(jT)
	if dX == 0 {
		goto cg
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dS+dX)))
	dY = base.B2i32(ia == 0)
cf:
	if dY == 0 {
		goto m
	}
cg:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kz
ch:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kF
	ic = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[26]))
	d0 = *(*int32)(unsafe.Add(a, _consts[27]))
	if dZ < d0 {
		al = dZ
		bj = h8 + bj
		dT = d0
		goto cc
	}
cb:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = 4673828216606031872
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gw
	Fn749(m, b, b+272)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	jG = *(*float64)(unsafe.Add(a, _consts[29]))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+base.I32_trunc_sat_f64_u(jG)+aN)+4)))
	aO = hk
	goto X
s:
	if U != 45 {
		goto e
	}
	if aO == 45 {
		goto bb
	}
	goto e
Z:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(u+k)+4)))
	cf = hn
	goto aa
ab:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u+aQ)+4)))
	cg = hp
	goto ac
ae:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(u+W)+4)))
	ch = hr
	goto af
ak:
	cr = cp
	goto al
am:
	cx = cv
	goto an
ao:
	aV = 2147483647
	goto ap
u:
	cJ = aW + Y
	cK = 2147483647
	if uint32(cJ) < uint32(cK) {
		goto ci
	}
	cL = cK
cj:
	cM = X + cL
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cM))) = cC
	aa = w + 1
	goto v
as:
	cH = cF
	goto at
ci:
	cL = cJ
	goto cj
w:
	hA = Fn1747(m, Q)
	a = m.M
	cR = hA
	goto ay
aw:
	Q = base.F64_convert_i32_s(a0)
	goto ax
aA:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[36]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[3]))))
	a1 = cS * 12
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	hC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(hC) <= uint32(x) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = x + ab
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[6]))
	hF = 254
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(x)>>4)))) = uint8(hF)
	if ab == hD {
		H = x
		goto f
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hH+x, hG, ab)
	H = x
	goto f
ck:
	hI = Fn1760(m, ab, 0)
	a = m.M
	H = hI
	goto f
aB:
	a2 = H
	goto aC
aD:
	cY = cW
	goto aE
g:
	km = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kr
	Fn865(m, b+480, b+144, b+128, b+112)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto aH
aL:
	dc = da
	goto aM
aN:
	di = dg
	goto aO
aP:
	a8 = 2147483647
	goto aQ
z:
	du = a9 + ad
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto cl
	}
	dw = dv
cm:
	dx = ac + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dx))) = dn
	af = z + 1
	goto A
aT:
	ds = dq
	goto aU
cl:
	dw = du
	goto cm
aW:
	bf = dG
	goto aX
aY:
	bg = ag
	goto aZ
a1:
	dL = dJ
	goto a2
cd:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dU+al)+4)))
	dV = h7
	goto ce
m:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kD
	Fn864(m, b+480, b+304, b+288)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto ch
bd:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(an+l)+4)))
	d2 = ii
	goto be
bf:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(an+bk)+4)))
	d3 = ik
	goto bg
bk:
	ee = ec
	goto bl
bm:
	ek = ei
	goto bn
bo:
	bp = 2147483647
	goto bp
E:
	ew = bq + ap
	ex = 2147483647
	if uint32(ew) < uint32(ex) {
		goto cn
	}
	ey = ex
co:
	ez = ao + ey
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ez))) = ep
	ar = B + 1
	goto F
bs:
	eu = es
	goto bt
cn:
	ey = ew
	goto co
G:
	it = Fn1747(m, R)
	a = m.M
	eE = it
	goto by
bw:
	R = base.F64_convert_i32_s(bu)
	goto bx
bA:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[36]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(eF<<1)+uint32(_consts[3]))))
	bv = eF * 12
	C = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	iv = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[5])))
	if uint32(iv) <= uint32(C) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4]))) = C + as
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[6]))
	iy = 254
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(C)>>4)))) = uint8(iy)
	if as == iw {
		N = C
		goto j
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, iA+C, iz, as)
	N = C
	goto j
cp:
	iB = Fn1760(m, as, 0)
	a = m.M
	N = iB
	goto j
bB:
	bw = N
	goto bC
bD:
	eL = eJ
	goto bE
k:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kP
	Fn865(m, b+480, b+224, b+208, b+192)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto bH
bL:
	eZ = eX
	goto bM
bN:
	e5 = e3
	goto bO
bP:
	bC = 2147483647
	goto bQ
J:
	fh = bD + au
	fi = 2147483647
	if uint32(fh) < uint32(fi) {
		goto cq
	}
	fj = fi
cr:
	fk = at + fj
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fk))) = fa
	aw = E + 1
	goto K
bT:
	ff = fd
	goto bU
cq:
	fj = fh
	goto cr
bX:
	fu = fs
	goto bY
b0:
	fB = fz
	goto b1
b3:
	bO = fM
	goto b4
b5:
	bP = aC
	goto b6
b8:
	fR = fP
	goto b9
a4:
	jc = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	j8 = *(*float64)(unsafe.Add(a, _consts[29]))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+base.I32_trunc_sat_f64_u(j8)+e)+4)))
	f0 = jd
	f1 = fZ
	goto a5
a7:
	jj = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[1]))
	f7 = Fn754(m, c, aI)
	a = m.M
	bS = Fn756(m, c, f7, 1114111)
	a = m.M
	f8 = bS << 3
	if f8 == jj {
		goto cs
	}
	kb = *(*float64)(unsafe.Add(a, _consts[33]))
	f9 = f6 + base.I32_trunc_sat_f64_u(kb)
	ga = 3
	base.MemoryCopy(m, f9+c<<(uint(ga)%32), f9+(f7+c)<<(uint(ga)%32), f8)
cs:
	*(*int32)(unsafe.Add(a, _consts[31])) = bS + c
	bT = bS
	bU = f6
	goto a8
i:
	jo = 0
	gc = Fn859(m, 2, jo)
	a = m.M
	kd = *(*float64)(unsafe.Add(a, _consts[35]))
	gd = bU + gc*24 + base.I32_trunc_sat_f64_u(kd)
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = c
	ge = gc
	goto a9
}
func Fn779(m *base.Module) int32 {
	a := m.M
	var at, b, au, h, av, aw, ax, o, A, ay, az, B, aA, aB, C, aC int32
	var c, D, p, E, F, aD, aE, G, aF, aG, H, s, aH, I, aI, aJ int32
	var J, t, aK, K, d, aL, L, q, u, f, aM, aN, aO, aP, aQ, aR int32
	var aS, i, N, v, aT, aU, O, P, aV, aW, aX, Q, R, S, T, aY int32
	var aZ, U, a0, a1, j, V, a2, a3, W, w, a4, X, e, a5, Y, r int32
	var x, g, a6, a7, a8, a9, ba, bb, bc, k, Z, y, bd, be, aa, ab int32
	var bf, bg, bh, ac, ad, ae, af, bi, bj, ag, z int32
	var ah, ai, aj, ak, l, al, bk, n, am, bl float64
	var an, ao, ap, aq, ar, as int64
	_, _, _, _, _, _, _, _, _, _, _ = ax, az, aB, aI, aV, aW, aY, a2, bf, bg, bi
	at = m.G0
	b = at - 80
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	h = Fn777(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < h {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[31]))
	z = aw
e:
	m.G0 = b + 80
	return z - au
j:
	ax = 0
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	if o < A {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	j = ay
b:
	V = b + 64
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[31]))
	W = (a3 + 1) << 3
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	if W <= w {
		goto l
	}
	if w != 0 {
		goto m
	}
	n = float64(4096)
n:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	X = base.I32_trunc_sat_f64_s(n)
o:
	e = X
p:
	if e < W {
		e = e << 1
		goto p
	}
	if uint32(e) < 8193 {
		goto q
	}
	a5 = Fn1760(m, e, 0)
	a = m.M
	k = a5
c:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto r
	}
	y = Z
s:
	am = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	aa = be << 3
	if aa == bd {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ab+y, ab+base.I32_trunc_sat_f64_u(am), aa)
g:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	bf = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, _consts[32])) = e
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(V))) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[31]))
	bl = *(*float64)(unsafe.Add(a, _consts[33]))
	ac = bh<<3 + base.I32_trunc_sat_f64_u(bl)
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto t
	}
	ae = ad
u:
	af = j + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	ag = bj + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ag
	z = ag
	goto e
a:
	return 0
k:
	ah = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto v
	}
	az = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, _consts[29]))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(ai)+o<<1)+4)))
	c = B
	ak = ai
	D = aA
w:
	if D != 45 {
		j = c
		goto b
	}
	p = o + 1
	if A <= p {
		goto x
	}
	E = c + base.I32_trunc_sat_f64_u(ak)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto y
	}
	F = E + p<<1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aD == 93 {
		j = c
		goto b
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	H = aE
z:
	if H == 45 {
		j = c
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, _consts[26])) = p
	s = Fn777(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if s <= -1 {
		goto A
	}
	if uint32(s) < uint32(h) {
		goto B
	}
	I = b + 64
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[31]))
	J = (aJ + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if J <= t {
		goto C
	}
	if t != 0 {
		goto D
	}
	l = float64(4096)
E:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	K = base.I32_trunc_sat_f64_s(l)
F:
	d = K
G:
	if d < J {
		d = d << 1
		goto G
	}
	if uint32(d) < 8193 {
		goto H
	}
	aL = Fn1760(m, d, 0)
	a = m.M
	i = aL
d:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto I
	}
	v = N
J:
	al = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto i
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[31]))
	O = aU << 3
	if O == aT {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+v, P+base.I32_trunc_sat_f64_u(al), O)
i:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[32])) = d
C:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	bk = *(*float64)(unsafe.Add(a, _consts[33]))
	Q = aX<<3 + base.I32_trunc_sat_f64_u(bk)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto K
	}
	S = R
L:
	T = c + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[31]))
	U = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = U
	z = U
	goto e
v:
	aB = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, _consts[29]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aj)+o)+4)))
	c = C
	ak = aj
	D = aC
	goto w
y:
	G = E + p
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aF == 93 {
		j = c
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	H = aG
	goto z
B:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = 4673861201954865152
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn749(m, b, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn749(m, b, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = Fn1747(m, l)
	a = m.M
	K = aK
	goto F
D:
	l = base.F64_convert_i32_s(t)
	goto E
H:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[36]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[3]))))
	u = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aM) <= uint32(f) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = f + q
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if q == aN {
		i = f
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aR+f, aQ, q)
	i = f
	goto d
M:
	aS = Fn1760(m, q, 0)
	a = m.M
	i = aS
	goto d
I:
	v = i
	goto J
K:
	S = Q
	goto L
f:
	a4 = Fn1747(m, n)
	a = m.M
	X = a4
	goto o
m:
	n = base.F64_convert_i32_s(w)
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[36]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[3]))))
	x = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if uint32(a6) <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4]))) = g + r
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = 254
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>4)))) = uint8(a9)
	if r == a7 {
		k = g
		goto c
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bb+g, ba, r)
	k = g
	goto c
N:
	bc = Fn1760(m, r, 0)
	a = m.M
	k = bc
	goto c
r:
	y = k
	goto s
t:
	ae = ac
	goto u
}
func Fn783(m *base.Module) int32 {
	a := m.M
	var ef, eg, b, l, c, g, eh, ei, ej, ek, el, em, Q, ax, bg, en int32
	var bh, eo, R, ep, eq, er, es, et, eu, S, bi, bj, ev, ew, ex, ey int32
	var ez, eA, T, eB, eC, bk, eD, eE, bl, eF, bm, f, t, eG, bn, eH int32
	var eI, ay, U, az, eJ, bo, V, eK, eL, eM, W, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, bp, bq, eV, eW, eX, eY, X, eZ, e0, e1, e2, e3, e4 int32
	var e5, br, Y, e6, e7, bs, aA, aB, e8, bt, Z, e9, fa, fb, aa, fc int32
	var fd, fe, ff, fg, fh, fi, fj, bu, bv, fk, fl, fm, fn, fo, fp, aC int32
	var fq, fr, bw, bx, aD, fs, by, ab, ft, fu, fv, A, fw, fx, fy, fz int32
	var fA, fB, fC, fD, bz, bA, fE, fF, fG, fH, ac, bB, i, B, C, fI int32
	var fJ, ad, n, o, fK, fL, bC, bD, bE, bF, ae, j, bG, bH, bI, bJ int32
	var bK, aE, fM, af, fN, fO, bL, bM, fP, aF, fQ, bN, ag, fR, ah, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, bO, bP, f0, f1, f2, f3, f4, aG, f5 int32
	var f6, f7, bQ, bR, f8, f9, ga, bS, gb, gc, gd, ge, gf, gg, aH, gh int32
	var gi, gj, gk, gl, gm, gn, d, bT, bU, aI, gp, bV, p, gq, bW, ai int32
	var aJ, u, gr, gs, gt, gu, gv, gw, gx, D, bX, aK, gy, gz, bY, bZ int32
	var gA, gB, E, gC, b0, b1, b2, gD, b3, b4, b5, aL, gE, b6, q, gF int32
	var b7, aj, aM, v, gG, gH, gI, gJ, gK, gL, gM, F, b8, aN, gN, gO int32
	var b9, ca, gP, gQ, gR, cb, cc, cd, gS, ce, cf, cg, aO, gT, ch, r int32
	var gU, ci, ak, aP, w, gV, gW, gX, gY, gZ, g0, g1, G, cj, aQ, g2 int32
	var g3, ck, cl, g4, g5, g6, cm, cn, co, g7, g8, cp, g9, aR, aS, cq int32
	var x, aT, cr, ha, cs, H, ct, cu, cv, cw, cx, cy, cz, hb, cA, cB int32
	var aU, cC, cD, cE, cF, cG, aV, hc, al, am, cH, an, y, cI, aW, aX int32
	var cJ, cK, cL, hd, cM, cN, cO, cP, cQ, cR, cS, cT, I, cU, aY, aZ int32
	var he, hf, ao, a0, hg, cV, ap, a1, a2, cW, cX, cY, hh, hi, cZ, c0 int32
	var c1, c2, c3, hj, hk, c4, aq, c5, c6, a3, ar, a4, hl, hm, hn, c7 int32
	var c8, c9, da, ho, hp, db, dc, a5, dd, de, df, hq, dg, dh, hr, hs int32
	var ht, hu, di, hv, hw, hx, hy, hz, hA, k, a6, hB, hC, a7, a8, hD int32
	var hE, hF, hG, hH, hI, a9, dj, h, J, hJ, hK, ba, hL, hM, hN, as int32
	var at, hO, dk, dl, dm, dn, hP, hQ, bb, hR, do, dp, hS, hT, hU, dq int32
	var dr, ds, hV, dt, du, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var s, h7, au, h8, dv, dw, dx, bc, h9, dy, av, ia, ib, ic, K, id int32
	var ie, dz, ig, ih, dA, ii, ij, e, ik int32
	var dB, il, im, dC, dD, in, io, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5 int64
	var ip, iq, ir, is, it, iu, aw, d6, d7, bd, iv, iw, ix, iy, iz, iA float64
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, z, be, d8, d9, L, iL float64
	var iM, iN, iO, iP, N, ea, iQ, O, eb, iR, P, ec, iS, iT, iU, iV float64
	var bf, ed, ee, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 float64
	var i9, ja, jb, jc, jd float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, eh, ek, ep, es, eC, eE, eG, eM, eP, eS, eV, e0, e3, e6, fb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fe, fh, fk, fm, fp, fv, fy, fB, fE, fM, fO, fR, fU, fX, f0, f6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f7, gn, gA, gB, gD, gP, gQ, gS, g4, g5, g7, g9, hc, hh, hj, hl
	_, _, _, _, _, _, _, _, _ = ho, hv, hy, hD, hG, hJ, hN, ic, ie
	ef = 0
	dB = 0
	eg = m.G0
	b = eg - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dB
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	c = *(*int32)(unsafe.Add(a, _consts[26]))
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	if g <= c {
		Q = -1
		goto j
	}
	ip = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(ip, float64(0)) != 0 {
		goto Q
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	iq = *(*float64)(unsafe.Add(a, _consts[29]))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(iq)+c<<1)+4)))
	Q = ej
j:
	ax = l & 144
	bg = l << 2 & 16
	switch Q + -36 {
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
	if Q&-33 == 93 {
		goto Z
	}
k:
	di = *(*int32)(unsafe.Add(a, _consts[27]))
	if di <= c {
		k = -1
		goto l
	}
	i0 = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(i0, float64(0)) != 0 {
		goto aa
	}
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[1]))
	i1 = *(*float64)(unsafe.Add(a, _consts[29]))
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(hw+base.I32_trunc_sat_f64_u(i1)+c<<1)+4)))
	k = hx
l:
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[38])) = a6
	if k&-1024 != 55296 {
		h = k
		J = a6
		goto d
	}
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[37]))
	if hC&144 == hB {
		h = k
		J = a6
		goto d
	}
	a7 = 1
	a8 = c + a7
	if di <= a8 {
		h = k
		J = a7
		goto d
	}
	i3 = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(i3, float64(0)) != 0 {
		goto ab
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[1]))
	i4 = *(*float64)(unsafe.Add(a, _consts[29]))
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(hE+base.I32_trunc_sat_f64_u(i4)+a8<<1)+4)))
	a9 = hF
ac:
	if a9&64512 != 56320 {
		h = k
		J = a7
		goto d
	}
	dj = 2
	*(*int32)(unsafe.Add(a, _consts[38])) = dj
	h = k<<10 + a9 + -56613888
	J = dj
d:
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = J + c
	hK = m.G0
	ba = hK - 16
	m.G0 = ba
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if hL&2 != 0 {
		goto ad
	}
	hM = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = hM
ae:
	hV = 0
	dt = Fn859(m, 1, hV)
	a = m.M
	i9 = *(*float64)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ds+dt*24+base.I32_trunc_sat_f64_u(i9))+4)) = h
	du = dt
af:
	m.G0 = ba + 16
	hW = Fn781(m, du)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	e = hW
b:
	m.G0 = b + 464
	return e
Q:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	ir = *(*float64)(unsafe.Add(a, _consts[29]))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(ir)+c)+4)))
	Q = em
	goto j
m:
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	d5 = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	Fn749(m, K, b+144)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h8 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = T
	dv = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = dv + 1
	dw = Fn859(m, 6, h8)
	a = m.M
	dx = au + dw*24
	ja = *(*float64)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(dx+base.I32_trunc_sat_f64_u(ja))+4)) = dv
	bc = Fn860(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	jb = *(*float64)(unsafe.Add(a, _consts[35]))
	dy = base.I32_trunc_sat_f64_u(jb)
	av = dx + dy
	ia = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if ia != -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bc
	ic = 0
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	id = *(*int32)(unsafe.Add(a, _consts[27]))
	if id <= K {
		goto m
	}
	ie = 0
	jc = *(*float64)(unsafe.Add(a, _consts[29]))
	dz = au + base.I32_trunc_sat_f64_u(jc)
	jd = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(jd, float64(0)) != 0 {
		goto ai
	}
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(dz+K<<1)+4)))
	dA = ig
aj:
	if dA != 41 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = K + 1
	ii = Fn781(m, dw)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	e = ii
	goto b
c:
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = 4673795231257198592
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	Fn749(m, s, b+16)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	d1 = 4673885391210676224
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	Fn749(m, c, b)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = 4673874396094398464
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dY
	Fn749(m, c, b+224)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dW
	dX = 4673885391210676224
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	Fn749(m, c, b+208)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dU
	Fn749(m, ag, b+32)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dS
	dT = 4673817221489754112
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	Fn749(m, aE, b+48)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	dR = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	Fn749(m, j, b+64)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	dP = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	Fn749(m, A, b+96)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	Fn749(m, aA, b+128)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	dL = 4673775440047898624
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	Fn749(m, U, b+80)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ax != 0 {
		goto al
	}
	Fn782(m, b+448)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(iZ, float64(0)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	goto k
T:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = 4673874396094398464
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	Fn749(m, c, b+192)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = c + 1
	if l&8 == gj {
		goto ao
	}
	gk = Fn859(m, 3, 0)
	a = m.M
	gl = Fn781(m, gk)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	e = gl
	goto b
V:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = c + 1
	if l&128 == f4 {
		goto ap
	}
	aG = Fn778(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	f6 = 0
	in = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = in
	f7 = 8
	io = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	iP = *(*float64)(unsafe.Add(a, _consts[25]))
	dE = int64(*(*uint32)(unsafe.Add(a, _consts[24])))
	bQ = Fn1863(m, b+176, b+160)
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
	bR = base.I32_trunc_sat_f64_u(iP)
	if bR == 0 {
		aH = aG
		goto f
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+bR)))
	bS = base.B2i32(ga == f8)
aq:
	if bS != 0 {
		aH = aG
		goto f
	}
s:
	gb = Fn870(m, aG)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = Fn781(m, gb)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	e = gd
	goto b
S:
	T = c + 1
	if T < g {
		goto ar
	}
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	au = eB
	goto n
W:
	R = c + 1
	if g <= R {
		S = -1
		goto t
	}
	is = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(is, float64(0)) != 0 {
		goto as
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	it = *(*float64)(unsafe.Add(a, _consts[29]))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(eq+base.I32_trunc_sat_f64_u(it)+R<<1)+4)))
	S = er
t:
	bi = l << 3 & 16
	if S == 66 {
		goto at
	}
	if S != 98 {
		goto au
	}
	bj = 2
	*(*int32)(unsafe.Add(a, _consts[26])) = c + bj
	ev = Fn859(m, 4, bi|bj)
	a = m.M
	e = ev
	goto b
R:
	bh = 1
	*(*int32)(unsafe.Add(a, _consts[26])) = c + bh
	eo = Fn859(m, 4, bg|bh)
	a = m.M
	e = eo
	goto b
X:
	*(*int32)(unsafe.Add(a, _consts[26])) = c + 1
	en = Fn859(m, 4, bg)
	a = m.M
	e = en
	goto b
as:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	iu = *(*float64)(unsafe.Add(a, _consts[29]))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+base.I32_trunc_sat_f64_u(iu)+R)+4)))
	S = eu
	goto t
au:
	*(*int32)(unsafe.Add(a, _consts[26])) = R
	ex = Fn772(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = Fn781(m, ex)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	e = ez
	goto b
at:
	*(*int32)(unsafe.Add(a, _consts[26])) = c + 2
	ew = Fn859(m, 4, bi|3)
	a = m.M
	e = ew
	goto b
a:
	return 0
ar:
	aw = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto av
	}
	eC = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	d6 = *(*float64)(unsafe.Add(a, _consts[29]))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(d6)+T<<1)+4)))
	bm = eD
	f = bk
	bd = d6
aw:
	if bm != 63 {
		au = f
		goto n
	}
	t = c + 2
	eG = base.B2i32(g <= t)
	if g <= t {
		goto ax
	}
	bn = f + base.I32_trunc_sat_f64_u(bd)
	if base.F64_eq(aw, float64(0)) != 0 {
		goto ay
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bn+t<<1)+4)))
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
	if g <= t {
		s = c
		goto c
	}
	ac = f + base.I32_trunc_sat_f64_u(bd)
	bB = 0
	i = t
	B = bB
	C = bB
	z = float64(0)
aC:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto aD
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ac+i)+4)))
	ad = fI
aE:
	n = 8
	switch ad + -105 {
	case 0:
		bE = i
		d8 = z
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		goto aF
	case 4:
		bF = i
		d9 = z
		goto v
	case 10:
		ae = i
		j = n
		L = z
		goto e
	default:
	}
	if ad == 58 {
		goto aG
	}
aF:
	if base.F64_ne(z, float64(0)) != 0 {
		s = n
		goto c
	}
	if ad != 45 {
		s = n
		goto c
	}
	o = i + 1
	if g <= o {
		s = n
		goto c
	}
	if base.F64_eq(aw, float64(0)) != 0 {
		goto aH
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(ac+o<<1)+4)))
	bC = fK
aI:
	be = float64(1)
	bD = bC & 65535
	switch bD + -105 {
	case 0:
		bE = o
		d8 = be
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		s = n
		goto c
	case 4:
		bF = o
		d9 = be
		goto v
	case 10:
		ae = o
		j = n
		L = be
		goto e
	default:
	}
	if bD == 58 {
		goto aJ
	}
	s = n
	goto c
av:
	eE = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = *(*float64)(unsafe.Add(a, _consts[29]))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+base.I32_trunc_sat_f64_u(d7)+T)+4)))
	bm = eF
	f = bl
	bd = d7
	goto aw
ay:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bn+t)+4)))
	ay = eI
	goto az
aB:
	X = c + 3
	if g <= X {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if eZ <= X {
		br = -1
		goto x
	}
	iz = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(iz, float64(0)) != 0 {
		goto aK
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	iA = *(*float64)(unsafe.Add(a, _consts[29]))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(e1+base.I32_trunc_sat_f64_u(iA)+X<<1)+4)))
	Y = e2
aL:
	if Y == 61 {
		goto aM
	}
	if Y != 33 {
		goto w
	}
aM:
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = e7 + 4
	if Y == 33 {
		goto aN
	}
	bs = 2
aO:
	aA = Fn859(m, 7, bs)
	a = m.M
	aB = Fn860(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, _consts[35]))
	bt = base.I32_trunc_sat_f64_u(iC)
	Z = f + aA*24 + bt
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if e9 != -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aB
aQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aB
	fb = 0
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	fc = *(*int32)(unsafe.Add(a, _consts[27]))
	if fc <= aa {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, _consts[27]))
	if fd <= aa {
		bu = -1
		goto y
	}
	iD = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(iD, float64(0)) != 0 {
		goto aR
	}
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	iE = *(*float64)(unsafe.Add(a, _consts[29]))
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(ff+base.I32_trunc_sat_f64_u(iE)+aa<<1)+4)))
	bv = fg
aS:
	if bv != 41 {
		goto q
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = fl + 1
	e = aA
	goto b
aA:
	*(*int32)(unsafe.Add(a, _consts[26])) = c + 3
	U = Fn859(m, 7, base.B2i32(ay == 33))
	a = m.M
	az = Fn860(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, _consts[35]))
	bo = base.I32_trunc_sat_f64_u(iv)
	V = f + U*24 + bo
	eK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if eK != -1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
aU:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = az
	eM = 0
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	eN = *(*int32)(unsafe.Add(a, _consts[27]))
	if eN <= W {
		goto r
	}
	eO = *(*int32)(unsafe.Add(a, _consts[27]))
	if eO <= W {
		bp = -1
		goto z
	}
	iw = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(iw, float64(0)) != 0 {
		goto aV
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ix = *(*float64)(unsafe.Add(a, _consts[29]))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(ix)+W<<1)+4)))
	bq = eR
aW:
	if bq != 41 {
		goto r
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = eW + 1
	if ax != 0 {
		e = U
		goto b
	}
	eX = Fn781(m, U)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	e = eX
	goto b
aT:
	eL = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(f+eL*24+bo)+16)) = az
	goto aU
z:
	bq = bp
	goto aW
aV:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	iy = *(*float64)(unsafe.Add(a, _consts[29]))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(iy)+W)+4)))
	bp = eU
	goto z
w:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = fn + 2
	Fn773(m, b+432)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = 0
	aC = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = aC + 1
	il = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = im
	Fn748(m, b+448, b+112, aC)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = 0
	bw = Fn859(m, 6, fr)
	a = m.M
	bx = f + bw*24
	iG = *(*float64)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(iG))+4)) = aC
	aD = Fn860(m)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	iH = *(*float64)(unsafe.Add(a, _consts[35]))
	by = base.I32_trunc_sat_f64_u(iH)
	ab = bx + by
	ft = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ft != -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
aY:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aD
	fv = 0
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	fw = *(*int32)(unsafe.Add(a, _consts[27]))
	if fw <= A {
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, _consts[27]))
	if fx <= A {
		bz = -1
		goto A
	}
	iI = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(iI, float64(0)) != 0 {
		goto aZ
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	iJ = *(*float64)(unsafe.Add(a, _consts[29]))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(fz+base.I32_trunc_sat_f64_u(iJ)+A<<1)+4)))
	bA = fA
a0:
	if bA != 41 {
		goto p
	}
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = fF + 1
	fG = Fn781(m, bw)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	e = fG
	goto b
x:
	Y = br
	goto aL
aK:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	iB = *(*float64)(unsafe.Add(a, _consts[29]))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+base.I32_trunc_sat_f64_u(iB)+X)+4)))
	br = e5
	goto x
aN:
	bs = 3
	goto aO
aP:
	fa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fa*24+bt)+16)) = aB
	goto aQ
y:
	bv = bu
	goto aS
aR:
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	iF = *(*float64)(unsafe.Add(a, _consts[29]))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+base.I32_trunc_sat_f64_u(iF)+aa)+4)))
	bu = fj
	goto y
aX:
	fu = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fu*24+by)+16)) = aD
	goto aY
A:
	bA = bz
	goto a0
aZ:
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[1]))
	iK = *(*float64)(unsafe.Add(a, _consts[29]))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC+base.I32_trunc_sat_f64_u(iK)+A)+4)))
	bz = fD
	goto A
B:
	if aE != 0 {
		goto C
	}
	if C != 0 {
		goto C
	}
	if B == 0 {
		goto am
	}
C:
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = bK + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = (l | C) & (B ^ -1)
	af = Fn860(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = l
	iL = *(*float64)(unsafe.Add(a, _consts[35]))
	bL = base.I32_trunc_sat_f64_u(iL)
	bM = f + af*24 + bL
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fP != 9 {
		ag = af
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if aF == -1 {
		ag = af
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f+aF*24+bL)+16))
	if fQ == -1 {
		goto a1
	}
	bN = af
a2:
	ag = bN
D:
	fR = 0
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	fS = *(*int32)(unsafe.Add(a, _consts[27]))
	if fS <= ah {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, _consts[27]))
	if fT <= ah {
		bO = -1
		goto E
	}
	iM = *(*float64)(unsafe.Add(a, _consts[28]))
	if base.F64_eq(iM, float64(0)) != 0 {
		goto a3
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(a, _consts[1]))
	iN = *(*float64)(unsafe.Add(a, _consts[29]))
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(fV+base.I32_trunc_sat_f64_u(iN)+ah<<1)+4)))
	bP = fW
a4:
	if bP != 41 {
		goto o
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = f1 + 1
	f2 = Fn781(m, ag)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	e = f2
	goto b
aJ:
	bK = o
	aE = 0
	goto B
aG:
	bK = i
	aE = base.F64_eq(z, float64(0))
	goto B
aD:
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac+i<<1)+4)))
	ad = fJ
	goto aE
e:
	if j&(B|C) != 0 {
		goto an
	}
	bG = base.F64_ne(L, float64(0))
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
	bJ = ae + 1
	if bJ < g {
		i = bJ
		B = bH | B
		C = bI | C
		z = L
		goto aC
	}
	s = j
	goto c
v:
	ae = bF
	j = 4
	L = d9
	goto e
u:
	ae = bE
	j = 2
	L = d8
	goto e
aH:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ac+o)+4)))
	bC = fL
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
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	iO = *(*float64)(unsafe.Add(a, _consts[29]))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(iO)+ah)+4)))
	bO = fZ
	goto E
f:
	gh = Fn781(m, aH)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	e = gh
	goto b
ap:
	gf = Fn774(m)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aH = gf
	goto f
ao:
	gn = 0
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	bT = b + 448
	bU = (d + 1) << 3
	aI = *(*int32)(unsafe.Add(a, _consts[32]))
	if bU <= aI {
		goto a9
	}
	if aI != 0 {
		goto ba
	}
	N = float64(4096)
bb:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bV = base.I32_trunc_sat_f64_s(N)
bc:
	p = bV
bd:
	if p < bU {
		p = p << 1
		goto bd
	}
	if uint32(p) < 8193 {
		goto be
	}
	gq = Fn1760(m, p, 0)
	a = m.M
	D = gq
g:
	bX = 2147483647
	if uint32(D) < uint32(bX) {
		goto bf
	}
	aK = bX
bg:
	ea = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(ea, float64(0)) != 0 {
		goto G
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[31]))
	bY = gz << 3
	if bY == gy {
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, bZ+aK, bZ+base.I32_trunc_sat_f64_u(ea), bY)
G:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	gA = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(aK)
	*(*int32)(unsafe.Add(a, _consts[32])) = p
a9:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = dF
	*(*int64)(unsafe.Add(a, uint32(bT))) = dF
	gB = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	gC = *(*int32)(unsafe.Add(a, _consts[31]))
	iQ = *(*float64)(unsafe.Add(a, _consts[33]))
	b0 = gC<<3 + base.I32_trunc_sat_f64_u(iQ)
	b1 = 2147483647
	if uint32(b0) < uint32(b1) {
		goto bh
	}
	b2 = b1
bi:
	*(*int64)(unsafe.Add(a, uint32(E+b2))) = 42949672970
	gD = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = b3 + 1
	b4 = b + 448
	b5 = (b3 + 2) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	if b5 <= aL {
		goto bj
	}
	if aL != 0 {
		goto bk
	}
	O = float64(4096)
bl:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto H
	}
	b6 = base.I32_trunc_sat_f64_s(O)
bm:
	q = b6
bn:
	if q < b5 {
		q = q << 1
		goto bn
	}
	if uint32(q) < 8193 {
		goto bo
	}
	gF = Fn1760(m, q, 0)
	a = m.M
	F = gF
h:
	b8 = 2147483647
	if uint32(F) < uint32(b8) {
		goto bp
	}
	aN = b8
bq:
	eb = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(eb, float64(0)) != 0 {
		goto I
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[31]))
	b9 = gO << 3
	if b9 == gN {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ca+aN, ca+base.I32_trunc_sat_f64_u(eb), b9)
I:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	gP = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[32])) = q
bj:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(b4))) = dG
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[31]))
	iR = *(*float64)(unsafe.Add(a, _consts[33]))
	cb = gR<<3 + base.I32_trunc_sat_f64_u(iR)
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto br
	}
	cd = cc
bs:
	*(*int64)(unsafe.Add(a, uint32(E+cd))) = 55834574861
	gS = 0
	ce = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ce + 1
	cf = b + 448
	cg = (ce + 2) << 3
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	if cg <= aO {
		goto bt
	}
	if aO != 0 {
		goto bu
	}
	P = float64(4096)
bv:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto J
	}
	ch = base.I32_trunc_sat_f64_s(P)
bw:
	r = ch
bx:
	if r < cg {
		r = r << 1
		goto bx
	}
	if uint32(r) < 8193 {
		goto by
	}
	gU = Fn1760(m, r, 0)
	a = m.M
	G = gU
i:
	cj = 2147483647
	if uint32(G) < uint32(cj) {
		goto bz
	}
	aQ = cj
bA:
	ec = *(*float64)(unsafe.Add(a, _consts[33]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto K
	}
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[31]))
	ck = g3 << 3
	if ck == g2 {
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cl+aQ, cl+base.I32_trunc_sat_f64_u(ec), ck)
K:
	*(*int64)(unsafe.Add(a, _consts[34])) = 195
	g4 = 0
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(aQ)
	*(*int32)(unsafe.Add(a, _consts[32])) = r
bt:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(cf))) = dH
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[31]))
	iS = *(*float64)(unsafe.Add(a, _consts[33]))
	cm = g6<<3 + base.I32_trunc_sat_f64_u(iS)
	cn = 2147483647
	if uint32(cm) < uint32(cn) {
		goto bB
	}
	co = cn
bC:
	*(*int64)(unsafe.Add(a, uint32(E+co))) = 35360465756200
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = g8 + 1
	cp = 3 + d
	g9 = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	iT = *(*float64)(unsafe.Add(a, _consts[33]))
	aS = base.I32_trunc_sat_f64_u(iT)
	cq = aR + aS
	x = d + 1
bD:
	aT = x << 3
	cr = cq + aT
	ha = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if x <= d {
		aU = aT
		goto L
	}
	H = aT
	ct = x + -1
bE:
	cu = cq + H
	cv = *(*int32)(unsafe.Add(a, uint32(cu+-8)))
	if cv <= cs {
		aU = H
		goto L
	}
	cw = aS + H
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto bF
	}
	cy = cx
bG:
	cz = aR + cy
	hb = *(*int32)(unsafe.Add(a, uint32(cu+-4)))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(cz))) = cv
	cA = H + -8
	cB = ct + -1
	if d <= cB {
		H = cA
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
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(cF))) = cs
	cG = x + 1
	if cG < x {
		goto bJ
	}
	aV = cG
bK:
	if aV < cp {
		x = aV
		goto bD
	}
	hc = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	iU = *(*float64)(unsafe.Add(a, _consts[33]))
	am = base.I32_trunc_sat_f64_u(iU)
	cH = al + am
	an = al + (am + d<<3)
	y = d
	cI = d
bL:
	aW = y << 3
	aX = *(*int32)(unsafe.Add(a, uint32(an+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if y <= d {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cH+aW+-4)))
	if cK+1 < cJ {
		goto M
	}
	if aX <= cK {
		I = y
		goto N
	}
	cL = aW + -8
	hd = *(*int32)(unsafe.Add(a, uint32(cH+cL)))
	cM = cL + am
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bM
	}
	cO = cN
bN:
	cP = al + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cP))) = hd
	I = y
N:
	cU = cI + 1
	if cU < cp {
		an = an + 8
		y = I
		cI = cU
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = I
	aY = I - d
	aZ = 1114111
	he = 0
	hf = m.G0
	ao = hf - 16
	m.G0 = ao
	a0 = *(*int32)(unsafe.Add(a, _consts[31]))
	if aY < 1 {
		ar = he
		a4 = a0
		goto O
	}
	hg = 0
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	iV = *(*float64)(unsafe.Add(a, _consts[33]))
	ap = cV + d<<3
	a1 = d + 1
	a2 = hg
	cW = a0
	bf = iV
bO:
	cX = base.I32_trunc_sat_f64_u(bf)
	cY = *(*int32)(unsafe.Add(a, uint32(ap+cX)))
	if cY <= a2 {
		aq = cW
		ee = bf
		c5 = cX
		goto bP
	}
	Fn861(m, ao, 1)
	a = m.M
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[31]))
	ed = *(*float64)(unsafe.Add(a, _consts[33]))
	cZ = base.I32_trunc_sat_f64_u(ed)
	c0 = hi<<3 + cZ
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto bQ
	}
	c2 = c1
bR:
	c3 = cV + c2
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = a2
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[31]))
	c4 = hk + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = c4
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
	Fn861(m, ao, 1)
	a = m.M
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[1]))
	hn = *(*int32)(unsafe.Add(a, _consts[31]))
	iW = *(*float64)(unsafe.Add(a, _consts[33]))
	c7 = hn<<3 + base.I32_trunc_sat_f64_u(iW)
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto bT
	}
	c9 = c8
bU:
	da = hm + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(da))) = ar
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[31]))
	db = hp + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = db
	dc = db
bS:
	m.G0 = ao + 16
	a5 = dc - a0
	dd = a5 << 3
	if dd == 0 {
		goto bV
	}
	iX = *(*float64)(unsafe.Add(a, _consts[33]))
	de = E + base.I32_trunc_sat_f64_u(iX)
	df = 3
	base.MemoryCopy(m, de+d<<(uint(df)%32), de+(aY+d)<<(uint(df)%32), dd)
bV:
	hq = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = a5 + d
	dg = Fn859(m, 2, hq)
	a = m.M
	iY = *(*float64)(unsafe.Add(a, _consts[35]))
	dh = E + dg*24 + base.I32_trunc_sat_f64_u(iY)
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = d
	hr = Fn781(m, dg)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	e = hr
	goto b
F:
	gp = Fn1747(m, N)
	a = m.M
	bV = gp
	goto bc
ba:
	N = base.F64_convert_i32_s(aI)
	goto bb
be:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[36]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[3]))))
	aJ = bW * 12
	u = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	gr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	if uint32(gr) <= uint32(u) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4]))) = u + ai
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[6]))
	gu = 254
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(u)>>4)))) = uint8(gu)
	if ai == gs {
		D = u
		goto g
	}
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gw+u, gv, ai)
	D = u
	goto g
bW:
	gx = Fn1760(m, ai, 0)
	a = m.M
	D = gx
	goto g
bf:
	aK = D
	goto bg
bh:
	b2 = b0
	goto bi
H:
	gE = Fn1747(m, O)
	a = m.M
	b6 = gE
	goto bm
bk:
	O = base.F64_convert_i32_s(aL)
	goto bl
bo:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[36]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[3]))))
	aM = b7 * 12
	v = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	if uint32(gG) <= uint32(v) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4]))) = v + aj
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[6]))
	gJ = 254
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(v)>>4)))) = uint8(gJ)
	if aj == gH {
		F = v
		goto h
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gL+v, gK, aj)
	F = v
	goto h
bX:
	gM = Fn1760(m, aj, 0)
	a = m.M
	F = gM
	goto h
bp:
	aN = F
	goto bq
br:
	cd = cb
	goto bs
J:
	gT = Fn1747(m, P)
	a = m.M
	ch = gT
	goto bw
bu:
	P = base.F64_convert_i32_s(aO)
	goto bv
by:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[36]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[3]))))
	aP = ci * 12
	w = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	gV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	if uint32(gV) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4]))) = w + ak
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[6]))
	gY = 254
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(w)>>4)))) = uint8(gY)
	if ak == gW {
		G = w
		goto i
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g0+w, gZ, ak)
	G = w
	goto i
bY:
	g1 = Fn1760(m, ak, 0)
	a = m.M
	G = g1
	goto i
bz:
	aQ = G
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
	I = y + 1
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
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[1]))
	i2 = *(*float64)(unsafe.Add(a, _consts[29]))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz+base.I32_trunc_sat_f64_u(i2)+c)+4)))
	k = hA
	goto l
ab:
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[1]))
	i5 = *(*float64)(unsafe.Add(a, _consts[29]))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+base.I32_trunc_sat_f64_u(i5)+a8)+4)))
	a9 = hI
	goto ac
ad:
	hN = 0
	as = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn861(m, ba, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	hO = *(*int32)(unsafe.Add(a, _consts[31]))
	i6 = *(*float64)(unsafe.Add(a, _consts[33]))
	dk = hO<<3 + base.I32_trunc_sat_f64_u(i6)
	dl = 2147483647
	if uint32(dk) < uint32(dl) {
		goto b1
	}
	dm = dl
b2:
	dn = at + dm
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(dn))) = h
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[31]))
	bb = 1
	*(*int32)(unsafe.Add(a, _consts[31])) = hQ + bb
	hR = *(*int32)(unsafe.Add(a, _consts[37]))
	do = Fn753(m, as, bb, base.B2i32(hR&144 == hP))
	a = m.M
	if bb < do {
		goto P
	}
	i7 = *(*float64)(unsafe.Add(a, _consts[33]))
	dp = at + base.I32_trunc_sat_f64_u(i7) + as<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if hS != h {
		goto P
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if hT == h {
		goto b3
	}
P:
	hU = 0
	dq = Fn859(m, 2, hU)
	a = m.M
	i8 = *(*float64)(unsafe.Add(a, _consts[35]))
	dr = at + dq*24 + base.I32_trunc_sat_f64_u(i8)
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = as
	du = dq
	goto af
b1:
	dm = dk
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[31])) = as
	ds = at
	goto ae
ag:
	ib = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(au+ib*24+dy)+16)) = bc
	goto ah
ai:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(dz+K)+4)))
	dA = ih
	goto aj
}
func Fn838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, a8, a9, c9, ba, bb, da, db, dc, dd, de, df, bc, dg, dh, di int64
	var w, dj, dk, x, bd, be, dl, dm, ar, dn, bf, y, bg, do, dp, dq int64
	var dr, bh, z, bi, ds, dt, bj, du, dv, dw, bk, dx, dy, dz, dA, as int64
	var bl, ad, bm, V, bn, bo, bp, A, bq, br, dB, dC, dD, bs, dE, dF int64
	var bt, bu, ae, bv, W, bw, bx, by, B, bz, bA, dG, dH, dI, bB, dJ int64
	var dK, bC, bD, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, C, dV, dW int64
	var dX, dY, dZ, d0, bE, d1, d2, bF, D, bG, bH, bI, bJ, bK, bL, E int64
	var bM, bN, bO, bP, bQ, bR, d3, d4, bS, at, F, bT, d5, d6, d7, d8 int64
	var d9, bU, ea, eb, bV, bW, ec, ed, ee, ef, eg, eh, ei, ej, bX, ek int64
	var el, b, bY, bZ, au, af, em, en, eo, ep, c, eq, b0, ag, b1, er int32
	var av, es, et, b2, g, b3, eu, ev, aw, b4, s, f, ax, ay, k, h int32
	var b5, ew, ex, b6, ey, ez, eA, eB, b7, az, eC, eD, eE, ah, eF, eG int32
	var e, b8, aA, eH, eI, eJ, eK, eL, eM, b9, ca, j, eN, eO, eP, cb int32
	var eQ, cc, cd, eR, ce, cf, cg, ch, ci, cj, ck, d, eS, eT, l, cl int32
	var aB, eU, eV, eW, eX, eY, eZ, e0, n, cm, aC, e1, e2, e3, e4, e5 int32
	var ai, cn, aj, e6, N, t, aD, e7, e8, e9, co, fa, G, o, cp, aE int32
	var fb, fc, fd, fe, p, cq, aF, ff, fg, fh, fi, O, aG, cr, cs, ct int32
	var cu, H, cv, cw, cx, fj, cy, X, I, cz, P, fk, fl, fm, cA, fn int32
	var cB, cC, cD, cE, ak, cF, fo, al, cG, aH, fp, cH, cI, Q, am, aI int32
	var aJ, aK, cJ, cK, fq, fr, aL, cL, fs int32
	var ft, fu, fv, i, cM, cN, cO, cP, aM, fw, R, cQ, fx, an, cR, aN float64
	var cS, aO, J, cT, aP, cU, aQ, K, fy, fz, cV, cW, cX, u, Y, cY float64
	var S, fA, fB, aR, fC, fD, aS, aT, Z, aU, aV, v, aa, cZ, c0, T float64
	var q, c1, aW, c2, c3, aX, L, aY, ab, ao, ap, ac, c4, aZ, U, a0 float64
	var c5, aq, a1, c6, c7, a2, a3, a4, a5, c8, a6, a7 float64
	_, _, _ = es, eF, eK
	r = 0
	el = m.G0
	b = el - 1056
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[3]))))
	au = bY * 12
	af = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	em = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	if uint32(em) <= uint32(af) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4]))) = af + bZ
	en = *(*int32)(unsafe.Add(a, _consts[6]))
	eo = 72
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(af)>>4)))) = uint8(eo)
	c = af
I:
	eq = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = b0 + c
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	b1 = c + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, b0+b1, int32(0), int32(32))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(c)
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a9
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c9
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ba
	bb = a9 & 4294967295
	if bb == ba {
		aw = 0
		goto J
	}
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = db
	Fn469(m, b+992, b+640)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dd
	av = b + 624
	es = 0
	et = m.G0
	b2 = 48
	g = et - b2
	m.G0 = g
	ft = *(*float64)(unsafe.Add(a, uint32(av)))
	de = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = de
	df = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = df
	b3 = base.I32_trunc_sat_f64_u(ft)
	Fn1834(m, b3, 4, g+16)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, _consts[7]))
	ev = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(eu - ev)
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bc
	dg = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = dg
	Fn1834(m, b3, 5, g)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, _consts[40])) = dh
	di = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, _consts[41])) = di
	m.G0 = g + b2
	fu = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aw = base.I32_trunc_sat_f64_u(fu)
J:
	b4 = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	f = s + c
	ax = s + aw
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ay = s + base.I32_trunc_sat_f64_u(fv)
	i = float64(0)
	k = b4
	h = b4
n:
	if bb != 72 {
		goto K
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if b5 <= h {
		goto o
	}
	if uint32(b5) <= uint32(h) {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(ew) <= uint32(h) {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	w = *(*int64)(unsafe.Add(a, uint32(s+ex+h<<3)))
	if w == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(w) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
q:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d4
	O = h + 1
r:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bS
	at = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = at
	if base.I32_wrap_i64(at) != 1 {
		goto M
	}
	aG = 4
	q = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_ne(q, q) != 0 {
		H = aG
		goto c
	}
	if base.F64_ne(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	if k == 3 {
		H = aG
		goto c
	}
	cr = 4
	if k == cr {
		goto O
	}
	cs = 2
P:
	H = cs
c:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	c1 = float64(0)
	if base.F64_eq(q, c1) != 0 {
		goto Q
	}
	aW = c1
R:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aW
	if base.F64_ne(q, float64(0)) != 0 {
		L = aW
		goto S
	}
	c2 = float64(1)
	c3 = float64(0)
	if base.F64_lt(base.F64_div(c2, q), c3) != 0 {
		goto T
	}
	aX = c3
U:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aX
	L = aX
S:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cx = base.I32_trunc_sat_f64_s(L)
V:
	if cx|base.B2i32(1 < H) != 0 {
		k = H
		h = O
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if fj != 0 {
		goto W
	}
	Q = 0
	a6 = i
	a7 = q
X:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = am + c
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aJ) <= uint32(Q) {
		aL = am
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(aK) <= uint32(Q) {
		aL = am
		goto A
	}
	if uint32(aJ) < uint32(aK) {
		goto Y
	}
	cJ = aK
Z:
	cK = (cJ - Q) << 3
	if cK == 0 {
		goto aa
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	base.MemoryFill(m, am+fq+Q<<3, int32(0), cK)
aa:
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = fr
A:
	*(*int32)(unsafe.Add(a, uint32(aL+c))) = Q
	cL = 1
	if base.F64_eq(a7, float64(0)) != 0 {
		i = a6
		k = cL
		h = O
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a7
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	ek = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = ek
	Fn1842(m, b+1040, c, b)
	a = m.M
	i = a6
	k = cL
	h = O
	goto n
H:
	ep = Fn1760(m, bZ, 72)
	a = m.M
	c = ep
	goto I
a:
	return
M:
	Fn1758(m, 42, 30312)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bR
	goto q
o:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dn != 0 {
		goto ab
	}
	if aw == 0 {
		goto ac
	}
ab:
	eF = 0
	eG = m.G0
	e = eG - 16
	m.G0 = e
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	fw = *(*float64)(unsafe.Add(a, _consts[41]))
	aA = b8 + base.I32_trunc_sat_f64_u(fw)
	eH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(eH) < 5 {
		goto ad
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if 4 < uint32(eI) {
		goto ae
	}
ad:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(e))) = bf
g:
	eK = 0
	do = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[40])) = do
	dp = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[41])) = dp
	m.G0 = e + 16
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dr
	Fn839(m, b+1040, b+576)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
ac:
	switch k {
	case 0:
		goto af
	default:
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	}
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	R = base.F64_add(base.F64_convert_i32_u(eM), float64(-1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto B
	}
	j = base.I32_trunc_sat_f64_s(R)
aj:
	cQ = float64(0)
	if base.F64_eq(i, cQ) != 0 {
		N = j
		Z = cQ
		goto h
	}
	if j < 0 {
		an = float64(0)
		goto ak
	}
	if j == 2147483647 {
		goto al
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eN) <= uint32(j) {
		goto am
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(j) < uint32(eO) {
		goto an
	}
am:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bh
i:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dt
ao:
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	an = fx
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = i
	cR = float64(0)
	cc = base.F64_gt(i, cR)
	if cc != 0 {
		goto ap
	}
	aN = cR
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aN
	if cc == 0 {
		J = aN
		goto ar
	}
	cS = float64(0)
	if base.F64_gt(an, cS) != 0 {
		goto as
	}
	aO = cS
at:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aO
	J = aO
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	cT = float64(0)
	cd = base.F64_lt(i, cT)
	if cd != 0 {
		goto au
	}
	aP = cT
av:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aP
	if cd == 0 {
		K = aP
		goto aw
	}
	cU = float64(0)
	if base.F64_lt(an, cU) != 0 {
		goto ax
	}
	aQ = cU
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aQ
	K = aQ
aw:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bk != 1 {
		goto az
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cV = fy
aA:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto C
	}
	cg = base.I32_trunc_sat_f64_s(J)
aB:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto D
	}
	cj = base.I32_trunc_sat_f64_s(K)
aC:
	if cg|base.F64_gt(base.F64_abs(cV), float64(1))|cj == 0 {
		goto aD
	}
	if base.F64_gt(i, float64(0)) == 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
b:
	m.G0 = b + 1056
	return
K:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dk
	Fn613(m, b+944, b+608)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ez) < 3 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(eA) <= 2 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	x = *(*int64)(unsafe.Add(a, uint32(s+eB)+16))
	if x == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(x) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = x
t:
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(be+-1) {
		goto aG
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		O = h
		goto r
	}
	goto o
L:
	if w&4398046511104 != 0 {
		b6 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto q
s:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bd
	goto t
aF:
	if x&4398046511104 != 0 {
		b7 = b + 912
		*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto t
aG:
	if be == 0 {
		O = h
		goto r
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dm
	az = b + 592
	ar = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if ar != 1 {
		goto aH
	}
	cO = *(*float64)(unsafe.Add(a, uint32(az)))
	cP = float64(0)
	ah = base.F64_gt(cO, cP) | base.F64_lt(cO, cP)
u:
	if ah == 0 {
		O = h
		goto r
	}
	goto o
aH:
	aM = *(*float64)(unsafe.Add(a, uint32(az)))
	if ar&-129 == 67 {
		eC = 0
		eD = *(*int32)(unsafe.Add(a, _consts[1]))
		eE = *(*int32)(unsafe.Add(a, uint32(eD+base.I32_trunc_sat_f64_u(aM))))
		ah = base.B2i32(eE != eC)
		goto u
	}
	if ar == 4 {
		ah = base.F64_ne(aM, float64(0))
		goto u
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto u
ae:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	y = *(*int64)(unsafe.Add(a, uint32(b8+eJ)+32))
	if y == 0 {
		bg = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bg
		*(*int64)(unsafe.Add(a, uint32(e))) = bg
		goto g
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = y
		goto g
	}
	if y&4398046511104 != 0 {
		Fn1739(m, e, y)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
ai:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	goto b
B:
	if base.F64_lt(R, float64(0)) != 0 {
		goto aI
	}
	b9 = 2147483647
aJ:
	if base.F64_ne(R, R) != 0 {
		goto aK
	}
	ca = b9
aL:
	j = ca
	goto aj
aI:
	b9 = -2147483648
	goto aJ
aK:
	ca = 0
	goto aL
h:
	if 0 <= N {
		goto aM
	}
	T = Z
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = T
	goto b
al:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(j)
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bj
	du = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	dw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dw
	Fn789(m, b+1008, b+560, b+544)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto ao
an:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int64)(unsafe.Add(a, uint32(s+eP+j<<3)))
	if z == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bi
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bi
		goto i
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
		goto i
	}
	if z&4398046511104 != 0 {
		cb = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto i
ap:
	aN = float64(1)
	goto aq
as:
	aO = float64(1)
	goto at
au:
	aP = float64(1)
	goto av
ax:
	aQ = float64(1)
	goto ay
az:
	if base.I32_wrap_i64(bk) != 1 {
		goto aN
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dy
aO:
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cV = fz
	goto aA
aN:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	Fn477(m, b+1040, b+528)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto aO
C:
	if base.F64_lt(J, float64(0)) != 0 {
		goto aP
	}
	ce = 2147483647
aQ:
	if base.F64_ne(J, J) != 0 {
		goto aR
	}
	cf = ce
aS:
	cg = cf
	goto aB
aP:
	ce = -2147483648
	goto aQ
aR:
	cf = 0
	goto aS
D:
	if base.F64_lt(K, float64(0)) != 0 {
		goto aT
	}
	ch = 2147483647
aU:
	if base.F64_ne(K, K) != 0 {
		goto aV
	}
	ci = ch
aW:
	cj = ci
	goto aC
aT:
	ch = -2147483648
	goto aU
aV:
	ci = 0
	goto aW
aD:
	ck = -2147483648
	if j == ck {
		goto aX
	}
	d = j + -1
aY:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = i
	cW = base.F64_mul(i, float64(8.98846567431158e+307))
	cX = base.F64_mul(an, float64(0.5))
	u = base.F64_add(cW, cX)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	Y = base.F64_add(u, u)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = Y
	cY = base.F64_sub(cX, base.F64_sub(u, cW))
	S = base.F64_add(cY, cY)
	if base.F64_ne(base.F64_abs(Y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	if base.F64_gt(u, float64(0)) == 0 {
		goto a0
	}
	bl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bl
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	bm = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn1028(m, b+1040, b+224, b+208)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, fA) != 0 {
		goto j
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	bn = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	bo = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn1028(m, b+1040, b+192, b+176)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, base.F64_neg(fB)) != 0 {
		goto j
	}
	if d < 0 {
		goto j
	}
	aR = base.F64_convert_i32_u(d)
	if base.F64_ne(aR, aR) != 0 {
		goto a1
	}
	l = b + 976
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cl + c
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(eU) <= uint32(d) {
		goto a2
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(d) < uint32(eV) {
		goto a3
	}
a2:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(l))) = bp
e:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	dE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dF
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	eY = Fn1861(m, b+128, b+112)
	a = m.M
	if eY != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405311
	goto b
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aX:
	d = ck
	goto aY
aZ:
	if base.F64_ne(S, float64(0)) != 0 {
		goto a4
	}
	N = d
	Z = Y
	goto h
a0:
	bu = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	bv = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	Fn1028(m, b+1040, b+352, b+336)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, base.F64_neg(fC)) != 0 {
		goto k
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = W
	bw = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	bx = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn1028(m, b+1040, b+320, b+304)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, fD) != 0 {
		goto k
	}
	if d < 0 {
		goto k
	}
	aS = base.F64_convert_i32_u(d)
	if base.F64_ne(aS, aS) != 0 {
		goto a5
	}
	n = b + 976
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = cm + c
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(e1) <= uint32(d) {
		goto a6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(d) < uint32(e2) {
		goto a7
	}
a6:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(n))) = by
f:
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	e5 = Fn1861(m, b+256, b+240)
	a = m.M
	if e5 != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370497
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aR
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = br
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	dD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	Fn789(m, b+976, b+160, b+144)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto e
a3:
	eW = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	A = *(*int64)(unsafe.Add(a, uint32(cl+eW+d<<3)))
	if A == 0 {
		bq = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bq
		*(*int64)(unsafe.Add(a, uint32(l))) = bq
		goto e
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = A
		goto e
	}
	if A&4398046511104 != 0 {
		Fn1739(m, l, A)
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
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aS
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	dI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dI
	Fn789(m, b+976, b+288, b+272)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto f
a7:
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	B = *(*int64)(unsafe.Add(a, uint32(cm+e3+d<<3)))
	if B == 0 {
		bz = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bz
		*(*int64)(unsafe.Add(a, uint32(n))) = bz
		goto f
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = B
		goto f
	}
	if B&4398046511104 != 0 {
		Fn1739(m, n, B)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto f
a4:
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = S
	ai = d + 1
	aT = base.F64_convert_i32_s(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aT
	if -2 < d {
		aj = ai
		goto a8
	}
	if base.F64_gt(aT, float64(0)) != 0 {
		goto a9
	}
	cn = 0
ba:
	aj = cn
a8:
	if 2147483646 < uint32(aj) {
		goto E
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(aj)) != 0 {
		goto E
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	Fn1834(m, c, aj, b+464)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dO
	N = ai
	Z = Y
	goto h
a9:
	cn = -1
	goto ba
E:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dU
	Fn794(m, b+976, b+512, b+496, b+480)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	N = ai
	Z = Y
	goto h
aM:
	t = N
	aD = s + N<<3
	aU = Z
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(t)
	if 2147483646 < uint32(t) {
		goto bc
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e7) <= uint32(t) {
		goto v
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e8) <= uint32(t) {
		goto v
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int64)(unsafe.Add(a, uint32(aD+e9)))
	if C == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(C) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
w:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d2
be:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aV
	G = t + -1
	v = base.F64_add(aU, aV)
	aa = base.F64_sub(aV, base.F64_sub(v, aU))
	if t == 0 {
		goto bf
	}
	if base.F64_eq(aa, float64(0)) != 0 {
		t = G
		aD = aD + -8
		aU = v
		goto bb
	}
bf:
	if t+0 < 1 {
		T = v
		goto d
	}
	if base.F64_lt(aa, float64(0)) == 0 {
		goto bg
	}
	o = b + 1040
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = cp + c
	fb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(fb) <= uint32(G) {
		goto bh
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(G) < uint32(fc) {
		goto bi
	}
bh:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(o))) = bF
l:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bH
	fe = Fn1861(m, b+416, b+400)
	a = m.M
	if fe == -1 {
		goto bj
	}
bg:
	if base.F64_gt(aa, float64(0)) == 0 {
		T = v
		goto d
	}
	p = b + 1040
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = cq + c
	ff = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(ff) <= uint32(G) {
		goto bk
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(G) < uint32(fg) {
		goto bl
	}
bk:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(p))) = bL
m:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bO
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	fi = Fn1861(m, b+384, b+368)
	a = m.M
	if fi != 1 {
		T = v
		goto d
	}
bj:
	cZ = base.F64_add(aa, aa)
	c0 = base.F64_add(v, cZ)
	if base.F64_ne(cZ, base.F64_sub(c0, v)) != 0 {
		T = v
		goto d
	}
	T = c0
	goto d
v:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bE
	goto w
bc:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	Fn789(m, b+1040, b+448, b+432)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d0
	goto be
bd:
	if C&4398046511104 != 0 {
		co = b + 1040
		*(*int64)(unsafe.Add(a, uint32(co)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(co))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto w
bi:
	fd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cp+fd+G<<3)))
	if D == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bG
		*(*int64)(unsafe.Add(a, uint32(o))) = bG
		goto l
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto l
	}
	if D&4398046511104 != 0 {
		Fn1739(m, o, D)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto l
bl:
	fh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cq+fh+G<<3)))
	if E == 0 {
		bM = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bM
		*(*int64)(unsafe.Add(a, uint32(p))) = bM
		goto m
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto m
	}
	if E&4398046511104 != 0 {
		Fn1739(m, p, E)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
N:
	if base.F64_eq(q, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bm
	}
	H = k
	goto c
O:
	cs = cr
	goto P
bm:
	if k == 2 {
		H = aG
		goto c
	}
	ct = 4
	if k == ct {
		goto bn
	}
	cu = 3
bo:
	H = cu
	goto c
bn:
	cu = ct
	goto bo
Q:
	aW = float64(1)
	goto R
T:
	aX = c2
	goto U
z:
	if base.F64_lt(L, float64(0)) != 0 {
		goto bp
	}
	cv = 2147483647
bq:
	if base.F64_ne(L, L) != 0 {
		goto br
	}
	cw = cv
bs:
	cx = cw
	goto V
bp:
	cv = -2147483648
	goto bq
br:
	cw = 0
	goto bs
W:
	cy = 0
	X = cy
	aY = i
	I = cy
	ab = q
	ao = float64(0)
bt:
	if -1 < X {
		P = X
		goto bu
	}
	if base.F64_gt(ao, float64(0)) != 0 {
		goto bv
	}
	cz = 0
bw:
	P = cz
bu:
	if 2147483646 < uint32(P) {
		goto F
	}
	if base.F64_ne(ao, base.F64_convert_i32_u(P)) != 0 {
		goto F
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(fk) <= uint32(P) {
		goto x
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(fl) <= uint32(P) {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int64)(unsafe.Add(a, uint32(s+fm+P<<3)))
	if F == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(F) {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
y:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eb
by:
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bV
	ap = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ac = base.F64_add(ab, ap)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ac
	c4 = base.F64_abs(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c4
	cB = base.F64_lt(c4, base.F64_abs(ap))
	if cB != 0 {
		goto bz
	}
	aZ = ab
bA:
	if cB != 0 {
		goto bB
	}
	U = ap
bC:
	if base.F64_eq(base.F64_abs(ac), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bD
	}
	a2 = aY
	a3 = ac
	a4 = base.F64_sub(U, base.F64_sub(ac, aZ))
bE:
	if base.F64_eq(a4, float64(0)) != 0 {
		al = I
		goto bF
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = a4
	a5 = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a5
	cD = I + 1
	if -1 < I {
		ak = I
		goto bG
	}
	if base.F64_gt(a5, float64(0)) != 0 {
		goto bH
	}
	cE = 0
bI:
	ak = cE
bG:
	if cD < I {
		goto bJ
	}
	cF = cD
bK:
	if 2147483646 < uint32(ak) {
		goto G
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(ak)) != 0 {
		goto G
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	Fn1834(m, c, ak, b+16)
	a = m.M
bL:
	al = cF
bF:
	cG = X + 1
	if cG < X {
		goto bM
	}
	aH = cG
bN:
	c8 = base.F64_convert_i32_s(aH)
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c8, base.F64_convert_i32_u(fp)) != 0 {
		X = aH
		aY = a2
		I = al
		ab = a3
		ao = c8
		goto bt
	}
	cH = 0
	if cH < al {
		goto bO
	}
	cI = cH
bP:
	Q = cI
	a6 = a2
	a7 = a3
	goto X
bv:
	cz = -1
	goto bw
x:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bU
	goto y
F:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ao
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bT
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	Fn789(m, b+1040, b+96, b+80)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d9
	goto by
bx:
	if F&4398046511104 != 0 {
		cA = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto y
bz:
	aZ = ap
	goto bA
bB:
	U = ab
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bQ
	}
	a0 = float64(1)
bR:
	c5 = base.F64_mul(a0, float64(-8.98846567431158e+307))
	aq = base.F64_add(c5, base.F64_add(c5, aZ))
	cC = base.F64_lt(base.F64_abs(aq), base.F64_abs(U))
	if cC != 0 {
		goto bS
	}
	a1 = U
bT:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = a1
	c6 = base.F64_add(U, aq)
	if cC != 0 {
		goto bU
	}
	c7 = aq
bV:
	a2 = base.F64_add(aY, a0)
	a3 = c6
	a4 = base.F64_sub(a1, base.F64_sub(c6, c7))
	goto bE
bQ:
	a0 = float64(-1)
	goto bR
bS:
	a1 = aq
	goto bT
bU:
	c7 = U
	goto bV
bH:
	cE = -1
	goto bI
bJ:
	cF = 2147483647
	goto bK
G:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	Fn794(m, b+1040, b+64, b+48, b+32)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto bL
bM:
	aH = 2147483647
	goto bN
bO:
	cI = al
	goto bP
Y:
	cJ = aJ
	goto Z
}
func Fn860(m *base.Module) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = T + 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bu = *(*float64)(unsafe.Add(a, _consts[44]))
	c = base.I32_trunc_sat_f64_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(T)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	bn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	U = b + 176
	Fn1842(m, U, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn1842(m, U, c, b+64)
	a = m.M
	e = Fn859(m, 9, aD)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	aF = *(*int32)(unsafe.Add(a, _consts[27]))
	if aF <= V {
		goto c
	}
	i = V
n:
	aG = 0
	bv = *(*float64)(unsafe.Add(a, _consts[29]))
	k = d + base.I32_trunc_sat_f64_u(bv)
	aB = *(*float64)(unsafe.Add(a, _consts[28]))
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
	A = Fn783(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, _consts[35]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[26]))
	aN = *(*int32)(unsafe.Add(a, _consts[27]))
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
	J = Fn859(m, 8, aV)
	a = m.M
	af = d + J*24
	bx = *(*float64)(unsafe.Add(a, _consts[35]))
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
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	aZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if aZ <= ah {
		goto h
	}
	q = ah
	ai = 0
y:
	a0 = 0
	by = *(*float64)(unsafe.Add(a, _consts[29]))
	aj = d + base.I32_trunc_sat_f64_u(by)
	bz = *(*float64)(unsafe.Add(a, _consts[28]))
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
	*(*int32)(unsafe.Add(a, _consts[26])) = q + 1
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
	Fn1834(m, c, r, b)
	a = m.M
C:
	a6 = 0
	s = Fn859(m, 9, a6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[26]))
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a7 <= am {
		goto b
	}
	L = am
D:
	a8 = 0
	bA = *(*float64)(unsafe.Add(a, _consts[29]))
	an = d + base.I32_trunc_sat_f64_u(bA)
	bB = *(*float64)(unsafe.Add(a, _consts[28]))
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
	N = Fn783(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, _consts[35]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[26]))
	bf = *(*int32)(unsafe.Add(a, _consts[27]))
	if ar < bf {
		L = ar
		goto D
	}
b:
	bD = *(*float64)(unsafe.Add(a, _consts[35]))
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
	at = *(*int32)(unsafe.Add(a, _consts[26]))
	bj = *(*int32)(unsafe.Add(a, _consts[27]))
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
	ax = Fn769(m, J)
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
	Fn794(m, b+176, b+48, b+32, b+16)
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
func Fn1148(m *base.Module, l0 int32) {
	return
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aQ, b, aR, aS, T, aT, aU, aV, A, aW, aX, aY, l, aZ, a0, a1 int32
	var a2, U, V, a3, a4, B, a5, a6, a7, n, a8, a9, ba, bb, W, X int32
	var bc, bd, be, C, bf, bg, bh, o, bi, bj, bk, bl, Y, Z, bm, bn int32
	var D, bo, bp, bq, p, br, bs, bt, bu, aa, ab, bv, bw, bx, by, E int32
	var bz, bA, bB, q, bC, bD, bE, bF, ac, ad, bG, bH, F, bI, bJ, bK int32
	var r, bL, bM, bN, bO, ae, af, bP, bQ, bR, bS, bT, bU, ag, bV, bW int32
	var bX, bY, ah, ai, bZ, b0, b1, b2, b3, b4, b5, aj, ak, b6, b7, b8 int32
	var s, b9, ca, cb, t, cc, cd, ce, u, cf, cg, ch, v, ci, cj, ck int32
	var w, cl, cm, cn, x, co, cp, cq, y, cr, cs, ct, z, cu, cv, al int32
	var cw, cx, cy, cz, cA, cB int32
	var c, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, am, cM, cN, G, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, d, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var an, c4, c5, H, c6, c7, c8, c9, da, db, dc, dd, e, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, ao, do, dp, I, dq, dr, ds, dt, du int64
	var dv, dw, dx, f, dy, dz, dA, dB, dC, dD, dE, dF, ap, dG, dH, J int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, g, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, aq, d4, d5, K, d6, d7, d8, d9, ea int64
	var eb, ec, ed, h, ee, ef, eg, eh, ei, ej, ek, el, ar, em, en, L int64
	var eo, ep, eq, er, es, et, eu, ev, i, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, j, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var k, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int64
	var fD, fE, fF, fG, fH int64
	var as, at, au, av, N, fI, aw, ax, ay, az, O, fJ, aA, aB, aC, aD float64
	var P, fK, aE, aF, aG, aH, Q, fL, aI, aJ, aK, aL, R, fM, aM, aN float64
	var aO, aP, S, fN, fO, fP, fQ, fR float64
	_, _, _, _, _, _, _, _ = ca, cd, cg, cj, cm, cp, cs, cv
	aQ = m.G0
	b = aQ - 3936
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+1840)) < 131073 {
		goto o
	}
	Fn390(m, b+1840)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch T + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2, 3, 6, 7, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 32, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 67, 68, 69, 70:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 27:
		goto L
	case 30:
		goto M
	case 31:
		goto N
	case 33:
		goto O
	case 34:
		goto P
	case 39:
		goto Q
	case 66:
		goto R
	case 71:
		goto S
	default:
	}
	if T == 195 {
		goto T
	}
E:
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	Fn1867(m, b+1776, b+128, 2424, 1287480)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if b3 == 6 {
		goto U
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e7
	Fn1158(m, b+1728, b+112, b+96, b+80)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
p:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fd
b:
	m.G0 = b + 3936
	return
a:
	return
q:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fH
	goto b
c:
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fF
	Fn812(m, b+1824, b+208)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto q
r:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto b
d:
	fA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fB
	Fn786(m, b+1824, b+400)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto r
s:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fz
	goto b
e:
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fx
	Fn964(m, b+1792, b+608)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto s
t:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fv
	goto b
f:
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ft
	Fn1015(m, b+1824, b+800)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto t
u:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	goto b
g:
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fp
	Fn901(m, b+1824, b+1040)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto u
v:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
	goto b
h:
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fl
	Fn703(m, b+1824, b+1248, b+1232)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto v
T:
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ff
	al = b + 1632
	fg = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fh
	goto b
V:
	ct = m.G0
	z = ct - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(z))) = 33561770
	cu = *(*int32)(unsafe.Add(a, _consts[45]))
	cv = Fn1732(m, cu, 33561788, z)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cq = m.G0
	y = cq - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(y))) = 33561770
	cr = *(*int32)(unsafe.Add(a, _consts[45]))
	cs = Fn1732(m, cr, 33561788, y)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cn = m.G0
	x = cn - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(x))) = 33561770
	co = *(*int32)(unsafe.Add(a, _consts[45]))
	cp = Fn1732(m, co, 33561788, x)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ck = m.G0
	w = ck - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(w))) = 33561770
	cl = *(*int32)(unsafe.Add(a, _consts[45]))
	cm = Fn1732(m, cl, 33561788, w)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ch = m.G0
	v = ch - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(v))) = 33561770
	ci = *(*int32)(unsafe.Add(a, _consts[45]))
	cj = Fn1732(m, ci, 33561788, v)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ce = m.G0
	u = ce - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(u))) = 33561770
	cf = *(*int32)(unsafe.Add(a, _consts[45]))
	cg = Fn1732(m, cf, 33561788, u)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cb = m.G0
	t = cb - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(t))) = 33561770
	cc = *(*int32)(unsafe.Add(a, _consts[45]))
	cd = Fn1732(m, cc, 33561788, t)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b8 = m.G0
	s = b8 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(s))) = 33561770
	b9 = *(*int32)(unsafe.Add(a, _consts[45]))
	ca = Fn1732(m, b9, 33561788, s)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bU = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	fP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(fP))+12))
	if bV == bU {
		goto ad
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eJ
	Fn1867(m, b+1808, b+1616, 2424, 1286184)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if bX == 6 {
		goto ae
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eP
	Fn1158(m, b+1728, b+1600, b+1584, b+1568)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
af:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eV
ag:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
	goto b
R:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bS != 36 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 67
	fO = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fO))
ai:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eH
	goto b
Q:
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eD
	Fn492(m, l0, b+1440)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
P:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = el
	Fn993(m, b+1648, b+1424)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(ar+-1) {
		goto aj
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto w
	}
	goto h
O:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d3
	Fn993(m, b+1664, b+1216)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(aq+-1) {
		goto ak
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto x
	}
	goto g
N:
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674778194652430336
	goto b
M:
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dZ
	Fn1100(m, l0, b+1008)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
L:
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dX
	Fn969(m, l0, b+992)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
K:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dF
	Fn993(m, b+1680, b+976)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(ap+-1) {
		goto al
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto y
	}
	goto f
J:
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dn
	Fn993(m, b+1696, b+784)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(ao+-1) {
		goto am
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto z
	}
	goto e
I:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dl
	Fn602(m, l0, b+592)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
H:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	Fn993(m, b+1712, b+576)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(an+-1) {
		goto an
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto A
	}
	goto d
G:
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	Fn993(m, b+1744, b+384)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(am+-1) {
		goto ao
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto B
	}
	goto c
F:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	Fn787(m, l0, b+192)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
D:
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	Fn901(m, l0, b+176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
C:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	Fn703(m, l0, b+160, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
B:
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cP
	Fn1867(m, b+1808, b+352, 2424, 1285824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if a0 == 6 {
		goto ap
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cV
	Fn1158(m, b+1728, b+336, b+320, b+304)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
aq:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c1
	goto q
ao:
	if am == 0 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cN
	A = b + 368
	G = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if G != 1 {
		goto ar
	}
	au = *(*float64)(unsafe.Add(a, uint32(A)))
	av = float64(0)
	l = base.F64_gt(au, av) | base.F64_lt(au, av)
i:
	if l == 0 {
		goto c
	}
	goto B
ar:
	N = *(*float64)(unsafe.Add(a, uint32(A)))
	if G&-129 == 67 {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[1]))
		aY = *(*int32)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(N))))
		l = base.B2i32(aY != aW)
		goto i
	}
	if G == 4 {
		l = base.F64_ne(N, float64(0))
		goto i
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto i
ap:
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	U = base.I32_trunc_sat_f64_u(fI)
	V = *(*int32)(unsafe.Add(a, uint32(a2+U)))
	if 1274 <= uint32(V) {
		goto ac
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	a3 = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[46])))
	m.T0[a3].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(U)|4294967296, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto aq
A:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c7
	Fn1867(m, b+1808, b+544, 2424, 1285896)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if a9 == 6 {
		goto as
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dd
	Fn1158(m, b+1728, b+528, b+512, b+496)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
at:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dj
	goto r
an:
	if an == 0 {
		goto d
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c5
	B = b + 560
	H = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if H != 1 {
		goto au
	}
	ay = *(*float64)(unsafe.Add(a, uint32(B)))
	az = float64(0)
	n = base.F64_gt(ay, az) | base.F64_lt(ay, az)
j:
	if n == 0 {
		goto d
	}
	goto A
au:
	O = *(*float64)(unsafe.Add(a, uint32(B)))
	if H&-129 == 67 {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[1]))
		a7 = *(*int32)(unsafe.Add(a, uint32(a6+base.I32_trunc_sat_f64_u(O))))
		n = base.B2i32(a7 != a5)
		goto j
	}
	if H == 4 {
		n = base.F64_ne(O, float64(0))
		goto j
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto j
as:
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	W = base.I32_trunc_sat_f64_u(fJ)
	X = *(*int32)(unsafe.Add(a, uint32(bb+W)))
	if 1274 <= uint32(X) {
		goto ab
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = e
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[46])))
	m.T0[bc].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(W)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto at
z:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dr
	Fn1867(m, b+1760, b+752, 2424, 1287408)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if bj == 6 {
		goto av
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dx
	Fn1158(m, b+1728, b+736, b+720, b+704)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
aw:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dD
	goto s
am:
	if ao == 0 {
		goto e
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dp
	C = b + 768
	I = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if I != 1 {
		goto ax
	}
	aC = *(*float64)(unsafe.Add(a, uint32(C)))
	aD = float64(0)
	o = base.F64_gt(aC, aD) | base.F64_lt(aC, aD)
k:
	if o == 0 {
		goto e
	}
	goto z
ax:
	P = *(*float64)(unsafe.Add(a, uint32(C)))
	if I&-129 == 67 {
		bf = 0
		bg = *(*int32)(unsafe.Add(a, _consts[1]))
		bh = *(*int32)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(P))))
		o = base.B2i32(bh != bf)
		goto k
	}
	if I == 4 {
		o = base.F64_ne(P, float64(0))
		goto k
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto k
av:
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	Y = base.I32_trunc_sat_f64_u(fK)
	Z = *(*int32)(unsafe.Add(a, uint32(bl+Y)))
	if 1274 <= uint32(Z) {
		goto aa
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = f
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	bm = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[46])))
	m.T0[bm].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(Y)|4294967296, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto aw
y:
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dJ
	Fn1867(m, b+1808, b+944, 2424, 1285968)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if bs == 6 {
		goto ay
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dP
	Fn1158(m, b+1728, b+928, b+912, b+896)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
az:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dV
	goto t
al:
	if ap == 0 {
		goto f
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dH
	D = b + 960
	J = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if J != 1 {
		goto aA
	}
	aG = *(*float64)(unsafe.Add(a, uint32(D)))
	aH = float64(0)
	p = base.F64_gt(aG, aH) | base.F64_lt(aG, aH)
l:
	if p == 0 {
		goto f
	}
	goto y
aA:
	Q = *(*float64)(unsafe.Add(a, uint32(D)))
	if J&-129 == 67 {
		bo = 0
		bp = *(*int32)(unsafe.Add(a, _consts[1]))
		bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(Q))))
		p = base.B2i32(bq != bo)
		goto l
	}
	if J == 4 {
		p = base.F64_ne(Q, float64(0))
		goto l
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto l
ay:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aa = base.I32_trunc_sat_f64_u(fL)
	ab = *(*int32)(unsafe.Add(a, uint32(bu+aa)))
	if 1274 <= uint32(ab) {
		goto Z
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = g
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	bv = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[46])))
	m.T0[bv].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(aa)|4294967296, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto az
x:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d7
	Fn1867(m, b+1808, b+1184, 2424, 1286040)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if bD == 6 {
		goto aB
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ed
	Fn1158(m, b+1728, b+1168, b+1152, b+1136)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
aC:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ej
	goto u
ak:
	if aq == 0 {
		goto g
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d5
	E = b + 1200
	K = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if K != 1 {
		goto aD
	}
	aK = *(*float64)(unsafe.Add(a, uint32(E)))
	aL = float64(0)
	q = base.F64_gt(aK, aL) | base.F64_lt(aK, aL)
m:
	if q == 0 {
		goto g
	}
	goto x
aD:
	R = *(*float64)(unsafe.Add(a, uint32(E)))
	if K&-129 == 67 {
		bz = 0
		bA = *(*int32)(unsafe.Add(a, _consts[1]))
		bB = *(*int32)(unsafe.Add(a, uint32(bA+base.I32_trunc_sat_f64_u(R))))
		q = base.B2i32(bB != bz)
		goto m
	}
	if K == 4 {
		q = base.F64_ne(R, float64(0))
		goto m
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto m
aB:
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ac = base.I32_trunc_sat_f64_u(fM)
	ad = *(*int32)(unsafe.Add(a, uint32(bF+ac)))
	if 1274 <= uint32(ad) {
		goto Y
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = h
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	bG = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[46])))
	m.T0[bG].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(ac)|4294967296, b+1120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto aC
w:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ep
	Fn1867(m, b+1808, b+1392, 2424, 1286112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if bM == 6 {
		goto aE
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ev
	Fn1158(m, b+1728, b+1376, b+1360, b+1344)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
aF:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eB
	goto v
aj:
	if ar == 0 {
		goto h
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = en
	F = b + 1408
	L = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if L != 1 {
		goto aG
	}
	aO = *(*float64)(unsafe.Add(a, uint32(F)))
	aP = float64(0)
	r = base.F64_gt(aO, aP) | base.F64_lt(aO, aP)
n:
	if r == 0 {
		goto h
	}
	goto w
aG:
	S = *(*float64)(unsafe.Add(a, uint32(F)))
	if L&-129 == 67 {
		bI = 0
		bJ = *(*int32)(unsafe.Add(a, _consts[1]))
		bK = *(*int32)(unsafe.Add(a, uint32(bJ+base.I32_trunc_sat_f64_u(S))))
		r = base.B2i32(bK != bI)
		goto n
	}
	if L == 4 {
		r = base.F64_ne(S, float64(0))
		goto n
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(S) != 0)
	goto n
aE:
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ae = base.I32_trunc_sat_f64_u(fN)
	af = *(*int32)(unsafe.Add(a, uint32(bO+ae)))
	if 1274 <= uint32(af) {
		goto X
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = i
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i
	bP = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[46])))
	m.T0[bP].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(ae)|4294967296, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto aF
ah:
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eF
	Fn966(m, b+3920, b+1456)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ai
ad:
	eW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eX
	Fn594(m, b+1824, b+1472)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ag
ae:
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ah = base.I32_trunc_sat_f64_u(fQ)
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah)))
	if 1274 <= uint32(ai) {
		goto W
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = j
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j
	bZ = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[46])))
	m.T0[bZ].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(ah)|4294967296, b+1552, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto af
U:
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aj = base.I32_trunc_sat_f64_u(fR)
	ak = *(*int32)(unsafe.Add(a, uint32(b5+aj)))
	if 1274 <= uint32(ak) {
		goto V
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = k
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	b6 = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[46])))
	m.T0[b6].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1728, base.I64_extend_i32_u(aj)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto p
	goto p
}
