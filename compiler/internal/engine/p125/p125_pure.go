package p125

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p124"
	"unsafe"
)

func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cO, a, cP, cQ, aq, ar, q, as, Y, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, Z, aa int32
	var at, ab, dc, f, au, dd, de, df, dg, dh, di, dj, av, dk, C, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aw, D, ax, d2, d3, d4 int32
	var ay, E, az, d5, d6, O, P, aA, aB, d7, d8 int32
	var c, Q, d9, ea, aC, eb, ec, ed, ee, aD, aE, aF, ef, eg, eh, aG int64
	var aH, ei, ej, ek, el, em, en, eo, ep, aI, eq, er, es, et, eu, ev int64
	var aJ, aK, aL, ew, ex, ey, ez, eA, eB, eC, eD, eE, aM, aN, aO, aP int64
	var eF, eG, aQ, aR, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, aS int64
	var aT, aU, eS, eT, eU, eV, eW, aV, aW, aX, F, aY, aZ, a0, a1, a2 int64
	var eX, eY, eZ, e0, e1, a3, a4, a5, G, a6, a7, a8, a9, ba, e2, e3 int64
	var e4, e5, e6, bb, bc, bd, H, be, bf, bg, bh, bi, bj, L, bk, bl int64
	var bm, bn, bo, bp, e7, bq, e8, e9, br, bs, ac, s, t, n, I, fa int64
	var ad, bt, fb, fc, ae, fd, fe, J, bu, bv, ff, fg, fh, fi, af, ag int64
	var bw, fj, fk, ah, fl, ai, fm, fn, bx, fo, fp, by, bz, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, bA, bB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, fK, fL, fM, bC, bD, fN, fO, fP, fQ, fR, R, fS, fT int64
	var bE, bF, g, h, d, bG, fU, fV, fW, fX, bH, fY, fZ, bI, bJ, bK int64
	var bL, f0, f1, f2, f3, bM, bN, f4, f5, f6, f7, f8, f9, bO, bP, ga int64
	var gb, aj, gc, gd, bQ, bR, u, k, v, ak, ge, gf, bS, gg, gh, bT int64
	var bU, bV, bW, gi, gj, bX, bY, gk, gl, gm, gn, gp, gq, bZ, b0, gr int64
	var gs, gt, gu, b1, b2, gv, gw, gx, gy, gz, gA, gB, b3, b4, gC, gD int64
	var gE, gF, gG, S, gH, gI, b5, gJ, B, N, al, gK, gL, b6, gM, gN int64
	var b7, b8, b9, ca, gO, gP, cb, cc, gQ, gR, gS, gT, gU, gV, cd, ce int64
	var gW, gX, gY, gZ, cf, cg, g0, g1, g2, g3, g4, g5, g6, ch, ci, g7 int64
	var g8, g9, ha, hb, T, hc, hd, he, hf, hg, o, cj, ck, hh, hi, cl int64
	var cm, hj, hk, hl, hm, hn, ho, hp, cn, hq, hr, hs, ht, hu, hv, hw int64
	var hx, hy, hz, hA, hB, co, hC, hD, hE, hF, hG, cp, hH, hI, hJ, U int64
	var hK, hL, hM int64
	var hN, cq, cr, cs, hO, hP, ct, cu, hQ, hR, hS, am, w, x, r, hT float64
	var cv, hU, an, cw, cx, hV, hW, hX, cy, cz, hY, hZ, V, cA, cB, i float64
	var j, e, cC, cD, cE, cF, ao, cG, cH, y, l, z, h0, cI, cJ, h1 float64
	var h2, W, cK, h3, K, A, h4, cL, cM, h5, h6, X, cN, h7, p, h8 float64
	var h9, ia, ib, ap float64
	cO = m.G0
	a = cO - 4976
	m.G0 = a
	if 33030144 <= uint32(a+2912) {
		goto o
	}
	cP = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cP-(a+2912)) < 131073 {
		goto o
	}
	Fn8678(m, a+2912)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	aq = 0
	ar = Fn10106(m, aq, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(ar)
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	as = ar + q
	*(*int32)(unsafe.Add(b, uint32(as))) = aq
	Q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	Y = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if Y != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	hN = *(*float64)(unsafe.Add(b, uint32(l2)))
	cR = *(*int32)(unsafe.Add(b, uint32(q+base.I32_trunc_sat_f64_u(hN))))
	cq = base.F64_convert_i32_u(cR)
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = cq
	cs = cq
I:
	if base.F64_ne(cs, float64(0)) != 0 {
		goto g
	}
p:
	bj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bj
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = L
	bk = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bk
	bl = 4694298374336151552
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = L
	bn = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = L
	Fn9511(m, a+2736, a+1360, a+1344, a+1328, a+1312)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bp
	e7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = e7
	bq = bp & 4294967295
	if bq == 72 {
		Z = 0
		goto J
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = e9
	Fn9115(m, a+4960, a+1296)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = br
	Fn10116(m, a+1280)
	b = m.M
	hR = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	Z = base.I32_trunc_sat_f64_u(hR)
J:
	aa = q + Z
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	at = base.I32_trunc_sat_f64_u(hS)
	ab = q + at
	dc = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	am = float64(0)
	ac = 7
	f = 0
	w = am
	s = ac
	t = ac
	x = am
	n = ac
	r = am
b:
	if bq != 72 {
		goto K
	}
	au = *(*int32)(unsafe.Add(b, uint32(ab)))
	if au <= f {
		goto h
	}
	if uint32(au) <= uint32(f) {
		goto f
	}
	dd = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(dd) <= uint32(f) {
		goto f
	}
	de = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	I = *(*int64)(unsafe.Add(b, uint32(q+de+f<<3)))
	if I == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(I) {
		goto L
	}
	an = base.F64_reinterpret_i64(I)
	ae = 1
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ae
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = an
	C = f + 1
M:
	af = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = af
	Fn10157(m, a+4960, a+1200, 128016, 5387208)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if bw == 0 {
		f = C
		goto b
	}
	if bw != 7 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(hV) == 0 {
		f = C
		goto b
	}
N:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fk
	Fn10157(m, a+4960, a+1184, 128040, 5387280)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ah
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fl
	if ah == 0 {
		f = C
		goto b
	}
	if ah != 7 {
		goto O
	}
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	if base.I32_trunc_sat_f64_u(hW) == 0 {
		f = C
		goto b
	}
O:
	if n == 0 {
		goto P
	}
	if n != 7 {
		i = w
		g = s
		h = t
		j = x
		d = n
		e = r
		goto d
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		i = w
		g = s
		h = t
		j = x
		d = n
		e = r
		goto d
	}
P:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	if ai == 0 {
		i = w
		g = s
		h = t
		j = x
		d = n
		e = r
		goto d
	}
	if ai != 7 {
		goto Q
	}
	hX = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	if base.I32_trunc_sat_f64_u(hX) == 0 {
		i = w
		g = s
		h = t
		j = x
		d = n
		e = r
		goto d
	}
Q:
	if base.I32_wrap_i64(ai) != 9 {
		goto R
	}
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fn
	Fn8778(m, a+2064, a+1088)
	b = m.M
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if 1 < uint64(bx+-1) {
		goto S
	}
	cy = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto r
	}
s:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fM
	Fn10157(m, a+4960, a+976, 3152, 5387496)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bD
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fO
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bC
	Fn8800(m, a+4960, a+960, a+944)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fQ
T:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	hZ = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	V = hZ
	R = fR
U:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = R
	if 1 < uint64(R+-1) {
		goto V
	}
	cA = float64(0)
	if base.F64_gt(V, cA)|base.F64_lt(V, cA) == 1 {
		goto t
	}
	i = w
	g = s
	h = t
	j = x
	d = n
	e = r
d:
	bG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(bG+-1) {
		goto W
	}
	cC = *(*float64)(unsafe.Add(b, uint32(l3)))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto u
	}
	y = i
	u = g
	k = h
	l = j
	v = d
	z = e
c:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if ak == 0 {
		goto i
	}
	if ak != 7 {
		goto X
	}
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.I32_trunc_sat_f64_u(h0) == 0 {
		goto i
	}
X:
	if base.I32_wrap_i64(ak) != 9 {
		goto Y
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gf
	Fn8778(m, a+2016, a+624)
	b = m.M
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if 1 < uint64(bS+-1) {
		goto Z
	}
	cI = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto v
	}
w:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gB
	Fn10157(m, a+4960, a+512, 3152, 5387856)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = b4
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gD
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b3
	Fn8800(m, a+4960, a+496, a+480)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gF
aa:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	W = h2
	S = gG
ab:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = S
	if 1 < uint64(S+-1) {
		goto ac
	}
	cK = float64(0)
	if base.F64_gt(W, cK)|base.F64_lt(W, cK) == 1 {
		goto x
	}
	B = v
	K = y
	N = u
	A = z
j:
	al = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if al == 0 {
		o = k
		p = l
		goto e
	}
	if al != 7 {
		goto ad
	}
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.I32_trunc_sat_f64_u(h4) == 0 {
		o = k
		p = l
		goto e
	}
ad:
	if base.I32_wrap_i64(al) != 9 {
		goto ae
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gL
	Fn8778(m, a+2000, a+368)
	b = m.M
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	if 1 < uint64(b6+-1) {
		goto af
	}
	cL = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto y
	}
z:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g6
	Fn10157(m, a+4960, a+256, 3152, 5388072)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ci
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g8
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ch
	Fn8800(m, a+4960, a+240, a+224)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ha
ag:
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	h6 = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	X = h6
	T = hb
ah:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = T
	if 1 < uint64(T+-1) {
		goto ai
	}
	cN = float64(0)
	if base.F64_gt(X, cN)|base.F64_lt(X, cN) == 1 {
		goto A
	}
	o = k
	p = l
e:
	cj = 0
	if B == cj {
		f = C
		w = K
		s = N
		t = o
		x = p
		n = cj
		r = A
		goto b
	}
	ck = 7
	if B != ck {
		goto aj
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		f = C
		w = K
		s = N
		t = o
		x = p
		n = ck
		r = A
		goto b
	}
aj:
	if N != 7 {
		goto ak
	}
	if base.I32_trunc_sat_f64_u(K) == 0 {
		f = C
		w = K
		s = 7
		t = o
		x = p
		n = B
		r = A
		goto b
	}
ak:
	d0 = *(*int32)(unsafe.Add(b, uint32(as)+12))
	if d0 == 0 {
		goto al
	}
	hh = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = hi
	cl = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cl
	cm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = cm
	hj = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cm
	Fn9303(m, a+4960, a+176, a+160, -378767545)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hm
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = p
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ho
	aw = 3
	Fn9120(m, a+2640, aw)
	b = m.M
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	D = q + base.I32_trunc_sat_f64_u(h8)
	*(*float64)(unsafe.Add(b, uint32(D)+32)) = p
	*(*uint8)(unsafe.Add(b, uint32(D)+16)) = uint8(B)
	*(*float64)(unsafe.Add(b, uint32(D)+24)) = A
	*(*uint8)(unsafe.Add(b, uint32(D)+17)) = uint8(o)
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	*(*float64)(unsafe.Add(b, uint32(D)+40)) = h9
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*uint8)(unsafe.Add(b, uint32(D)+18)) = uint8(hp)
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[5])))
	if ax != 0 {
		goto am
	}
	d2 = Fn10115(m, 704576)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(d2)
	cn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cn
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hs
	Fn9394(m, a+4960, a+144, 2464728, a+128)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
an:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	hw = *(*int64)(unsafe.Add(b, uint32(l0)))
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hy
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hw
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hv
	Fn9870(m, a+4960, a+112, a+96, a+80)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
ao:
	U = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 0
	ap = float64(0)
	f = C
	w = ap
	s = U
	t = U
	x = ap
	n = U
	r = ap
	goto b
a:
	return
g:
	if Y == 81 {
		goto ap
	}
	if Y != 72 {
		goto aq
	}
	hO = *(*float64)(unsafe.Add(b, uint32(l2)))
	cT = *(*int32)(unsafe.Add(b, uint32(q+base.I32_trunc_sat_f64_u(hO))+12))
	if cT == 0 {
		goto ar
	}
	eb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ee
	Fn10157(m, a+4960, a+1776, 97264, 5387064)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	hP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = hP
	aD = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aF
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eg
	Fn9870(m, a+2784, a+1760, a+1744, a+1728)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
as:
	em = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = en
B:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	if eN&4294967167 != 67 {
		goto at
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eP
au:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4687710100662517760
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4662254757212061696
	Fn10143(m, a+2816, 3, a+2464)
	b = m.M
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if eS&4294967167 != 67 {
		goto av
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eU
aw:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 4694297687141384192
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aX
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = F
	Fn10143(m, a+4960, 3, a+2416)
	b = m.M
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aZ
	a0 = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = F
	a2 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aZ
	Fn9511(m, a+2880, a+1584, a+1568, a+1552, a+1536)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if eX&4294967167 != 67 {
		goto ax
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = eZ
ay:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4694297962019291136
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a5
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = G
	Fn10143(m, a+4960, 3, a+2320)
	b = m.M
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = a7
	a8 = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = a8
	a9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = G
	ba = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = a7
	Fn9511(m, a+2864, a+1504, a+1488, a+1472, a+1456)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if e2&4294967167 != 67 {
		goto az
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = e4
aA:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = 4694298168177721344
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bd
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = H
	Fn10143(m, a+4960, 3, a+2224)
	b = m.M
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bf
	bg = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bg
	bh = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = H
	bi = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = H
	Fn9511(m, a+2848, a+1424, a+1408, a+1392, a+1376)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto p
aB:
	if base.I32_wrap_i64(aC) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(cr) == 0 {
		goto p
	}
	goto g
H:
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ea
	Fn9872(m, a+2832, a+1920)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if aC != 1 {
		goto aB
	}
	cs = cr
	goto I
C:
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = eM
	goto B
k:
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aQ
	aR = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aR
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = eI
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = eH
	Fn9179(m, a+4960, a+1808, a+1792)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = eK
	goto C
aq:
	eB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eE
	Fn10157(m, a+2704, a+1680, 97264, 6287136)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aM = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aP
	eF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	eG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eF
	Fn9870(m, a+2800, a+1664, a+1648, a+1632)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto B
ap:
	eo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ep
	Fn8778(m, a+2560, a+1904)
	b = m.M
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if 1 < uint64(aI+-1) {
		goto aC
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto D
	}
	goto k
ar:
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aG
	aH = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aH
	ei = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ej = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ei
	Fn9192(m, a+4960, a+1712, a+1696)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = el
	goto as
D:
	es = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ev
	Fn10157(m, a+4960, a+1872, 97264, 5387136)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = hQ
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aK
	aL = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aJ
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ex
	Fn9870(m, a+4960, a+1856, a+1840, a+1824)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = eA
	goto C
aC:
	if aI == 0 {
		goto k
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = er
	cX = Fn10003(m, a+1888)
	b = m.M
	if cX == 0 {
		goto k
	}
	goto D
at:
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eR
	Fn9072(m, a+4960, a+1616)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto au
av:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eW
	Fn9072(m, a+4960, a+1600)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aw
ax:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = e1
	Fn9072(m, a+4960, a+1520)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ay
az:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e6
	Fn9072(m, a+4960, a+1440)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aA
h:
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	if hK != 0 {
		goto aD
	}
	if Z == 0 {
		goto aE
	}
aD:
	Fn10117(m)
	b = m.M
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = hM
	Fn9116(m, a+4960, a+1232)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
aE:
	m.G0 = a + 4976
	return
K:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fe
	Fn9207(m, a+2752, a+1264)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(b, uint32(aa)))
	if uint32(dh) < 3 {
		goto l
	}
	di = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(di) <= 2 {
		goto l
	}
	dj = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	J = *(*int64)(unsafe.Add(b, uint32(q+dj)+16))
	if J == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(J) {
		goto aF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = J
m:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	if 1 < uint64(bv+-1) {
		goto aG
	}
	cw = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		goto n
	}
	goto h
f:
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(at)
	bt = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bt
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fb
	Fn9424(m, a+4960, a+1216, f)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	hU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	an = hU
	ae = fc
	goto q
L:
	if I&4398046511104 == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	hT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	cv = hT
	ad = fa
aI:
	if base.I32_wrap_i64(ad) != 0 {
		an = cv
		ae = ad
		goto q
	}
	goto f
aH:
	cv = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	ad = int64(uint64(I)>>43) & 255
	goto aI
l:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bu
	goto m
aF:
	if J&4398046511104 != 0 {
		av = a + 2080
		*(*int64)(unsafe.Add(b, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto m
n:
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = fi
	C = f
	goto M
aG:
	if bv == 0 {
		goto n
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fg
	dk = Fn10003(m, a+1248)
	b = m.M
	if dk != 0 {
		goto h
	}
	goto n
R:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bA
	Fn10157(m, a+2624, a+1168, 97168, 6287208)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fD
	Fn10157(m, a+2608, a+1152, 3152, 6287280)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fJ
	Fn9870(m, a+4960, a+1136, a+1120, a+1104)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	hY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	V = hY
	R = fK
	goto U
r:
	by = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = by
	Fn10157(m, a+2688, a+1056, 97168, 5387352)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ft
	Fn10157(m, a+2656, a+1040, 3152, 5387424)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fz
	Fn9870(m, a+4960, a+1024, a+1008, a+992)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fB
	goto T
S:
	if bx == 0 {
		goto s
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = fp
	dn = Fn10003(m, a+1072)
	b = m.M
	if dn == 0 {
		goto s
	}
	goto r
t:
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4694298924091965440
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	cB = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	i = float64(704512)
	g = bE
	h = bF
	j = cB
	d = bF
	e = cB
	goto d
V:
	if R == 0 {
		i = w
		g = s
		h = t
		j = x
		d = n
		e = r
		goto d
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fT
	dw = Fn10003(m, a+928)
	b = m.M
	if dw == 0 {
		i = w
		g = s
		h = t
		j = x
		d = n
		e = r
		goto d
	}
	goto t
u:
	if d == 0 {
		goto aJ
	}
	if d != 7 {
		y = i
		u = g
		k = h
		l = j
		v = d
		z = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		y = i
		u = g
		k = h
		l = j
		v = d
		z = e
		goto c
	}
aJ:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fX
	Fn8778(m, a+2048, a+896)
	b = m.M
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	if 1 < uint64(bH+-1) {
		goto aK
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+2048))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto E
	}
F:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = f9
	Fn10157(m, a+4960, a+768, 3152, 5387640)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bP
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bO
	Fn8800(m, a+4960, a+752, a+736)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
aL:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	ao = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = aj
	if 1 < uint64(aj+-1) {
		goto aM
	}
	cG = float64(0)
	if base.F64_gt(ao, cG)|base.F64_lt(ao, cG) == 1 {
		goto G
	}
	y = i
	u = g
	k = h
	l = j
	v = d
	z = e
	goto c
W:
	if bG == 0 {
		y = i
		u = g
		k = h
		l = j
		v = d
		z = e
		goto c
	}
	fU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fV
	dx = Fn10003(m, a+912)
	b = m.M
	if dx == 0 {
		y = i
		u = g
		k = h
		l = j
		v = d
		z = e
		goto c
	}
	goto u
E:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bJ
	bK = 4681413747326058496
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bK
	bL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bL
	Fn9303(m, a+4960, a+864, a+848, 1389047385)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f3
	Fn10157(m, a+4960, a+832, 3152, 5387568)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bN
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f7
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bM
	Fn9870(m, a+4960, a+816, a+800, a+784)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aL
aK:
	if bH == 0 {
		goto F
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fZ
	dy = Fn10003(m, a+880)
	b = m.M
	if dy == 0 {
		goto F
	}
	goto E
G:
	bQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4684598757633818624
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	cH = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	y = float64(155960)
	u = bQ
	k = bR
	l = cH
	v = bR
	z = cH
	goto c
aM:
	if aj == 0 {
		y = i
		u = g
		k = h
		l = j
		v = d
		z = e
		goto c
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gd
	dE = Fn10003(m, a+720)
	b = m.M
	if dE == 0 {
		y = i
		u = g
		k = h
		l = j
		v = d
		z = e
		goto c
	}
	goto G
x:
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4694298924091965440
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	h3 = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	B = gJ
	K = float64(704512)
	N = b5
	A = h3
	goto j
aN:
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gI
	dO = Fn10003(m, a+464)
	b = m.M
	if dO == 0 {
		B = v
		K = y
		N = u
		A = z
		goto j
	}
	goto x
i:
	B = v
	K = y
	N = u
	A = z
	goto j
Y:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bZ
	Fn10157(m, a+4960, a+704, 97168, 6287352)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gu
	Fn10157(m, a+4960, a+688, 3152, 6287424)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = b2
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b1
	Fn9870(m, a+4960, a+672, a+656, a+640)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	h1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	W = h1
	S = gz
	goto ab
v:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bT
	Fn10157(m, a+4960, a+592, 97168, 5387712)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bV
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gj
	Fn10157(m, a+4960, a+576, 3152, 5387784)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bY
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gn
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bX
	Fn9870(m, a+4960, a+560, a+544, a+528)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gq
	goto aa
Z:
	if bS == 0 {
		goto w
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gh
	dF = Fn10003(m, a+608)
	b = m.M
	if dF == 0 {
		goto w
	}
	goto v
ac:
	if S != 0 {
		goto aN
	}
	goto i
ae:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cd
	Fn10157(m, a+4960, a+448, 97168, 6287496)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gZ
	Fn10157(m, a+4960, a+432, 3152, 6287568)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cg
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = g3
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cf
	Fn9870(m, a+4960, a+416, a+400, a+384)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	X = h5
	T = g4
	goto ah
y:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b7
	Fn10157(m, a+4960, a+336, 97168, 5387928)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = b9
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gP
	Fn10157(m, a+4960, a+320, 3152, 5388000)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = cc
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gT
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cb
	Fn9870(m, a+4960, a+304, a+288, a+272)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gV
	goto ag
af:
	if b6 == 0 {
		goto z
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gN
	dP = Fn10003(m, a+352)
	b = m.M
	if dP == 0 {
		goto z
	}
	goto y
A:
	he = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hf
	dZ = Fn10129(m, a+192, 704512, 6)
	b = m.M
	if dZ == 0 {
		o = k
		p = l
		goto e
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	o = hg
	p = h7
	goto e
ai:
	if T == 0 {
		o = k
		p = l
		goto e
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hd
	dY = Fn10003(m, a+208)
	b = m.M
	if dY == 0 {
		o = k
		p = l
		goto e
	}
	goto A
al:
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = p
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hA
	ay = 3
	Fn9120(m, a+2672, ay)
	b = m.M
	ia = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	E = q + base.I32_trunc_sat_f64_u(ia)
	*(*float64)(unsafe.Add(b, uint32(E)+32)) = p
	*(*uint8)(unsafe.Add(b, uint32(E)+16)) = uint8(B)
	*(*float64)(unsafe.Add(b, uint32(E)+24)) = A
	*(*uint8)(unsafe.Add(b, uint32(E)+17)) = uint8(o)
	ib = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	*(*float64)(unsafe.Add(b, uint32(E)+40)) = ib
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*uint8)(unsafe.Add(b, uint32(E)+18)) = uint8(hB)
	*(*uint16)(unsafe.Add(b, uint32(E))) = uint16(ay)
	az = *(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[6])))
	if az != 0 {
		goto aO
	}
	d5 = Fn10115(m, 704616)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1952)) = base.F64_convert_i32_u(d5)
	co = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = co
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hE
	Fn9394(m, a+4960, a+64, 2464800, a+48)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
aP:
	O = Fn10049(m, dc, 72)
	b = m.M
	P = q + O
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = 2
	aA = 16
	*(*int32)(unsafe.Add(b, uint32(P)+4)) = O + aA
	aB = 0
	*(*int32)(unsafe.Add(b, uint32(P))) = aB
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hG
	Fn10109(m, O, aB, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(P))) = 1
	cp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = cp
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(O)
	hH = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	hI = *(*int64)(unsafe.Add(b, uint32(l0)))
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a))) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hH
	Fn9301(m, a+4960, a+aA, a)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto ao
am:
	*(*uint16)(unsafe.Add(b, uint32(D)+6)) = uint16(ax)
	goto an
aO:
	*(*uint16)(unsafe.Add(b, uint32(E)+6)) = uint16(az)
	goto aP
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dt, b, du, dv, dw, dx, aO, aP, aQ, aR, aS, aT, aU, aV, c, Z int32
	var aW, l, aX, n, dy, o, aa, dz, aY, aZ, a0, dA, dB, dC, a1, p int32
	var dD, q, ab, dE, a2, a3, a4, dF, dG, dH, dI, dJ, dK, dL, ac, r int32
	var dM, a5, s, dN, t, ad, dO, a6, a7, a8, dP, dQ, dR, dS, dT, a9 int32
	var u, dU, v, ae, dV, ba, bb, bc, dW, dX, bd, w, dY, x, af, dZ int32
	var be, bf, bg, d0, d1, d2, d3, d4, bh, bi, bj, bk, y, d5, z, ag int32
	var d6, bl, bm, bn, d7, d8, d9, ea, eb, A, B, bo, ec, bp, C, ed int32
	var D, ah, ee, bq, br, bs, ef, eg, eh, bt, E, ei, F, ai, ej, bu int32
	var bv, bw, ek, el, bx, by, em, en, bz, bA, bB, eo, ep, bC, G, eq int32
	var H, aj, er, bD, bE, bF, es, et, eu, bG, I, ev, J, ak, ew, bH int32
	var bI, bJ, ex, ey, bK, K, ez, L, al, eA, bL, bM, bN, eB, eC, eD int32
	var N, O, eE, eF, eG, eH, eI, P, am, eJ, bO, bP, bQ, eK, eL, eM int32
	var eN, Q, an, eO, bR, bS, bT, eP, eQ, R, S, bU, eR, eS, eT, bV int32
	var T, eU, U, ao, eV, bW, bX, bY, eW, eX, eY, bZ, V, eZ, W, ap int32
	var e0, b0, b1, b2, e1, e2, X, Y, b3, b4, e3 int32
	var d, k, b5, b6, b7, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, b8 int64
	var b9, fe, ff, fg, fh, ca, fi, fj, fk, fl, fm, fn, fo, fp, aq, ar int64
	var cb, cc, fq, fr, cd, ce, fs, ft, cf, fu, fv, cg, ch, fw, fx, fy int64
	var fz, ci, cj, fA, fB, fC, fD, ck, fE, fF, fG, fH, fI, fJ, fK, fL int64
	var fM, fN, fO, as, at, fP, fQ, fR, fS, cl, fT, fU, cm, cn, fV, fW int64
	var co, fX, fY, fZ, f0, f1, f2, cp, cq, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, au, av, cr, cs, gb, gc, ct, gd, ge, cu, cv, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, aw, ax, gq, gr, gs, gt, gu, gv, cw, cx int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, cy, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, ay, az, gR, gS, gT, gU, cz, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, aA, aB, g3, g4, g5, g6, cA, cB, g7, g8, g9 int64
	var ha, hb, hc, cC, cD, hd, he, cE, hf, hg, hh, hi, hj, hk, hl, hm int64
	var aC, aD, cF, cG, hn, ho, cH, hp, hq, hr, hs, ht, hu, hv, hw, cI int64
	var cJ, cK, hx, hy, hz, hA, hB, hC, hD, cL, cM, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, cN, cO, hN, hO, cP, hP, hQ, hR, hS, cQ, cR, hT int64
	var hU, hV, hW, hX, cS, cT, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, cU, cV, ib, ic, id, ie, ig, ih, cW, ii, ij, ik, il int64
	var im, in, io, ip, iq, ir, is, cX, cY, it, iu, iv, iw, ix, iy, aE int64
	var aF, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, iQ, aG, aH, iR, iS, iT, iU, iV, iW, iX, iY, cZ, iZ, i0 int64
	var i1, i2, i3 int64
	var i4, h, c0, aI, c1, c2, f, e, i5, i6, c3, c4, aJ, i7, i8, g float64
	var c5, c6, i9, ja, c7, c8, c9, da, jb, jc, jd, je, db, dc, jf, i float64
	var dd, aK, de, df, aL, dg, jg, jh, ji, jj, dh, di, jk, jl, jm, j float64
	var dj, aM, dk, dl, aN, dm, dn, do, jn, jo, dp, dq, jp, jq, jr, js float64
	var jt, ju, dr, ds, jv, jw, jx, jy, jz, jA, jB, jC float64
	dt = m.G0
	b = dt - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2528) {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(du-(b+2528)) < 131073 {
		goto i
	}
	Fn8678(m, b+2528)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = d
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
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b5 = k & 4294967295
	if b5 != 4 {
		goto K
	}
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b6
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b7
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = b6
	Fn9070(m, b+2512, 6, b+1792, b+1776)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	f = i4
L:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aT = base.I32_trunc_sat_f64_s(f)
M:
	aU = 0
	aV = Fn10106(m, aU, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aV)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = aV + c
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	aW = c + l1
	l = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	e = float64(1)
b:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e9
	aX = 0
	i5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fa == 7 {
		goto N
	}
	n = aX
O:
	if n == 0 {
		o = aX
		goto P
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dy
P:
	if o == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+3106464+o<<2&28)))
	if int32(uint32(aa)>>16) != o {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aY = c + dz
	aZ = aa & 65535
	a0 = aZ << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fb
	i6 = *(*float64)(unsafe.Add(a, uint32(aY+a0+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = i6
Q:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b8
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fh
	Fn9870(m, b+2208, b+1744, b+1728, b+1712)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(ca+-1) {
		goto R
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto e
	}
d:
	m.G0 = b + 4576
	return
a:
	return
K:
	if k == 1 {
		aO = l5
		goto S
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e7
	Fn9067(m, b+2224, b+1808)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aO = b + 2224
S:
	h = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
U:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
	c2 = base.F64_convert_i32_u(aQ & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = c2
	f = c2
	goto L
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aP = 0
		goto V
	}
	c0 = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), c0)), h)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto W
	}
	c1 = aI
X:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
V:
	aQ = aP
	goto U
W:
	c1 = base.F64_add(aI, c0)
	goto X
j:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Y
	}
	aR = 2147483647
Z:
	if base.F64_ne(f, f) != 0 {
		goto aa
	}
	aS = aR
ab:
	aT = aS
	goto M
Y:
	aR = -2147483648
	goto Z
aa:
	aS = 0
	goto ab
N:
	n = base.I32_trunc_sat_f64_u(i5)
	goto O
k:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fd
	Fn9162(m, b+2224, b+1760, 264544, 3106464)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto Q
e:
	aJ = float64(0)
	if base.F64_gt(e, aJ)|base.F64_lt(e, aJ) != 0 {
		g = aJ
		goto ac
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fl
	a1 = 0
	i7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm == 7 {
		goto ad
	}
	p = a1
ae:
	if p == 0 {
		q = a1
		goto af
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dD
af:
	if q == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+3106536+q<<2&28)))
	if int32(uint32(ab)>>16) != q {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a2 = c + dE
	a3 = ab & 65535
	a4 = a3 << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fn
	i8 = *(*float64)(unsafe.Add(a, uint32(a2+a4+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = i8
ag:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aq
	cb = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ar
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cb
	Fn9870(m, b+2224, b+1664, b+1648, b+1632)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	g = e
ac:
	if aT == 0 {
		goto f
	}
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cd
	ce = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ce
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cd
	Fn9906(m, b+2176, b+1616, b+1600)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(cf+-1) {
		goto ah
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto m
	}
f:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fK
	a5 = 0
	i9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fL == 7 {
		goto ai
	}
	s = a5
aj:
	if s == 0 {
		t = a5
		goto ak
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dN
ak:
	if t == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+3106608+t<<2&28)))
	if int32(uint32(ad)>>16) != t {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	a6 = c + dO
	a7 = ad & 65535
	a8 = a7 << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fM
	ja = *(*float64)(unsafe.Add(a, uint32(a6+a8+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ja
al:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = at
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fS
	Fn9870(m, b+2096, b+1440, b+1424, b+1408)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(cl+-1) {
		goto am
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto d
	}
o:
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cm
	cn = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cn
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cm
	Fn9906(m, b+2080, b+1376, b+1360)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(co+-1) {
		goto an
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto p
	}
q:
	bx = 0
	by = Fn10106(m, bx, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+by))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(by)
	if b5 != 4 {
		goto ao
	}
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cA
	cB = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cB
	g7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g7
	Fn9070(m, b+2224, 6, b+800, b+784)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ha
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aN = jm
ap:
	dm = float64(0)
	if base.F64_gt(aN, dm)|base.F64_lt(aN, dm) != 1 {
		goto g
	}
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cC
	cD = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cD
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	Fn9906(m, b+1936, b+768, b+752)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cE+-1) {
		goto aq
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto r
	}
c:
	ju = *(*float64)(unsafe.Add(a, uint32(l2)))
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hM == 7 {
		goto ar
	}
	N = 0
as:
	O = c + N
s:
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cN
	cO = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cO
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	Fn9906(m, b+1872, b+512, b+496)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(cP+-1) {
		goto at
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto t
	}
g:
	in = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = io
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	eS = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jy))+12))
	if eS == 0 {
		goto au
	}
	ip = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = is
	Fn10157(m, b+2224, b+256, 111680, 3107616)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cX
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iu
	bV = 0
	jz = *(*float64)(unsafe.Add(a, uint32(l2)))
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iv == 7 {
		goto av
	}
	T = bV
aw:
	if T == 0 {
		U = bV
		goto ax
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = eU
ax:
	if U == 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+3107688+U<<2&28)))
	if int32(uint32(ao)>>16) != U {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bW = c + eV
	bX = ao & 65535
	bY = bX << 3
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iw
	jA = *(*float64)(unsafe.Add(a, uint32(bW+bY+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jA
ay:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iE
	Fn9876(m, b+2272, b+224, b+208, b+192, b+176)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	iI = *(*int64)(unsafe.Add(a, uint32(l0)))
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iH
	Fn9870(m, b+2400, b+160, b+144, b+128)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	e = g
	goto b
R:
	if ca == 0 {
		goto e
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fj
	dC = Fn10003(m, b+1696)
	a = m.M
	if dC != 0 {
		goto d
	}
	goto e
ad:
	p = base.I32_trunc_sat_f64_u(i7)
	goto ae
l:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fp
	Fn9162(m, b+2224, b+1680, 268080, 3106536)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto ag
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if dJ == 0 {
		goto az
	}
	cg = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cg
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ch
	fw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ch
	Fn9303(m, b+2448, b+1568, b+1552, -378767545)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ci = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ci
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cj
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fC
	Fn9870(m, b+2480, b+1536, b+1520, b+1504)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	e = g
	goto b
ah:
	if cf == 0 {
		goto f
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fv
	dI = Fn10003(m, b+1584)
	a = m.M
	if dI == 0 {
		goto f
	}
	goto m
az:
	ac = Fn10049(m, l, 72)
	a = m.M
	r = c + ac
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(ac)
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fF = *(*int64)(unsafe.Add(a, uint32(l0)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fE
	Fn9301(m, b+2224, b+1488, b+1472)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fI
	e = g
	goto b
ai:
	s = base.I32_trunc_sat_f64_u(i9)
	goto aj
n:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fO
	Fn9162(m, b+2224, b+1456, 264544, 3106608)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto al
am:
	if cl == 0 {
		goto o
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fU
	dR = Fn10003(m, b+1392)
	a = m.M
	if dR != 0 {
		goto d
	}
	goto o
p:
	a9 = 0
	jb = *(*float64)(unsafe.Add(a, uint32(l2)))
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fZ == 7 {
		goto aA
	}
	u = a9
aB:
	if u == 0 {
		v = a9
		goto aC
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = dU
aC:
	if v == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+3106680+v<<2&28)))
	if int32(uint32(ae)>>16) != v {
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ba = c + dV
	bb = ae & 65535
	bc = bb << 3
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f0
	jc = *(*float64)(unsafe.Add(a, uint32(ba+bc+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jc
aD:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cp
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f4
	Fn9881(m, b+2432, b+1312, b+1296)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f6
	bd = 0
	jd = *(*float64)(unsafe.Add(a, uint32(l2)))
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f7 == 7 {
		goto aE
	}
	w = bd
aF:
	if w == 0 {
		x = bd
		goto aG
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dY
aG:
	if x == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+3106752+x<<2&28)))
	if int32(uint32(af)>>16) != x {
		goto w
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	be = c + dZ
	bf = af & 65535
	bg = bf << 3
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f8
	je = *(*float64)(unsafe.Add(a, uint32(be+bg+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = je
aH:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = au
	cr = 4688377779098484736
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = au
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gb
	Fn9870(m, b+2048, b+1264, b+1248, b+1232)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(ct+-1) {
		goto aI
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		goto h
	}
x:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gk
	bk = 0
	jg = *(*float64)(unsafe.Add(a, uint32(l2)))
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gl == 7 {
		goto aJ
	}
	y = bk
aK:
	if y == 0 {
		z = bk
		goto aL
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = d5
aL:
	if z == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+3106824+z<<2&28)))
	if int32(uint32(ag)>>16) != z {
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bl = c + d6
	bm = ag & 65535
	bn = bm << 3
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gm
	jh = *(*float64)(unsafe.Add(a, uint32(bl+bn+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jh
aM:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gt
	Fn9870(m, b+2224, b+1136, b+1120, b+1104)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gv
aN:
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if d9 == 0 {
		goto aO
	}
	cw = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cw
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cx
	gw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cx
	Fn9303(m, b+2384, b+1088, b+1072, -378767545)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l0)))
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gC
	Fn9870(m, b+2416, b+1056, b+1040, b+1024)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
aP:
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gM
	bp = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l2)))
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gN == 7 {
		goto aQ
	}
	C = bp
aR:
	if C == 0 {
		D = bp
		goto aS
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = ed
aS:
	if D == 0 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+3106896+D<<2&28)))
	if int32(uint32(ah)>>16) != D {
		goto z
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bq = c + ee
	br = ah & 65535
	bs = br << 3
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gO
	jj = *(*float64)(unsafe.Add(a, uint32(bq+bs+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jj
aT:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = az
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gU
	Fn9870(m, b+1968, b+944, b+928, b+912)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(cz+-1) {
		goto aU
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		e = g
		goto b
	}
A:
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gY
	bt = 0
	jk = *(*float64)(unsafe.Add(a, uint32(l2)))
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gZ == 7 {
		goto aV
	}
	E = bt
aW:
	if E == 0 {
		F = bt
		goto aX
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = ei
aX:
	if F == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[7])))
	if int32(uint32(ai)>>16) != F {
		goto B
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bu = c + ej
	bv = ai & 65535
	bw = bv << 3
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = g0
	jl = *(*float64)(unsafe.Add(a, uint32(bu+bw+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jl
aY:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aB
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g6
	Fn9870(m, b+2224, b+864, b+848, b+832)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto d
an:
	if co == 0 {
		goto q
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fY
	dT = Fn10003(m, b+1344)
	a = m.M
	if dT == 0 {
		goto q
	}
	goto p
aA:
	u = base.I32_trunc_sat_f64_u(jb)
	goto aB
v:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f2
	Fn9162(m, b+2224, b+1328, 269600, 3106680)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto aD
aE:
	w = base.I32_trunc_sat_f64_u(jd)
	goto aF
w:
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ga
	Fn9162(m, b+2224, b+1280, 245184, 3106752)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto aH
h:
	if k&4294967295 != 4 {
		goto aZ
	}
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cu
	cv = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cv
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cu
	Fn9070(m, b+2368, 6, b+1184, b+1168)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	aL = jf
a0:
	dg = float64(0)
	if base.F64_gt(aL, dg)|base.F64_lt(aL, dg) != 1 {
		goto aN
	}
	goto x
aI:
	if ct == 0 {
		goto h
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ge
	d2 = Fn10003(m, b+1216)
	a = m.M
	if d2 != 0 {
		goto x
	}
	goto h
aZ:
	if k == 1 {
		bh = l5
		goto a1
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gi
	Fn9067(m, b+2224, b+1200)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bh = b + 2224
a1:
	i = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto a2
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	df = base.F64_convert_i32_u(bj & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = df
	aL = df
	goto a0
a2:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bi = 0
		goto a4
	}
	dd = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), dd)), i)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto a5
	}
	de = aK
a6:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(de))
a4:
	bj = bi
	goto a3
a5:
	de = base.F64_add(aK, dd)
	goto a6
aJ:
	y = base.I32_trunc_sat_f64_u(jg)
	goto aK
y:
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gp
	Fn9162(m, b+2224, b+1152, 269752, 3106824)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto aM
aO:
	A = Fn10049(m, l, 72)
	a = m.M
	B = c + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gH
	Fn10109(m, A, bo, b+1008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(A)
	gI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gI
	Fn9301(m, b+2224, b+992, b+976)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aP
aQ:
	C = base.I32_trunc_sat_f64_u(ji)
	goto aR
z:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gQ
	Fn9162(m, b+2224, b+960, 269784, 3106896)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aT
aU:
	if cz == 0 {
		goto A
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gW
	eh = Fn10003(m, b+896)
	a = m.M
	if eh != 0 {
		e = g
		goto b
	}
	goto A
aV:
	E = base.I32_trunc_sat_f64_u(jk)
	goto aW
B:
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g2
	Fn9162(m, b+2224, b+880, 268080, 3106968)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto aY
ao:
	if k == 1 {
		bz = l5
		goto a7
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hc
	Fn9067(m, b+2224, b+816)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bz = b + 2224
a7:
	j = *(*float64)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	dl = base.F64_convert_i32_u(bB & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = dl
	aN = dl
	goto ap
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bA = 0
		goto ba
	}
	dj = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), dj)), j)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto bb
	}
	dk = aM
bc:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dk))
ba:
	bB = bA
	goto a9
bb:
	dk = base.F64_add(aM, dj)
	goto bc
r:
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hi
	bC = 0
	jn = *(*float64)(unsafe.Add(a, uint32(l2)))
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hj == 7 {
		goto bd
	}
	G = bC
be:
	if G == 0 {
		H = bC
		goto bf
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = eq
bf:
	if H == 0 {
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+3107040+H<<2&28)))
	if int32(uint32(aj)>>16) != H {
		goto C
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bD = c + er
	bE = aj & 65535
	bF = bE << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hk
	jo = *(*float64)(unsafe.Add(a, uint32(bD+bF+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jo
bg:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aC
	cF = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hn
	Fn9870(m, b+1904, b+704, b+688, b+672)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(cH+-1) {
		goto bh
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto D
	}
	goto c
aq:
	if cE == 0 {
		goto c
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hg
	ep = Fn10003(m, b+736)
	a = m.M
	if ep == 0 {
		goto c
	}
	goto r
bd:
	G = base.I32_trunc_sat_f64_u(jn)
	goto be
C:
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hm
	Fn9162(m, b+2224, b+720, 245184, 3107040)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto bg
D:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hs
	bG = 0
	jp = *(*float64)(unsafe.Add(a, uint32(l2)))
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ht == 7 {
		goto bi
	}
	I = bG
bj:
	if I == 0 {
		J = bG
		goto bk
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = ev
bk:
	if J == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+3107112+J<<2&28)))
	if int32(uint32(ak)>>16) != J {
		goto E
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bH = c + ew
	bI = ak & 65535
	bJ = bI << 3
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hu
	jq = *(*float64)(unsafe.Add(a, uint32(bH+bJ+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jq
bl:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(l1)
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+144)))
	jr = *(*float64)(unsafe.Add(a, uint32(aW)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hx
	Fn10157(m, b+2304, b+624, 238064, 3107184)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hz
	bK = 0
	js = *(*float64)(unsafe.Add(a, uint32(l2)))
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hA == 7 {
		goto bm
	}
	K = bK
bn:
	if K == 0 {
		L = bK
		goto bo
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = ez
bo:
	if L == 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+3107256+L<<2&28)))
	if int32(uint32(al)>>16) != L {
		goto F
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bL = c + eA
	bM = al & 65535
	bN = bM << 3
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hB
	jt = *(*float64)(unsafe.Add(a, uint32(bL+bN+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jt
bp:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cL
	Fn10157(m, b+2256, b+592, 262944, 3107328)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hG
	Fn9876(m, b+2224, b+576, b+560, b+544, b+528)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto c
bh:
	if cH == 0 {
		goto c
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hq
	eu = Fn10003(m, b+656)
	a = m.M
	if eu == 0 {
		goto c
	}
	goto D
bi:
	I = base.I32_trunc_sat_f64_u(jp)
	goto bj
E:
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hw
	Fn9162(m, b+2224, b+640, 245448, 3107112)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto bl
bm:
	K = base.I32_trunc_sat_f64_u(js)
	goto bn
F:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hD
	Fn9162(m, b+2224, b+608, 245536, 3107256)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto bp
ar:
	N = base.I32_trunc_sat_f64_u(ju)
	goto as
t:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hS
	jv = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	eG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jv))+12))
	if eG == 0 {
		goto bq
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cQ
	Fn10157(m, b+2352, b+464, 111680, 3107400)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hU
	if N != 0 {
		goto br
	}
	P = 0
bs:
	if P == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+3107472+P<<2&28)))
	if int32(uint32(am)>>16) != P {
		goto G
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bO = c + eJ
	bP = am & 65535
	bQ = bP << 3
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hV
	jw = *(*float64)(unsafe.Add(a, uint32(bO+bQ+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jw
bt:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cS
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hZ
	Fn9881(m, b+2288, b+432, b+416)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h5
	Fn9870(m, b+2224, b+400, b+384, b+368)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h7
	goto s
at:
	if cP == 0 {
		goto g
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hQ
	eF = Fn10003(m, b+480)
	a = m.M
	if eF == 0 {
		goto g
	}
	goto t
bq:
	if N != 0 {
		goto bu
	}
	Q = 0
bv:
	if Q == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+3107544+Q<<2&28)))
	if int32(uint32(an)>>16) != Q {
		goto H
	}
	eO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bR = c + eO
	bS = an & 65535
	bT = bS << 3
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h8
	jx = *(*float64)(unsafe.Add(a, uint32(bR+bT+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jx
bw:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cU
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ic
	Fn9881(m, b+2224, b+336, b+320)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ie
	R = Fn10049(m, l, 72)
	a = m.M
	S = c + R
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R + 16
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ih
	Fn10109(m, R, bU, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(R)
	cW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ik
	Fn9301(m, b+2224, b+288, b+272)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = im
	goto s
br:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	P = eI
	goto bs
G:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hX
	Fn9162(m, b+2224, b+448, 269808, 3107472)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bt
bu:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	Q = eN
	goto bv
H:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ia
	Fn9162(m, b+2224, b+352, 269808, 3107544)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto bw
au:
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iM
	bZ = 0
	jB = *(*float64)(unsafe.Add(a, uint32(l2)))
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iN == 7 {
		goto bx
	}
	V = bZ
by:
	if V == 0 {
		W = bZ
		goto bz
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = eZ
bz:
	if W == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+3107760+W<<2&28)))
	if int32(uint32(ap)>>16) != W {
		goto I
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	b0 = c + e0
	b1 = ap & 65535
	b2 = b1 << 3
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iO
	jC = *(*float64)(unsafe.Add(a, uint32(b0+b2+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jC
J:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iW
	Fn9876(m, b+2336, b+96, b+80, b+64, b+48)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	X = Fn10049(m, l, 72)
	a = m.M
	Y = c + X
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 2
	b3 = 16
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = X + b3
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iY
	Fn10109(m, X, b4, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(X)
	iZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iZ
	Fn9301(m, b+2224, b+b3, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = i3
	e = g
	goto b
av:
	T = base.I32_trunc_sat_f64_u(jz)
	goto aw
u:
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iy
	Fn9162(m, b+2224, b+240, 269832, 3107688)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto ay
bx:
	V = base.I32_trunc_sat_f64_u(jB)
	goto by
I:
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iQ
	Fn9162(m, b+2224, b+112, 269832, 3107760)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto J
	goto J
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dY, b, dZ, d0, c, a1, p, f, a2, d1, d2, ac, ad, a3, a4, l int32
	var n, d3, a5, d4, d5, a6, a7, a8, d6, d7, a9, ba, bb, bc, q, d8 int32
	var r, ae, d9, bd, be, bf, ea, eb, ec, ed, ee, ef, bg, bh, bi, bj int32
	var s, eg, t, af, eh, bk, bl, bm, ei, bn, bo, ej, bp, u, ek, v int32
	var ag, el, bq, br, bs, em, en, eo, ep, eq, bt, w, er, x, ah, es int32
	var bu, bv, bw, et, eu, ev, ew, bx, y, ex, z, ai, ey, by, bz, bA int32
	var ez, eA, bB, A, eB, B, aj, eC, bC, bD, bE, eD, eE, bF, C, eF int32
	var D, ak, eG, bG, bH, bI, eH, eI, eJ, bJ, E, eK, F, al, eL, bK int32
	var bL, bM, eM, eN, eO, eP, eQ, eR, eS, o, eT, G, eU, bN, H, eV int32
	var I, am, eW, bO, bP, bQ, eX, eY, eZ, e0, bR, J, e1, K, an, e2 int32
	var bS, bT, bU, e3, e4, bV, bW, e5, bX, L, e6, N, ao, e7, bY, bZ int32
	var b0, e8, e9, fa, fb, b1, O, fc, P, ap, fd, b2, b3, b4, fe, ff int32
	var fg, b5, Q, fh, R, aq, fi, b6, b7, b8, fj, fk, b9, S, fl, T int32
	var ar, fm, ca, cb, cc, fn, fo, fp, fq, fr, U, fs, V, as, ft, cd int32
	var ce, cf, fu, fv, fw, cg, W, fx, X, at, fy, ch, ci, cj, fz, fA int32
	var fB, fC, fD, ck, cl, cm, cn, Y, fE, Z, au, fF, co, cp, cq, fG int32
	var fH, cr, aa, fI, ab, av, fJ, cs, ct, cu, fK, fL, fM, fN int32
	var d, cv, aw, cw, cx, cy, fO, fP, fQ, fR, cz, cA, fS, fT, fU, fV int64
	var fW, fX, cB, cC, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ax, ay, ga, gb, gc, gd, ge, gf, cD, cE, gg, gh, cF, gi, gj, cG int64
	var cH, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, cI, cJ, cK int64
	var gx, gy, gz, gA, gB, cL, cM, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, cN, cO, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, az int64
	var aA, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, cP, cQ, cR int64
	var cS, ha, hb, hc, hd, cT, he, cU, cV, hf, hg, hh, hi, hj, hk, hl int64
	var hm, aB, aC, cW, cX, cY, cZ, hn, ho, hp, hq, hr, hs, aD, aE, c0 int64
	var c1, ht, hu, hv, hw, aF, hx, c2, hy, hz, hA, hB, c3, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, c4, c5, c6, c7, c8, hL, hM, hN, hO, hP int64
	var hQ, aG, aH, aI, aJ, c9, hR, hS, hT, hU, hV, hW, hX, hY, hZ, da int64
	var db, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, dc, dd, de int64
	var df, ic, id, ie, ig, ih, ii, ij, ik, aK, aL, dg, dh, il, im, in int64
	var io, ip, iq, ir, is, it, iu, di, dj, dk, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, dl, dm, dn, do, iE, iF, iG, iH, iI, iJ, dp, dq, dr int64
	var ds, iK, iL, dt, du, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, aM, aN, iY, iZ, i0, i1, i2, i3, i4, i5, dv, i6, i7, i8, i9 int64
	var ja, jb, jc int64
	var jd, je, jf, g, dw, aO, dx, e, aP, aQ, jg, h, dy, aR, dz, dA float64
	var aS, aT, dB, jh, i, dC, aU, dD, aV, aW, dE, ji, jj, dF, dG, jk float64
	var j, dH, aX, dI, dJ, aY, dK, jl, jm, jn, jo, jp, dL, jq, jr, js float64
	var jt, ju, jv, jw, jx, jy, jz, dM, dN, dO, dP, dQ, jA, jB, dR, dS float64
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, dT float64
	var jR, k, dU, aZ, dV, dW, a0, dX, jS, jT, jU, jV float64
	dY = m.G0
	b = dY - 4032
	m.G0 = b
	if 33030144 <= uint32(b+1968) {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dZ-(b+1968)) < 131073 {
		goto f
	}
	Fn8678(m, b+1968)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = 3
	p = Fn10114(m, l1, a1)
	a = m.M
	f = c + p
	jd = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = jd
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(cv)
	if uint32(base.I32_wrap_i64(cv)) < uint32(a1) {
		goto E
	}
	Fn10056(m, p)
	a = m.M
E:
	je = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = je
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto F
	}
	Fn10056(m, p)
	a = m.M
F:
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a2 = base.I32_wrap_i64(cw)
	if a2 != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	ac = l4
	ad = 1
g:
	g = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
I:
	l = ad
	n = 0
	e = base.F64_convert_i32_u(a4 & 1)
J:
	d3 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(d3)
	aP = float64(0)
	a5 = base.F64_gt(e, aP) | base.F64_lt(e, aP)
	if a5 != 0 {
		goto K
	}
	aQ = aP
L:
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aQ
	if a5 != 1 {
		goto M
	}
	if n == 0 {
		goto N
	}
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cz
	cA = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cA
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cz
	Fn9070(m, b+1920, 6, b+1520, b+1504)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aS = jg
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 0 {
		goto P
	}
	dB = float64(1)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = dB
M:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fX
	if n == 0 {
		goto R
	}
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cB
	cC = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cC
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fY
	Fn9070(m, b+4016, 6, b+1472, b+1456)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f1
	jh = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aV = jh
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 2
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f5
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 0 {
		goto T
	}
	dE = aW
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = dE
	bc = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f6 == 7 {
		goto V
	}
	q = bc
W:
	if q == 0 {
		r = bc
		goto X
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = d8
X:
	if r == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[8])))
	if int32(uint32(ae)>>16) != r {
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bd = c + d9
	be = ae & 65535
	bf = be << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = f7
	jj = *(*float64)(unsafe.Add(a, uint32(bd+bf+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jj
Y:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ay
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gf
	Fn9876(m, b+4016, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cD
	cE = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cE
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cE
	Fn9906(m, b+1712, b+1360, b+1344)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(cF+-1) {
		goto Z
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto i
	}
c:
	dL = float64(0)
	if base.F64_gt(e, dL)|base.F64_lt(e, dL) != 1 {
		goto aa
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gT
	bt = 0
	jq = *(*float64)(unsafe.Add(a, uint32(l2)))
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gU == 7 {
		goto ab
	}
	w = bt
ac:
	if w == 0 {
		x = bt
		goto ad
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = er
ad:
	if x == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[9])))
	if int32(uint32(ah)>>16) != x {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bu = c + es
	bv = ah & 65535
	bw = bv << 3
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = gV
	jr = *(*float64)(unsafe.Add(a, uint32(bu+bw+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jr
ae:
	az = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g1
	Fn9870(m, b+1856, b+1072, b+1056, b+1040)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if ev == 0 {
		goto af
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g5
	Fn9166(m, b+1840, b+1024, 111736, b+1008, 3423912, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
aa:
	bx = 0
	js = *(*float64)(unsafe.Add(a, uint32(l2)))
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g6 == 7 {
		goto ag
	}
	y = bx
ah:
	if y == 0 {
		z = bx
		goto ai
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ex
ai:
	if z == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[10])))
	if int32(uint32(ai)>>16) != z {
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	by = c + ey
	bz = ai & 65535
	bA = bz << 3
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = g7
	jt = *(*float64)(unsafe.Add(a, uint32(by+bA+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jt
aj:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cP
	Fn10157(m, b+4016, b+976, 263368, 3424056)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cR
	bB = 0
	ju = *(*float64)(unsafe.Add(a, uint32(l2)))
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ha == 7 {
		goto ak
	}
	A = bB
al:
	if A == 0 {
		B = bB
		goto am
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eB
am:
	if B == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[11])))
	if int32(uint32(aj)>>16) != B {
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bC = c + eC
	bD = aj & 65535
	bE = bD << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hb
	jv = *(*float64)(unsafe.Add(a, uint32(bC+bE+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jv
an:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cT
	he = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = he
	if base.I32_wrap_i64(cT) == 0 {
		goto ao
	}
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cU
	cV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cV
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cV
	Fn9166(m, b+4016, b+944, 263368, b+928, 3424200, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hi
	bF = 0
	jw = *(*float64)(unsafe.Add(a, uint32(l2)))
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hj == 7 {
		goto ap
	}
	C = bF
aq:
	if C == 0 {
		D = bF
		goto ar
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = eF
ar:
	if D == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[12])))
	if int32(uint32(ak)>>16) != D {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bG = c + eG
	bH = ak & 65535
	bI = bH << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hk
	jx = *(*float64)(unsafe.Add(a, uint32(bG+bI+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jx
as:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aB
	Fn10157(m, b+1888, b+896, 214544, 3424344)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cW = 4647732407632396288
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cW
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cY
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ho
	Fn9870(m, b+4016, b+880, b+864, b+848)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bJ = 0
	jy = *(*float64)(unsafe.Add(a, uint32(l2)))
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hp == 7 {
		goto at
	}
	E = bJ
au:
	if E == 0 {
		F = bJ
		goto av
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eK
av:
	if F == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[13])))
	if int32(uint32(al)>>16) != F {
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bK = c + eL
	bL = al & 65535
	bM = bL << 3
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hq
	jz = *(*float64)(unsafe.Add(a, uint32(bK+bM+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jz
aw:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aD
	Fn10157(m, b+4016, b+816, 214544, 3424488)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c0
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hw
	Fn10157(m, b+4016, b+800, 135192, 3424560)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aF
	hx = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hx
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(c2+-1) {
		goto ax
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) != 1 {
		goto d
	}
ay:
	o = 2
az:
	if 1 < uint64(aF+-1) {
		goto aA
	}
	dP = float64(0)
	if base.F64_gt(dM, dP)|base.F64_lt(dM, dP) == 1 {
		goto o
	}
	G = o
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(G)
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c3
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c3
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hG
	Fn9870(m, b+4016, b+752, b+736, b+720)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dQ = float64(0)
	if base.F64_gt(e, dQ)|base.F64_lt(e, dQ) != 0 {
		goto b
	}
	bN = 0
	jA = *(*float64)(unsafe.Add(a, uint32(l2)))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hH == 7 {
		goto aB
	}
	H = bN
aC:
	if H == 0 {
		I = bN
		goto aD
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eV
aD:
	if I == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[14])))
	if int32(uint32(am)>>16) != I {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bO = c + eW
	bP = am & 65535
	bQ = bP << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hI
	jB = *(*float64)(unsafe.Add(a, uint32(bO+bQ+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jB
aE:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c4
	Fn10157(m, b+4016, b+688, 97528, 3424704)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c6
	Fn1479(m, b+4016, b+672)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if 1 < uint64(c8+-1) {
		goto aF
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) == 1 {
		goto q
	}
b:
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ig
	b5 = 0
	jJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ih == 7 {
		goto aG
	}
	Q = b5
aH:
	if Q == 0 {
		R = b5
		goto aI
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = fh
aI:
	if R == 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[15])))
	if int32(uint32(aq)>>16) != R {
		goto r
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	b6 = c + fi
	b7 = aq & 65535
	b8 = b7 << 3
	ii = int64(*(*uint8)(unsafe.Add(a, uint32(b6+b7+b8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ii
	jK = *(*float64)(unsafe.Add(a, uint32(b6+b8+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jK
aJ:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aK
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dg
	dh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dh
	Fn9876(m, b+4016, b+400, b+384, b+368, b+352)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iq
	b9 = 0
	jL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ir == 7 {
		goto aK
	}
	S = b9
aL:
	if S == 0 {
		T = b9
		goto aM
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = fl
aM:
	if T == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[16])))
	if int32(uint32(ar)>>16) != T {
		goto s
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	ca = c + fm
	cb = ar & 65535
	cc = cb << 3
	is = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = is
	jM = *(*float64)(unsafe.Add(a, uint32(ca+cc+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jM
aN:
	di = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = di
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[17]))
	fq = Fn10113(m, fp+2118, p)
	a = m.M
	dk = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dk
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(fq)
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ix
	Fn9870(m, b+4016, b+320, b+304, b+288)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jN = *(*float64)(unsafe.Add(a, uint32(l2)))
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iA == 7 {
		goto aO
	}
	U = 0
aP:
	if U == 0 {
		V = fo
		goto aQ
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = fs
aQ:
	if V == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[18])))
	if int32(uint32(as)>>16) != V {
		goto t
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cd = c + ft
	ce = as & 65535
	cf = ce << 3
	iB = int64(*(*uint8)(unsafe.Add(a, uint32(cd+ce+cf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = iB
	jO = *(*float64)(unsafe.Add(a, uint32(cd+cf+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jO
aR:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dl
	Fn10157(m, b+4016, b+256, 214584, 3425496)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dn
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iF
	Fn9881(m, b+4016, b+240, b+224)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cg = 0
	jP = *(*float64)(unsafe.Add(a, uint32(l2)))
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iG == 7 {
		goto aS
	}
	W = cg
aT:
	if W == 0 {
		X = cg
		goto aU
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = fx
aU:
	if X == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[19])))
	if int32(uint32(at)>>16) != X {
		goto u
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	ch = c + fy
	ci = at & 65535
	cj = ci << 3
	iH = int64(*(*uint8)(unsafe.Add(a, uint32(ch+ci+cj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = iH
	jQ = *(*float64)(unsafe.Add(a, uint32(ch+cj+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jQ
aV:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dp
	Fn10157(m, b+4016, b+192, 214584, 3425640)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dr
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iL
	Fn9881(m, b+4016, b+176, b+160)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dT = float64(0)
	if base.F64_gt(e, dT)|base.F64_lt(e, dT) != 1 {
		goto v
	}
	if n == 0 {
		goto aW
	}
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dt
	du = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = du
	iM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iM
	Fn9070(m, b+4016, 6, b+128, b+112)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iP
	jR = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	a0 = jR
aX:
	dX = float64(0)
	if base.F64_gt(a0, dX)|base.F64_lt(a0, dX) != 0 {
		goto v
	}
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iT
	cn = 0
	jS = *(*float64)(unsafe.Add(a, uint32(l2)))
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iU == 7 {
		goto aY
	}
	Y = cn
aZ:
	if Y == 0 {
		Z = cn
		goto a0
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = fE
a0:
	if Z == 0 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[20])))
	if int32(uint32(au)>>16) != Z {
		goto w
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	co = c + fF
	cp = au & 65535
	cq = cp << 3
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = iV
	jT = *(*float64)(unsafe.Add(a, uint32(co+cq+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jT
a1:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i1
	Fn9870(m, b+4016, b+80, b+64, b+48)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
v:
	cr = 0
	jU = *(*float64)(unsafe.Add(a, uint32(l2)))
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i2 == 7 {
		goto a2
	}
	aa = cr
a3:
	if aa == 0 {
		ab = cr
		goto a4
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = fI
a4:
	if ab == 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[21])))
	if int32(uint32(av)>>16) != ab {
		goto x
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cs = c + fJ
	ct = av & 65535
	cu = ct << 3
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = i3
	jV = *(*float64)(unsafe.Add(a, uint32(cs+cu+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jV
y:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dv
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = i6
	if base.I32_wrap_i64(dv) == 0 {
		goto a5
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ja
	Fn9166(m, b+4016, b+16, 263368, b, 3425856, 1)
	a = m.M
	fL = m.ExcPending
	if fL == 0 {
		jb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jb
		jc = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = jc
		m.G0 = b + 4032
		return
	}
a:
	return
G:
	if a2 != 4 {
		goto a6
	}
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cx
	cy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cy
	fO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cx
	Fn9070(m, b+1952, 6, b+1568, b+1552)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	l = 0
	n = 1
	e = jf
	goto J
a6:
	if cw == 1 {
		ac = l4
		ad = 1
		goto g
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fR
	Fn9067(m, b+4016, b+1584)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ac = b + 4016
	ad = 0
	goto g
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		a3 = 0
		goto a7
	}
	dw = float64(4.294967296e+09)
	aO = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), dw)), g)
	if base.F64_lt(aO, float64(0)) != 0 {
		goto a8
	}
	dx = aO
a9:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dx))
a7:
	a4 = a3
	goto I
a8:
	dx = base.F64_add(aO, dw)
	goto a9
K:
	aQ = float64(1)
	goto L
N:
	if l != 0 {
		a6 = l4
		goto ba
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fV
	Fn9067(m, b+4016, b+1536)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a6 = b + 4016
ba:
	h = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	dA = base.F64_convert_i32_u(a8 & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = dA
	aS = dA
	goto O
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		a7 = 0
		goto bd
	}
	dy = float64(4.294967296e+09)
	aR = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), dy)), h)
	if base.F64_lt(aR, float64(0)) != 0 {
		goto be
	}
	dz = aR
bf:
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dz))
bd:
	a8 = a7
	goto bc
be:
	dz = base.F64_add(aR, dy)
	goto bf
P:
	dB = aT
	goto Q
R:
	if l != 0 {
		a9 = l4
		goto bg
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f3
	Fn9067(m, b+4016, b+1488)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	a9 = b + 4016
bg:
	i = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
bi:
	aV = base.F64_convert_i32_u(bb & 8)
	goto S
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ba = 0
		goto bj
	}
	dC = float64(4.294967296e+09)
	aU = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), dC)), i)
	if base.F64_lt(aU, float64(0)) != 0 {
		goto bk
	}
	dD = aU
bl:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dD))
bj:
	bb = ba
	goto bi
bk:
	dD = base.F64_add(aU, dC)
	goto bl
T:
	dE = float64(1)
	goto U
V:
	q = base.I32_trunc_sat_f64_u(ji)
	goto W
h:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f9
	Fn9162(m, b+4016, b+1440, 244592, 3423408)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto Y
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn10017(m, 42, 96824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if n == 0 {
		goto bn
	}
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cG
	cH = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cH
	gk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gk
	Fn9070(m, b+4016, 6, b+1296, b+1280)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gn
	jk = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aY = jk
bo:
	dK = float64(0)
	if base.F64_gt(aY, dK)|base.F64_lt(aY, dK) != 1 {
		goto bp
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gs
	bj = 0
	jl = *(*float64)(unsafe.Add(a, uint32(l2)))
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gt == 7 {
		goto bq
	}
	s = bj
br:
	if s == 0 {
		t = bj
		goto bs
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = eg
bs:
	if t == 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[22])))
	if int32(uint32(af)>>16) != t {
		goto z
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bk = c + eh
	bl = af & 65535
	bm = bl << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = gu
	jm = *(*float64)(unsafe.Add(a, uint32(bk+bm+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jm
bt:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(bn)
	bo = c + bn
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+144)))
	jn = *(*float64)(unsafe.Add(a, uint32(bo)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cK
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gx
	Fn10157(m, b+1824, b+1248, 235032, 3423552)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bp = 0
	jo = *(*float64)(unsafe.Add(a, uint32(l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gy == 7 {
		goto bu
	}
	u = bp
bv:
	if u == 0 {
		v = bp
		goto bw
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ek
bw:
	if v == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[23])))
	if int32(uint32(ag)>>16) != v {
		goto A
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bq = c + el
	br = ag & 65535
	bs = br << 3
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = gz
	jp = *(*float64)(unsafe.Add(a, uint32(bq+bs+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jp
bx:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cL
	Fn10157(m, b+1792, b+1216, 262944, 3423696)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gE
	Fn9876(m, b+4016, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
bp:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gL
	Fn9907(m, b+4016, b+1136)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if aw&4294967295 == 0 {
		goto bm
	}
	cN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cN
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cO
	gM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gM
	Fn9166(m, b+4016, b+1120, 135192, b+1104, 3423768, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gP
	goto c
Z:
	if cF == 0 {
		goto c
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gj
	ed = Fn10003(m, b+1328)
	a = m.M
	if ed == 0 {
		goto c
	}
	goto i
bn:
	if l != 0 {
		bg = l4
		goto by
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gq
	Fn9067(m, b+4016, b+1312)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bg = b + 4016
by:
	j = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	dJ = base.F64_convert_i32_u(bi & 16)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = dJ
	aY = dJ
	goto bo
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bh = 0
		goto bB
	}
	dH = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), dH)), j)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto bC
	}
	dI = aX
bD:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
bB:
	bi = bh
	goto bA
bC:
	dI = base.F64_add(aX, dH)
	goto bD
bq:
	s = base.I32_trunc_sat_f64_u(jl)
	goto br
z:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gw
	Fn9162(m, b+4016, b+1264, 245448, 3423480)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bt
bu:
	u = base.I32_trunc_sat_f64_u(jo)
	goto bv
A:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gB
	Fn9162(m, b+4016, b+1232, 245536, 3423624)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto bx
ab:
	w = base.I32_trunc_sat_f64_u(jq)
	goto ac
j:
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gX
	Fn9162(m, b+4016, b+1088, 295040, 3423840)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto ae
ag:
	y = base.I32_trunc_sat_f64_u(js)
	goto ah
k:
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g9
	Fn9162(m, b+4016, b+992, 245536, 3423984)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aj
ak:
	A = base.I32_trunc_sat_f64_u(ju)
	goto al
l:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hd
	Fn9162(m, b+4016, b+960, 245536, 3424128)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto an
ap:
	C = base.I32_trunc_sat_f64_u(jw)
	goto aq
m:
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hm
	Fn9162(m, b+4016, b+912, 268120, 3424272)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto as
at:
	E = base.I32_trunc_sat_f64_u(jy)
	goto au
n:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hs
	Fn9162(m, b+4016, b+832, 268136, 3424416)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aw
d:
	o = 0
	goto az
ax:
	if c2 == 0 {
		goto d
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hz
	eP = Fn10003(m, b+784)
	a = m.M
	if eP != 0 {
		goto ay
	}
	goto d
o:
	G = o | 1
	goto e
aA:
	if aF == 0 {
		G = o
		goto e
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hB
	eT = Fn10003(m, b+768)
	a = m.M
	if eT == 0 {
		G = o
		goto e
	}
	goto o
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn10017(m, 42, 96824)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	H = base.I32_trunc_sat_f64_u(jA)
	goto aC
p:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hK
	Fn9162(m, b+4016, b+704, 245536, 3424632)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto aE
q:
	bR = 0
	jC = *(*float64)(unsafe.Add(a, uint32(l2)))
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hN == 7 {
		goto bF
	}
	J = bR
bG:
	if J == 0 {
		K = bR
		goto bH
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = e1
bH:
	if K == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[24])))
	if int32(uint32(an)>>16) != K {
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bS = c + e2
	bT = an & 65535
	bU = bT << 3
	hO = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hO
	jD = *(*float64)(unsafe.Add(a, uint32(bS+bU+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jD
bI:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	Fn10157(m, b+4016, b+624, 214544, 3424848)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 37
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(bV)
	bW = c + bV
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+1120)))
	jE = *(*float64)(unsafe.Add(a, uint32(bW)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c9
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hT
	Fn9870(m, b+4016, b+608, b+592, b+576)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hV
	bX = 0
	jF = *(*float64)(unsafe.Add(a, uint32(l2)))
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hW == 7 {
		goto bJ
	}
	L = bX
bK:
	if L == 0 {
		N = bX
		goto bL
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = e6
bL:
	if N == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[25])))
	if int32(uint32(ao)>>16) != N {
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bY = c + e7
	bZ = ao & 65535
	b0 = bZ << 3
	hX = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hX
	jG = *(*float64)(unsafe.Add(a, uint32(bY+b0+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jG
bM:
	da = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = da
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h1
	Fn9881(m, b+4016, b+544, b+528)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = h3
	fa = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if fa == 0 {
		goto bE
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h7
	Fn9166(m, b+1872, b+512, 111736, b+496, 3424992, 1)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	b1 = 0
	jH = *(*float64)(unsafe.Add(a, uint32(l2)))
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h8 == 7 {
		goto bN
	}
	O = b1
bO:
	if O == 0 {
		P = b1
		goto bP
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = fc
bP:
	if P == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[26])))
	if int32(uint32(ap)>>16) != P {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	b2 = c + fd
	b3 = ap & 65535
	b4 = b3 << 3
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = h9
	jI = *(*float64)(unsafe.Add(a, uint32(b2+b4+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = jI
bQ:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	Fn10157(m, b+4016, b+464, 214584, 3425136)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = de
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = id
	Fn9881(m, b+4016, b+448, b+432)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto b
aF:
	if c8 == 0 {
		goto b
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hM
	e0 = Fn10003(m, b+656)
	a = m.M
	if e0 == 0 {
		goto b
	}
	goto q
bF:
	J = base.I32_trunc_sat_f64_u(jC)
	goto bG
B:
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hQ
	Fn9162(m, b+4016, b+640, 268152, 3424776)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bI
bJ:
	L = base.I32_trunc_sat_f64_u(jF)
	goto bK
C:
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hZ
	Fn9162(m, b+4016, b+560, 295040, 3424920)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto bM
bN:
	O = base.I32_trunc_sat_f64_u(jH)
	goto bO
D:
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ib
	Fn9162(m, b+4016, b+480, 268152, 3425064)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto bQ
aG:
	Q = base.I32_trunc_sat_f64_u(jJ)
	goto aH
r:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ik
	Fn9162(m, b+4016, b+416, 280832, 3425208)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto aJ
aK:
	S = base.I32_trunc_sat_f64_u(jL)
	goto aL
s:
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iu
	Fn9162(m, b+4016, b+336, 292560, 3425280)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto aN
aO:
	U = base.I32_trunc_sat_f64_u(jN)
	goto aP
t:
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iD
	Fn9162(m, b+4016, b+272, 268136, 3425424)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto aR
aS:
	W = base.I32_trunc_sat_f64_u(jP)
	goto aT
u:
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iJ
	Fn9162(m, b+4016, b+208, 268120, 3425568)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto aV
aW:
	if l != 0 {
		ck = l4
		goto bR
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iR
	Fn9067(m, b+4016, b+144)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ck = b + 4016
bR:
	k = *(*float64)(unsafe.Add(a, uint32(ck)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto bS
	}
	cm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	dW = base.F64_convert_i32_u(cm & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = dW
	a0 = dW
	goto aX
bS:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		cl = 0
		goto bU
	}
	dU = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), dU)), k)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto bV
	}
	dV = aZ
bW:
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dV))
bU:
	cm = cl
	goto bT
bV:
	dV = base.F64_add(aZ, dU)
	goto bW
aY:
	Y = base.I32_trunc_sat_f64_u(jS)
	goto aZ
w:
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iX
	Fn9162(m, b+4016, b+96, 295064, 3425712)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto a1
a2:
	aa = base.I32_trunc_sat_f64_u(jU)
	goto a3
x:
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i5
	Fn9162(m, b+4016, b+32, 245536, 3425784)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cN, b, cO, cP, d, h, cQ, w, C, cR, e, am, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, an, O, i, ao, c2, c3, ap, c4, P, c5 int32
	var c6, c7, aq, c8, c9, da, ar, j, as, db, dc, dd, de, df, at, Q int32
	var dg, f, au, dh, di, av, dj, R, dk, dl, dm, aw, ax, dn, do, dp int32
	var dq, dr, ds, ay, dt, du, dv, D, dw, az, dx, dy, dz, dA, x, y int32
	var k, dB, aA, aB, S, dC, dD, dE, aC, dF, dG, dH, aD, T, dI, dJ int32
	var dK, aE, dL, dM, dN, dO, dP, aF, dQ, dR, dS, E, dT, aG, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, F, z, d2, aH, U, u, d3, d4, d5, aI int32
	var d6, aJ, d7, d8, d9, ea, eb, ec, ed, ee, ef, aK, eg, aL, eh, ei int32
	var ej, A, G, ek, g, aM, el, em, en, eo, aN, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey int32
	var c, aO, ez, eA, eB, aP, eC, eD, eE, eF, eG, aQ, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, H, aR, aS, aT, eP, V, aU, aV, eQ, eR, eS, eT int64
	var eU, eV, aW, aX, aY, aZ, eW, eX, a0, a1, l, eY, eZ, e0, e1, n int64
	var a2, a3, e2, e3, e4, e5, e6, a4, a5, e7, e8, a6, e9, fa, a7, a8 int64
	var fb, fc, fd, fe, ff, fg, fh, a9, fi, fj, fk, fl, fm, fn, ba, bb int64
	var bc, fo, bd, be, fp, fq, bf, bg, o, fr, fs, ft, fu, p, bh, bi int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bj, bk, bl, fG, fH int64
	var fI, fJ, fK, fL, fM, bm, bn, fN, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, bo, f0, f1, f2, f3, f4, f5, f6, f7, f8, bp, bq int64
	var f9, br, ga, gb, gc, bs, W, X, bt, gd, ge, bu, bv, Y, bw, I int64
	var q, gf, Z, bx, gg, gh, aa, ab, by, bz, gi, gj, gk, gl, bA, bB int64
	var gm, gn, gp, gq, ac, bC, bD, r, bE, bF, gr, gs, bG, bH, gt, gu int64
	var gv, gw, gx, bI, bJ, gy, gz, gA, gB, bK, ad, gC, bL, gD, bM, gE int64
	var bN, bO, bP, gF, gG, gH, gI, gJ, gK, gL, gM, bQ, bR, gN, gO, gP int64
	var J, gQ, gR, gS, gT, gU, gV, bS, gW, gX, gY, K, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, bT, bU, hp, bV, hq, bW, ae, af, bX, hr int64
	var hs, bY, bZ, ag, b0, L, s, ht, ah, b1, hu, hv, b2, b3, hw, hx int64
	var b4, hy, hz, hA, hB, hC, hD, hE, hF, b5, b6, hG, hH, hI, hJ, hK int64
	var hL, b7, b8, hM, hN, b9, ca, hO, hP, hQ, N, hR, t, cb, ai, hS int64
	var cc, hT, hU, cd, ce, cf, cg, hV, hW, hX, hY, ch, ci, cj, ck, hZ int64
	var h0, h1, h2, cl, h3, h4, h5, h6, h7, cm, h8, h9, ia, ib, ic, id int64
	var cn, co, ie, ig, cp, cq, cr, cs, ih, aj, ct, cu, ii, ij, ik, il int64
	var im, in, io, ip, iq, ir, is, it, cv, cw, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, iD, iE, iF, iG, iH int64
	var cx, iI, iJ, iK, iL, cy, cz, v, iM, iN, cA, cB, iO, cC, iP, iQ float64
	var iR, iS, iT, cD, cE, iU, iV, cF, iW, iX, cG, iY, iZ, cH, i0, ak float64
	var i1, i2, cI, i3, i4, i5, i6, i7, i8, i9, cJ, ja, jb, al, jc, cK float64
	var jd, je, cL, cM, B float64
	cN = m.G0
	b = cN - 4720
	m.G0 = b
	if 33030144 <= uint32(b+2672) {
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cO-(b+2672)) < 131073 {
		goto x
	}
	Fn8678(m, b+2672)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	cx = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = cx
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = d + l1
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))))
	iI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aO
	ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aO
	Fn9164(m, b+2256, b+1840, b+1824)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.F64_eq(iJ, float64(0)) != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = cx
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))))
	iK = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aP
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eC
	w = b + 2224
	C = b + 1504
	cR = m.G0
	e = cR - 48
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if am == 6 {
		goto S
	}
	if am != 33 {
		goto T
	}
	eD = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eE
	Fn8721(m, e+32, e+16)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = eG
	Fn8779(m, w, e)
	a = m.M
y:
	m.G0 = e + 48
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(aQ+-1) {
		goto U
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto z
	}
A:
	Fn10017(m, 42, 243456)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn10017(m, 42, 243456)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4720
	return
R:
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))))
	jd = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cl
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = h3
	A = b + 1864
	G = b + 1808
	ek = m.G0
	g = ek - 48
	m.G0 = g
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aM == 6 {
		goto V
	}
	if aM != 33 {
		goto W
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h5
	Fn8721(m, g+32, g+16)
	a = m.M
	h6 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = h7
	Fn8779(m, A, g)
	a = m.M
B:
	m.G0 = g + 48
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	if 1 < uint64(cm+-1) {
		goto X
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1864))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto C
	}
	goto e
S:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	iL = *(*float64)(unsafe.Add(a, uint32(C)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+base.I32_trunc_sat_f64_u(iL))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[31]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(cU)>>4) & 1)
	goto y
T:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto y
z:
	Fn9120(m, b+2592, 4)
	a = m.M
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eK
	Fn10157(m, b+2576, b+1472, 376, 5499024)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eO
	Fn9306(m, b+2256, b+1456, b+1440)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(l5)))
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aR = H + -1
	if 3 < uint64(aR) {
		goto f
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Y
	}
	aS = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(aS) {
		goto Z
	}
	aT = aS
aa:
	V = aT
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = V
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aV
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aV
	Fn9895(m, b+2640, b+1424, b+1408, b+1392, 1, b+2216)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn9120(m, b+2624, 2)
	a = m.M
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eV
	Fn10157(m, b+2256, b+1376, 726568, 5499096)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aW
	Fn9934(m, b+2608, b+1360)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aY
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2616)))
	if aZ == 72 {
		goto ab
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eX
	Fn9115(m, b+2256, b+1344)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a0
	Fn10116(m, b+1328)
	a = m.M
ab:
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	an = base.I32_trunc_sat_f64_u(iM)
	O = d + an
	i = 0
ac:
	if aZ != 72 {
		goto ad
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if ao <= i {
		goto g
	}
	if uint32(ao) <= uint32(i) {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(c2) <= uint32(i) {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+c3+i<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = l
i:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bU
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hp
	if base.I32_wrap_i64(bU) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2200)) = base.F64_convert_i32_u(an)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hq
	Fn9424(m, b+2528, b+304, i)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
af:
	F = i + 1
j:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bW
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = af
	z = base.I32_wrap_i64(af)
	if uint32(z+-80) < 12 {
		b2 = ae
		goto E
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	bX = 0
	if z == 72 {
		L = bX
		goto F
	}
	if z == 195 {
		L = bX
		goto F
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hs
	Fn9115(m, b+2256, b+288)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	Fn10116(m, b+272)
	a = m.M
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	aH = base.I32_trunc_sat_f64_u(i8)
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	b0 = ag & 4294967295
	if b0 != 0 {
		goto G
	}
	if aH != 0 {
		goto G
	}
	L = ag
F:
	if z != 72 {
		b2 = L
		goto E
	}
	U = base.I32_trunc_sat_f64_u(i7)
	u = d + U
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if d3 == 0 {
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if d4 == 0 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+d5)))
	if s == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(s) {
		goto ag
	}
	al = base.F64_reinterpret_i64(s)
	N = 1
H:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = N
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hR
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ed) < 2 {
		goto k
	}
	ee = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ee) <= 1 {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(u)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+ef)+8))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = t
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ai
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hS
	if base.I32_wrap_i64(ai) != 0 {
		cd = ai
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2120)) = base.F64_convert_i32_u(U)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cc
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hT
	Fn9424(m, b+2464, b+240, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	cd = hU
ai:
	jc = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cK = jc
	ce = cd
	cf = L
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = cK
	aL = 0
	cg = cf
ak:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hW
	if cg != 0 {
		goto al
	}
	if aL == 0 {
		goto am
	}
al:
	Fn10117(m)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hY
	Fn9116(m, b+2256, b+64)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
am:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	Fn10157(m, b+2512, b+48, 316032, 5499168)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h2
	Fn9870(m, b+2256, b+32, b+16, b)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	i = F
	goto ac
U:
	if aQ == 0 {
		goto A
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eI
	cV = Fn10003(m, b+1488)
	a = m.M
	if cV == 0 {
		goto A
	}
	goto z
f:
	V = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto D
Y:
	if base.F64_ge(v, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto f
	}
an:
	eP = Fn9997(m, v)
	a = m.M
	V = eP
	goto D
Z:
	aT = 9221120237041090560
	goto aa
h:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bT
	goto i
g:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if e4 != 0 {
		goto ao
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.I32_trunc_sat_f64_u(iO) == 0 {
		goto ap
	}
ao:
	Fn10117(m)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e6
	Fn9116(m, b+2256, b+1280)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
ap:
	Fn9120(m, b+2256, 2)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a4
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e8
	if H == 0 {
		goto aq
	}
	if H != 7 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto I
	}
aq:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a6
ar:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fe
	ar = 3
	Fn9120(m, b+2544, ar)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	j = d + base.I32_trunc_sat_f64_u(cC)
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = iP
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ff)
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = iQ
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(fg)
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = iR
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(fh)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if as != 0 {
		goto as
	}
	db = Fn10115(m, 726592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2072)) = base.F64_convert_i32_u(db)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a9
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fk
	Fn9394(m, b+2256, b+1248, 2483952, b+1232)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
at:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fn
	Fn10157(m, b+2256, b+1216, 726568, 5499312)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ba
	Fn9934(m, b+2256, b+1200)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bc
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fo
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bd
	be = bc & 4294967295
	if be == 72 {
		goto au
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fq
	Fn9115(m, b+2256, b+1184)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bf
	Fn10116(m, b+1168)
	a = m.M
au:
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	at = base.I32_trunc_sat_f64_u(iS)
	Q = d + at
	dg = base.I32_wrap_i64(fl)
	f = 0
J:
	if be != 72 {
		goto av
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au <= f {
		goto m
	}
	if uint32(au) <= uint32(f) {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(dh) <= uint32(f) {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+di+f<<3)))
	if o == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(o) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = o
o:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bq
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = f9
	if base.I32_wrap_i64(bq) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2056)) = base.F64_convert_i32_u(at)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = br
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ga
	Fn9424(m, b+2256, b+896, f)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gc
ax:
	x = b + 2528
	y = f + 1
p:
	bs = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bs
	W = *(*int64)(unsafe.Add(a, uint32(x)+8))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = W
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	k = base.I32_wrap_i64(W)
	if uint32(k+-80) < 12 {
		ab = X
		goto K
	}
	bt = 0
	if k == 72 {
		I = bt
		goto L
	}
	if k == 195 {
		I = bt
		goto L
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ge
	Fn9115(m, b+2256, b+880)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	Fn10116(m, b+864)
	a = m.M
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	aA = base.I32_trunc_sat_f64_u(iY)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	bw = Y & 4294967295
	if bw != 0 {
		goto M
	}
	if aA != 0 {
		goto M
	}
	I = Y
L:
	if k != 72 {
		ab = I
		goto K
	}
	aB = base.I32_trunc_sat_f64_u(cG)
	S = d + aB
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if dC == 0 {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if dD == 0 {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dE)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto ay
	}
	aa = 1
	ak = base.F64_reinterpret_i64(q)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ak
	ac = I
O:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bC
	if k != 72 {
		goto az
	}
	aD = base.I32_trunc_sat_f64_u(cG)
	T = d + aD
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dI) < 2 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dJ) <= 1 {
		goto q
	}
	dK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+dK)+8))
	if r == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(r) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = r
r:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ad
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gC
	if base.I32_wrap_i64(ad) != 0 {
		bN = ad
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1976)) = base.F64_convert_i32_u(aD)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bL
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gD
	Fn9424(m, b+2256, b+672, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bM
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gE
	bN = bM
aB:
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cI = i2
	bO = bN
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = cI
	aF = 0
	bP = ac
aD:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gG
	if bP != 0 {
		goto aE
	}
	if aF == 0 {
		goto aF
	}
aE:
	Fn10117(m)
	a = m.M
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gI
	Fn9116(m, b+2256, b+656)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
aF:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gM
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bR
	Fn10157(m, b+2256, b+640, 726632, 5499384)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gN
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i3
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gO
	i4 = *(*float64)(unsafe.Add(a, uint32(h)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = i4
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gP
	i5 = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = i5
	Fn9120(m, b+2368, 2)
	a = m.M
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gV
	Fn9876(m, b+2352, b+624, b+608, b+592, b+576)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn9120(m, b+2336, 2)
	a = m.M
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	E = d + base.I32_trunc_sat_f64_u(i6)
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(dg)
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = cC
	dT = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(dT)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if aG != 0 {
		goto aG
	}
	dU = Fn10115(m, 726656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(dU)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bS
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gY
	Fn9394(m, b+2256, b+560, 2484024, b+544)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aH:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = K
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g4
	Fn9876(m, b+2320, b+528, b+512, b+496, b+480)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hc
	Fn9876(m, b+2304, b+464, b+448, b+432, b+416)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if dY != 1 {
		goto aI
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hi
	Fn9292(m, b+2256, b+352, b+336, b+320)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	f = y
	goto J
ad:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eZ
	Fn9207(m, b+2256, b+1312)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e1
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	P = d + base.I32_trunc_sat_f64_u(iN)
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(c5) < 3 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(c6) <= 2 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+c7)+16))
	if n == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(n) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = n
t:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	if 1 < uint64(a3+-1) {
		goto aK
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2184))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) != 1 {
		F = i
		goto j
	}
	goto g
ae:
	if l&4398046511104 != 0 {
		ap = b + 2256
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
s:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a2
	goto t
aJ:
	if n&4398046511104 != 0 {
		aq = b + 2184
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2184)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto t
aK:
	if a3 == 0 {
		F = i
		goto j
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e3
	c8 = Fn10003(m, b+1296)
	a = m.M
	if c8 == 0 {
		F = i
		goto j
	}
	goto g
I:
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fa
	Fn10157(m, b+2256, b+1264, 521488, 5499240)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a7
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(as)
	goto at
n:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bp
	goto o
m:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if fx != 0 {
		goto aL
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.I32_trunc_sat_f64_u(iU) == 0 {
		goto aM
	}
aL:
	Fn10117(m)
	a = m.M
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fz
	Fn9116(m, b+2256, b+1120)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
aM:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fB
	Fn9551(m, b+2256, b+1104)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fD
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	dq = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iV))))
	if dq == 0 {
		goto aN
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fF
	Fn10157(m, b+2256, b+1088, 149488, 5499456)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bj
	ds = Fn10129(m, b+1072, 726680, 13)
	a = m.M
	if ds != 0 {
		goto aO
	}
	cF = float64(726720)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cF
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bl
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fI
	ay = b + 2256
	Fn9120(m, ay, 2)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fM
	Fn9074(m, ay, b+1056)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bn
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fQ
	Fn9432(m, b+2256, b+1040, b+1024, b+1008)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fU
	Fn9166(m, b+2256, b+992, 726736, b+976, 2484096, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
aN:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fW
	Fn9120(m, b+2256, 2)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fY
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	D = d + base.I32_trunc_sat_f64_u(iW)
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = iX
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(fZ)
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(dw)
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if az != 0 {
		goto aQ
	}
	dx = Fn10115(m, 726768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = base.F64_convert_i32_u(dx)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bo
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f2
	Fn9394(m, b+2256, b+960, 2484168, b+944)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aR:
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dz == 0 {
		goto aS
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f6
	Fn10004(m, l0, b+928, b+912)
	a = m.M
	goto b
av:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fs
	Fn9207(m, b+2256, b+1152)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fu
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	R = d + base.I32_trunc_sat_f64_u(iT)
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(dk) < 3 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(dl) <= 2 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dm)+16))
	if p == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(p) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = p
v:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	if 1 < uint64(bi+-1) {
		goto aU
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) != 1 {
		x = b + 2496
		y = f
		goto p
	}
	goto m
aw:
	if o&4398046511104 != 0 {
		av = b + 2256
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto o
u:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bh
	goto v
aT:
	if p&4398046511104 != 0 {
		aw = b + 2040
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto v
aU:
	ax = b + 2496
	if bi == 0 {
		x = ax
		y = f
		goto p
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fw
	dn = Fn10003(m, b+1136)
	a = m.M
	if dn == 0 {
		x = ax
		y = f
		goto p
	}
	goto m
aO:
	cF = float64(726704)
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(az)
	goto aR
aS:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f8
	goto b
q:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bK
	goto r
M:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gx
	Fn9207(m, b+2256, b+832)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bI
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gz
	Fn9207(m, b+2256, b+816)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gB
	aF = base.B2i32(bw == 0) | base.B2i32(aA != 0)
	bP = Y
	goto aD
K:
	if k&-129 != 67 {
		goto aV
	}
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = by
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bz
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bz
	Fn9060(m, b+2256, b+768, b+752)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gl
	ac = ab
	goto O
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2024)) = base.F64_convert_i32_u(aB)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gg
	Fn9424(m, b+2256, b+848, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	aa = gh
	ak = i0
	goto N
ay:
	if q&4398046511104 == 0 {
		goto aW
	}
	aC = b + 2256
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	Z = gf
	cH = iZ
aX:
	if base.I32_wrap_i64(Z) != 0 {
		aa = Z
		ak = cH
		goto N
	}
	goto d
aW:
	Z = int64(uint64(q)>>43) & 255
	cH = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto aX
aV:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bB
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bB
	Fn9878(m, b+2256, b+800, b+784)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gq
	ac = ab
	goto O
az:
	if k&-129 != 67 {
		goto aY
	}
	bE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bF
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	Fn9060(m, b+2256, b+704, b+688)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
aZ:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	cI = i1
	bO = gv
	goto aC
aA:
	if r&4398046511104 != 0 {
		aE = b + 2256
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto r
aY:
	bG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bG
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bH
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	Fn9878(m, b+2256, b+736, b+720)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aZ
aG:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(aG)
	goto aH
aI:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ho
	Fn9292(m, b+2256, b+400, b+384, b+368)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	f = y
	goto J
P:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hL
	if aJ != 67 {
		goto a0
	}
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b8
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn9060(m, b+2256, b+96, b+80)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
a1:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	cK = jb
	ce = hQ
	cf = b2
	goto aj
a2:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b6
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn9060(m, b+2256, b+160, b+144)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hJ
	goto P
G:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hz
	Fn9207(m, b+2256, b+224)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hD
	Fn9207(m, b+2256, b+208)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hF
	aL = base.B2i32(b0 == 0) | base.B2i32(aH != 0)
	cg = ag
	goto ak
E:
	aJ = z & -129
	if aJ == 67 {
		goto a2
	}
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b3
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hx
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b3
	Fn9878(m, b+2496, b+192, b+176)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto P
c:
	*(*float64)(unsafe.Add(a, uint32(b)+2168)) = base.F64_convert_i32_u(U)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b1
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hu
	Fn9424(m, b+2256, b+256, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	al = ja
	N = hv
	goto H
ag:
	if s&4398046511104 == 0 {
		goto a3
	}
	aI = b + 2256
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	cJ = i9
	ah = ht
a4:
	if base.I32_wrap_i64(ah) != 0 {
		al = cJ
		N = ah
		goto H
	}
	goto c
a3:
	cJ = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	ah = int64(uint64(s)>>43) & 255
	goto a4
a0:
	b9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ca
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	Fn9878(m, b+2256, b+128, b+112)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto a1
k:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cb
	goto l
ah:
	if t&4398046511104 != 0 {
		aK = b + 2256
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
V:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	je = *(*float64)(unsafe.Add(a, uint32(G)))
	em = *(*int32)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(je))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[31]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(en)>>4) & 1)
	goto B
W:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto B
C:
	aN = b + 2256
	Fn9120(m, aN, 4)
	a = m.M
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = id
	Fn10157(m, aN, b+1776, 376, 5499528)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = co
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cn
	Fn9306(m, b+2256, b+1760, b+1744)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l5)))
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cq = cp + -1
	if 3 < uint64(cq) {
		goto w
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto a5
	}
	cr = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(cr) {
		goto a6
	}
	cs = cr
a7:
	aj = cs
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aj
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cu
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cu
	Fn9895(m, b+2272, b+1728, b+1712, b+1696, 1, b+1856)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = il
	Fn10157(m, b+2656, b+1680, 316032, 5499600)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ir
	Fn9870(m, b+2256, b+1664, b+1648, b+1632)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = it
	Fn10157(m, b+2256, b+1616, 726632, 5499672)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cw
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cv
	iw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iz
	Fn9876(m, b+2256, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iB
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ew == 0 {
		goto a8
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iF
	Fn10004(m, l0, b+1536, b+1520)
	a = m.M
	goto b
X:
	if cm == 0 {
		goto e
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h9
	eo = Fn10003(m, b+1792)
	a = m.M
	if eo == 0 {
		goto e
	}
	goto C
w:
	aj = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto Q
a5:
	if base.F64_ge(B, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto w
	}
a9:
	ih = Fn9997(m, B)
	a = m.M
	aj = ih
	goto Q
a6:
	cs = 9221120237041090560
	goto a7
a8:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iH
	goto b
}
func Fn2599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var dg, b, dh, di, dj, dk, dl, aw, H, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, ax, I, dv, dw, dx, dy, dz, dA, dB, dC, dD, A, d, dE int32
	var dF, dG, ay, az, aA, dH, aB, aC, aD, dI, dJ, aE, dK, dL, dM, dN int32
	var dO, dP, dQ, aF, aG, aH, dR, aI, aJ, aK, dS, dT, dU, dV, aL, aM int32
	var aN, dW, aO, aP, aQ, dX, dY, aR, aS, aT, dZ, aU, aV, aW, d0, d1 int32
	var d2, J, j, aX, d3, d4, d5, d6, aY, g, d7, aZ, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, a0, a1, a2, ei, a3, a4, a5, ej, ek, el int32
	var em, a6, a7, en, a8, a9, ba, eo, bb, bc, bd, ep, be, bf, bg, eq int32
	var er, es, et, eu, ev, ew, bh, bi, bj, ex, bk, bl, bm, ey, ez, bn int32
	var eA, bo, bp, eB, bq, K, eC, eD, B, eE, eF, eG, eH, L, eI, eJ int32
	var c, br, eK, eL, eM, eN, E, eO, eP, eQ, eR, N, eS, eT, bs, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e, e2, e3, e4, e5, bt, bu, e6, e7 int64
	var e8, e9, O, fa, fb, fc, P, fd, fe, ff, fg, fh, Q, fi, bv, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, bw, bx, by, ft, fu, fv, fw int64
	var fx, bz, bA, bB, bC, bD, fy, fz, fA, fB, bE, fC, fD, fE, bF, bG int64
	var fF, fG, fH, fI, fJ, fK, fL, fM, R, fN, fO, fP, fQ, bH, fR, fS int64
	var fT, fU, fV, bI, fW, fX, fY, bJ, bK, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, bL, f9, ga, gb, bM, bN, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, bO, S, bP, gl, gm, gn, gp, gq, gr, gs, gt, bQ, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, bR, gG, gH, gI, gJ, F int64
	var gK, gL, gM, gN, gO, bS, gP, gQ, gR, gS, gT, gU, gV, gW, bT, gX int64
	var gY, gZ, G, g0, g1, g2, g3, g4, g5, g6, g7, bU, g8, g9, bV, ha int64
	var hb, hc, bW, bX, bY, bZ, b0, hd, b1, b2, T, he, b3, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, b4, hp, b5, b6, b7, U, hq, hr, hs int64
	var ht, hu, b8, hv, hw, hx, hy, hz, b9, V, ca, hA, hB, hC, hD, hE int64
	var hF, hG, hH, W, hI, hJ, cb, cc, hK, hL, cd, hM, hN, hO, ce, cf int64
	var X, hP, cg, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, ch, h0, h1 int64
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, Y, ci, id, ie, ig int64
	var ih, ii, ij, ik, il, im, in, cj, ck, io, ip, Z, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, cl, cm, iz, iA int64
	var cn, co, aa, cp, f, iB, cq, cr, cs, ct, iC, iD, iE, h, k, cu float64
	var ab, cv, l, cw, ac, cx, cy, ad, cz, iF, iG, n, cA, ae, cB, o float64
	var cC, af, cD, iH, p, cE, ag, cF, q, cG, ah, cH, r, cI, ai, cJ float64
	var s, cK, aj, cL, cM, cN, iI, iJ, iK, cO, cP, iL, iM, iN, cQ, cR float64
	var iO, iP, t, cS, ak, cT, u, cU, al, cV, iQ, iR, iS, i, cW, am float64
	var cX, v, cY, an, cZ, w, c0, ao, c1, x, c2, ap, c3, c4, aq, c5 float64
	var iT, y, c6, ar, c7, z, c8, as, c9, iU, at, au, av, da, db, C float64
	var dc, D, dd, de, df float64
	_ = dK
	dg = m.G0
	b = dg - 4416
	m.G0 = b
	if 33030144 <= uint32(b+2352) {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dh-(b+2352)) < 131073 {
		goto r
	}
	Fn8678(m, b+2352)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	br = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(br+-1) {
		goto D
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l8)))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto s
	}
d:
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	e = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if e != 1 {
		goto E
	}
	if base.F64_eq(f, float64(60)) != 0 {
		goto t
	}
F:
	if base.F64_eq(f, float64(6)) != 0 {
		goto u
	}
b:
	fA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fB
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	d = A + l1
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bE
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fC
	Fn10157(m, b+2288, b+1328, 442360, 3790176)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fE
	Fn10157(m, b+2272, b+1312, 442472, 3790248)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(l1)
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if base.I32_wrap_i64(bF) == 4 {
		goto v
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if bG&4294967295 == 4 {
		goto v
	}
	if bF == 1 {
		ay = b + 2336
		goto G
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fG
	Fn9067(m, b+4400, b+1296)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ay = b + 4400
G:
	k = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
I:
	if bG == 1 {
		aB = b + 2272
		goto J
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fI
	Fn9067(m, b+1920, b+1280)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aB = b + 1920
J:
	l = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
L:
	ad = base.F64_convert_i32_s(aD & aA)
M:
	cz = float64(0)
	if base.F64_gt(ad, cz)|base.F64_lt(ad, cz) != 1 {
		goto k
	}
l:
	gw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gx
	Fn10157(m, b+2256, b+912, 368, 3790752)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gz
	d2 = Fn10129(m, b+896, 124288, 3)
	a = m.M
	if d2 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	iI = *(*float64)(unsafe.Add(a, uint32(d)+184))
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	gB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gA
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = iI
	J = 2
	Fn9120(m, b+2176, J)
	a = m.M
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	j = A + base.I32_trunc_sat_f64_u(iJ)
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = iK
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(gF)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(J)
	aX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	if aX != 0 {
		goto N
	}
	d3 = Fn10115(m, 442520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(d3)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bR
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gI
	Fn9394(m, b+4400, b+880, 2261328, b+864)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
O:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gJ
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = F
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = F
	gL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gL
	Fn9876(m, b+2160, b+848, b+832, b+816, b+800)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(bS+-1) {
		goto P
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto m
	}
w:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(bU+-1) {
		goto Q
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto x
	}
f:
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = iT
	hM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hO
	Fn10157(m, b+4400, b+320, 442360, 3791256)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	Fn10157(m, b+4400, b+304, 442472, 3791328)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = X
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hP
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if base.I32_wrap_i64(cg) == 4 {
		goto R
	}
	if X&4294967295 != 4 {
		goto S
	}
R:
	hQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hT
	Fn9070(m, b+4400, 6, b+256, b+240)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hV
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 0
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ch
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if h0 != ch {
		goto U
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bn = base.F64_gt(iU, float64(0))
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(bn)
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eA == 0 {
		goto W
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h8
	Fn10004(m, l0, b+192, b+176)
	a = m.M
c:
	m.G0 = b + 4416
	return
a:
	return
e:
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 0 {
		goto X
	}
	cl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cl
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iA
	Fn10004(m, l0, b+1680, b+1664)
	a = m.M
	goto c
s:
	eM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eN
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = E
	eO = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = E
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eR
	Fn9870(m, b+4400, b+1808, b+1792, b+1776)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eT
	Fn10157(m, b+2320, b+1760, 368, 3789528)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aa
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if N != 1 {
		goto Y
	}
	if bs != 1 {
		goto e
	}
	if base.F64_ne(aa, cp) != 0 {
		goto e
	}
	goto d
D:
	if br == 0 {
		goto d
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eL
	dj = Fn10003(m, b+1824)
	a = m.M
	if dj == 0 {
		goto d
	}
	goto s
Y:
	aw = base.I32_wrap_i64(bs)
	H = base.I32_wrap_i64(N)
	if H&-129 != 67 {
		goto Z
	}
	if aw&-129 == 67 {
		goto aa
	}
Z:
	if H != aw {
		goto e
	}
	if H != 4 {
		goto ab
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eX
	dm = Fn10146(m, b+1744, b+1728)
	a = m.M
	if dm != 0 {
		goto e
	}
	goto d
ab:
	if base.I32_trunc_sat_f64_u(aa) != base.I32_trunc_sat_f64_u(cp) {
		goto e
	}
	goto d
aa:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e1
	dn = Fn10130(m, b+1712, b+1696)
	a = m.M
	if dn != 0 {
		goto d
	}
	goto e
u:
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e9
	Fn10157(m, b+4400, b+1584, 207456, 3789672)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = O
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fa
	if O == 0 {
		goto b
	}
	if O != 7 {
		goto ac
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.I32_trunc_sat_f64_u(iB) == 0 {
		goto b
	}
ac:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fc
	Fn10157(m, b+4400, b+1568, 244688, 3789744)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = P
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fd
	if 1 < uint64(P+-1) {
		goto ad
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto y
	}
	goto b
n:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 6 {
		goto b
	}
	goto u
t:
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e3
	Fn10157(m, b+2336, b+1648, 368, 3789600)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e5
	dp = Fn10129(m, b+1632, 248384, 4)
	a = m.M
	if dp == 0 {
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dq == 0 {
		goto af
	}
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bt
	bu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bt
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e7
	Fn10004(m, l0, b+1616, b+1600)
	a = m.M
	goto c
E:
	if base.I32_wrap_i64(e) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(f) != 60 {
		goto n
	}
	goto t
ae:
	if e != 1 {
		goto n
	}
	goto F
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
y:
	fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fh
	Fn10157(m, b+4400, b+1536, 127160, 3789816)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Q
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fi
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(l4)))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if Q != 1 {
		goto ag
	}
	if bv != 1 {
		goto b
	}
	if base.F64_eq(ct, cs) != 0 {
		goto h
	}
	goto b
ad:
	if P == 0 {
		goto b
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ff
	dt = Fn10003(m, b+1552)
	a = m.M
	if dt == 0 {
		goto b
	}
	goto y
h:
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fs
	Fn10157(m, b+4400, b+1456, 131176, 3789888)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bw
	Fn10157(m, b+4400, b+1440, 97528, 3789960)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iC
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = by
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ft
	dz = Fn10129(m, b+1424, 98552, 18)
	a = m.M
	if dz != 0 {
		goto ah
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fv
	dA = Fn10129(m, b+1408, 98968, 15)
	a = m.M
	if dA == 0 {
		goto b
	}
ah:
	fw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fx
	Fn10157(m, b+4400, b+1392, 131176, 3790032)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bz
	Fn10157(m, b+4400, b+1376, 111736, 3790104)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if bB == 0 {
		goto ai
	}
	if bB != 7 {
		goto b
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if base.I32_trunc_sat_f64_u(iD) != 0 {
		goto b
	}
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dD == 0 {
		goto aj
	}
	bC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bC
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bC
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fz
	Fn10004(m, l0, b+1360, b+1344)
	a = m.M
	goto c
ag:
	ax = base.I32_wrap_i64(bv)
	I = base.I32_wrap_i64(Q)
	if I&-129 != 67 {
		goto ak
	}
	if ax&-129 == 67 {
		goto al
	}
ak:
	if I != ax {
		goto b
	}
	if I != 4 {
		goto am
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fm
	dv = Fn10146(m, b+1520, b+1504)
	a = m.M
	if dv == 0 {
		goto h
	}
	goto b
am:
	if base.I32_trunc_sat_f64_u(ct) != base.I32_trunc_sat_f64_u(cs) {
		goto b
	}
	goto h
al:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fq
	dw = Fn10130(m, b+1488, b+1472)
	a = m.M
	if dw == 0 {
		goto b
	}
	goto h
aj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = D
	dd = float64(0)
	if base.F64_gt(D, dd)|base.F64_lt(D, dd) != 1 {
		goto an
	}
	io = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ip
	Fn10157(m, b+4400, b+48, 123504, 3791544)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Z
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = iq
	if 1 < uint64(Z+-1) {
		goto ao
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	df = float64(0)
	L = base.F64_gt(de, df) | base.F64_lt(de, df) ^ 1
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(L)
an:
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eI == 0 {
		goto ap
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iw
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
p:
	dc = float64(0)
	if base.F64_gt(C, dc)|base.F64_lt(C, dc) != 1 {
		D = C
		goto o
	}
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = in
	Fn10157(m, b+4400, b+80, 368, 3791472)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	eF = Fn10129(m, b+64, 135208, 5)
	a = m.M
	D = base.F64_convert_i32_s(eF)
	goto o
A:
	ib = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ic
	Fn10157(m, b+4400, b+160, 127160, 3791400)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = av
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	da = *(*float64)(unsafe.Add(a, uint32(l4)))
	if Y != 1 {
		goto aq
	}
	B = base.B2i32(ci == 1) & base.F64_eq(av, da)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	db = base.F64_convert_i32_s(B)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = db
	C = db
	goto p
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	bp = base.F64_eq(f, float64(68))
	if bp != 0 {
		goto ar
	}
	au = float64(0)
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = au
	if bp == 0 {
		C = au
		goto p
	}
	goto A
q:
	if base.I32_wrap_i64(e) == 1 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	D = float64(0)
	goto o
g:
	if e == 1 {
		goto B
	}
	goto q
k:
	if e != 1 {
		goto au
	}
	if base.F64_eq(f, float64(108)) != 0 {
		goto j
	}
	if base.F64_eq(f, float64(132)) != 0 {
		goto j
	}
	goto B
av:
	if R == 0 {
		goto k
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fO
	dJ = Fn10003(m, b+1232)
	a = m.M
	if dJ != 0 {
		goto l
	}
	goto k
v:
	fJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fM
	Fn9070(m, b+4400, 6, b+1264, b+1248)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cy
	if 1 < uint64(R+-1) {
		goto av
	}
	ad = cy
	goto M
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		az = 0
		goto aw
	}
	cu = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cu)), k)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto ax
	}
	cv = ab
ay:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cv))
aw:
	aA = az
	goto I
ax:
	cv = base.F64_add(ab, cu)
	goto ay
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aC = 0
		goto az
	}
	cw = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cw)), l)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto aA
	}
	cx = ac
aB:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cx))
az:
	aD = aC
	goto L
aA:
	cx = base.F64_add(ac, cw)
	goto aB
j:
	fP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fQ
	iF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bH
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fR
	Fn10157(m, b+2208, b+1216, 442360, 3790320)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fT
	Fn10157(m, b+2192, b+1200, 182800, 3790392)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = h
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	iG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = iG
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bI
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fW
	Fn10157(m, b+2128, b+1184, 442360, 3790464)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fY
	Fn10157(m, b+2112, b+1168, 442488, 3790536)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if base.I32_wrap_i64(bJ) == 4 {
		goto aC
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if bK&4294967295 != 4 {
		goto aD
	}
aC:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f2
	Fn9070(m, b+2096, 7, b+1120, b+1104)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
aE:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f8
	iH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = iH
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bL
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f9
	Fn10157(m, b+2048, b+1088, 442360, 3790608)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gb
	Fn10157(m, b+2032, b+1072, 442504, 3790680)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if base.I32_wrap_i64(bM) == 4 {
		goto aF
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if bN&4294967295 != 4 {
		goto aG
	}
aF:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gf
	Fn9070(m, b+2016, 7, b+1024, b+1008)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	S = gg
aH:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if base.I32_wrap_i64(bP) == 4 {
		goto aI
	}
	if S&4294967295 != 4 {
		goto aJ
	}
aI:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gp
	Fn9070(m, b+2000, 6, b+960, b+944)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
aK:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(bQ+-1) {
		goto aL
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto l
	}
	goto g
au:
	aE = base.I32_trunc_sat_f64_u(f)
	dK = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto aM
	}
	if aE == 108 {
		goto j
	}
aM:
	if base.I32_wrap_i64(e) != 1 {
		goto q
	}
	if aE != 132 {
		goto q
	}
	goto j
aD:
	if bJ == 1 {
		aF = b + 2176
		goto aN
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f4
	Fn9067(m, b+4400, b+1152)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aF = b + 4400
aN:
	n = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aP:
	if bK == 1 {
		aI = b + 2112
		goto aQ
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f6
	Fn9067(m, b+1920, b+1136)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aI = b + 1920
aQ:
	o = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_s(aK | aH)
	goto aE
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aG = 0
		goto aT
	}
	cA = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cA)), n)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aU
	}
	cB = ae
aV:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cB))
aT:
	aH = aG
	goto aP
aU:
	cB = base.F64_add(ae, cA)
	goto aV
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aJ = 0
		goto aW
	}
	cC = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cC)), o)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aX
	}
	cD = af
aY:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
aW:
	aK = aJ
	goto aS
aX:
	cD = base.F64_add(af, cC)
	goto aY
aG:
	if bM == 1 {
		aL = b + 2080
		goto aZ
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gi
	Fn9067(m, b+4400, b+1056)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	aL = b + 4400
aZ:
	p = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
a1:
	if bN == 1 {
		aO = b + 2032
		goto a2
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gk
	Fn9067(m, b+1920, b+1040)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aO = b + 1920
a2:
	q = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
a4:
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_s(aQ | aN)
	S = bO
	goto aH
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aM = 0
		goto a5
	}
	cE = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cE)), p)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto a6
	}
	cF = ag
a7:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cF))
a5:
	aN = aM
	goto a1
a6:
	cF = base.F64_add(ag, cE)
	goto a7
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aP = 0
		goto a8
	}
	cG = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cG)), q)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto a9
	}
	cH = ah
ba:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
a8:
	aQ = aP
	goto a4
a9:
	cH = base.F64_add(ah, cG)
	goto ba
aJ:
	if bP == 1 {
		aR = b + 2256
		goto bb
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gr
	Fn9067(m, b+4400, b+992)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	aR = b + 4400
bb:
	r = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bd:
	if S == 1 {
		aU = b + 2016
		goto be
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gt
	Fn9067(m, b+1920, b+976)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aU = b + 1920
be:
	s = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bf
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_s(aW & aT)
	goto aK
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aS = 0
		goto bh
	}
	cI = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cI)), r)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bi
	}
	cJ = ai
bj:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cJ))
bh:
	aT = aS
	goto bd
bi:
	cJ = base.F64_add(ai, cI)
	goto bj
bf:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aV = 0
		goto bk
	}
	cK = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cK)), s)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto bl
	}
	cL = aj
bm:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
bk:
	aW = aV
	goto bg
bl:
	cL = base.F64_add(aj, cK)
	goto bm
aL:
	if bQ == 0 {
		goto g
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gv
	d0 = Fn10003(m, b+928)
	a = m.M
	if d0 == 0 {
		goto g
	}
	goto l
N:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aX)
	goto O
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = h
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	iL = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iL
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gR
	aY = 3
	Fn9120(m, b+2080, aY)
	a = m.M
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	g = A + base.I32_trunc_sat_f64_u(iM)
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = iN
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(gW)
	d7 = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(d7)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	if aZ != 0 {
		goto bn
	}
	d8 = Fn10115(m, 442552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(d8)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gZ
	Fn9394(m, b+4400, b+768, 2261400, b+752)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
bo:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = G
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g5
	Fn9876(m, b+4400, b+736, b+720, b+704, b+688)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g7
	goto w
P:
	if bS == 0 {
		goto m
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gQ
	d6 = Fn10003(m, b+784)
	a = m.M
	if d6 != 0 {
		goto w
	}
	goto m
bn:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aZ)
	goto bo
x:
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = h
	ha = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hc
	Fn10157(m, b+4400, b+656, 442360, 3790824)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bW
	Fn10157(m, b+4400, b+640, 182800, 3790896)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bY
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b0
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hd
	Fn10157(m, b+4400, b+624, 442360, 3790968)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	Fn10157(m, b+4400, b+608, 442488, 3791040)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = T
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = he
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if base.I32_wrap_i64(b3) == 4 {
		goto bp
	}
	if T&4294967295 != 4 {
		goto bq
	}
bp:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hi
	Fn9070(m, b+4400, 7, b+560, b+544)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hk
br:
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b4
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hp
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	Fn10157(m, b+4400, b+528, 442360, 3791112)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	Fn10157(m, b+4400, b+512, 442504, 3791184)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = U
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hq
	if base.I32_wrap_i64(b5) == 4 {
		goto bs
	}
	if U&4294967295 != 4 {
		goto bt
	}
bs:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hu
	Fn9070(m, b+4400, 7, b+464, b+448)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b8
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hv
	V = b8
bu:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if base.I32_wrap_i64(ca) == 4 {
		goto C
	}
	if V&4294967295 == 4 {
		goto C
	}
	if ca == 1 {
		bb = b + 2240
		goto bv
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hB
	Fn9067(m, b+4400, b+432)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bb = b + 4400
bv:
	w = *(*float64)(unsafe.Add(a, uint32(bb)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bw
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bx:
	if V == 1 {
		be = b + 2000
		goto by
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hD
	Fn9067(m, b+1920, b+416)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	be = b + 1920
by:
	x = *(*float64)(unsafe.Add(a, uint32(be)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bA:
	aq = base.F64_convert_i32_s(bg & bd)
bB:
	c5 = float64(0)
	if base.F64_gt(aq, c5)|base.F64_lt(aq, c5) != 1 {
		goto f
	}
bC:
	es = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if es == 0 {
		goto bD
	}
	cb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cb
	cc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cb
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hL
	Fn10004(m, l0, b+352, b+336)
	a = m.M
	goto c
Q:
	if bU == 0 {
		goto f
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g9
	eb = Fn10003(m, b+672)
	a = m.M
	if eb == 0 {
		goto f
	}
	goto x
bq:
	if b3 == 1 {
		a0 = b + 2160
		goto bE
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hm
	Fn9067(m, b+4400, b+592)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a0 = b + 4400
bE:
	t = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bF
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bG:
	if T == 1 {
		a3 = b + 2096
		goto bH
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ho
	Fn9067(m, b+1920, b+576)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	a3 = b + 1920
bH:
	u = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bI
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_s(a5 | a2)
	goto br
bF:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		a1 = 0
		goto bK
	}
	cS = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cS)), t)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bL
	}
	cT = ak
bM:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
bK:
	a2 = a1
	goto bG
bL:
	cT = base.F64_add(ak, cS)
	goto bM
bI:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a4 = 0
		goto bN
	}
	cU = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cU)), u)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bO
	}
	cV = al
bP:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cV))
bN:
	a5 = a4
	goto bJ
bO:
	cV = base.F64_add(al, cU)
	goto bP
bt:
	if b5 == 1 {
		i = iR
		goto bQ
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hx
	Fn9067(m, b+4400, b+496)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	i = iS
bQ:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto bR
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
bS:
	if U == 1 {
		a8 = b + 2016
		goto bT
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hz
	Fn9067(m, b+1920, b+480)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a8 = b + 1920
bT:
	v = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bU
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bV:
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_s(ba | a7)
	V = b9
	goto bu
bR:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		a6 = 0
		goto bW
	}
	cW = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cW)), i)
	if base.F64_lt(am, float64(0)) != 0 {
		goto bX
	}
	cX = am
bY:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
bW:
	a7 = a6
	goto bS
bX:
	cX = base.F64_add(am, cW)
	goto bY
bU:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a9 = 0
		goto bZ
	}
	cY = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cY)), v)
	if base.F64_lt(an, float64(0)) != 0 {
		goto b0
	}
	cZ = an
b1:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
bZ:
	ba = a9
	goto bV
b0:
	cZ = base.F64_add(an, cY)
	goto b1
b2:
	if W == 0 {
		goto f
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hJ
	er = Fn10003(m, b+368)
	a = m.M
	if er == 0 {
		goto f
	}
	goto bC
C:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hH
	Fn9070(m, b+4400, 6, b+400, b+384)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c4
	if 1 < uint64(W+-1) {
		goto b2
	}
	aq = c4
	goto bB
bw:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bc = 0
		goto b3
	}
	c0 = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), c0)), w)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto b4
	}
	c1 = ao
b5:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
b3:
	bd = bc
	goto bx
b4:
	c1 = base.F64_add(ao, c0)
	goto b5
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bf = 0
		goto b6
	}
	c2 = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), c2)), x)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto b7
	}
	c3 = ap
b8:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
b6:
	bg = bf
	goto bA
b7:
	c3 = base.F64_add(ap, c2)
	goto b8
bD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
S:
	if cg == 1 {
		bh = b + 2240
		goto b9
	}
	hW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hX
	Fn9067(m, b+4400, b+288)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bh = b + 4400
b9:
	y = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto ca
	}
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
cb:
	if X == 1 {
		bk = b + 2176
		goto cc
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hZ
	Fn9067(m, b+1920, b+272)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bk = b + 1920
cc:
	z = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto cd
	}
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_s(bm & bj)
	goto T
ca:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		bi = 0
		goto cf
	}
	c6 = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), c6)), y)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto cg
	}
	c7 = ar
ch:
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
cf:
	bj = bi
	goto cb
cg:
	c7 = base.F64_add(ar, c6)
	goto ch
cd:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		bl = 0
		goto ci
	}
	c8 = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), c8)), z)
	if base.F64_lt(as, float64(0)) != 0 {
		goto cj
	}
	c9 = as
ck:
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
ci:
	bm = bl
	goto ce
cj:
	c9 = base.F64_add(as, c8)
	goto ck
U:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h4
	ey = Fn10149(m, b+224, b+208)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bn = base.B2i32(ey == 1)
	goto V
W:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ia
	goto c
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	bo = base.I32_trunc_sat_f64_u(f)
	if bo == 68 {
		goto cl
	}
	at = float64(0)
cm:
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = at
	if bo != 68 {
		C = at
		goto p
	}
	goto A
cl:
	at = float64(1)
	goto cm
ar:
	au = float64(1)
	goto as
aq:
	bq = base.I32_wrap_i64(ci)
	K = base.I32_wrap_i64(Y)
	if K&-129 != 67 {
		goto cn
	}
	if bq&-129 == 67 {
		id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = ie
		ig = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = ig
		ih = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = ih
		eC = Fn10130(m, b+112, b+96)
		a = m.M
		B = eC
		goto i
	}
cn:
	if K != bq {
		B = 0
		goto i
	}
	if K == 4 {
		ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = ij
		ik = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = ik
		il = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = il
		eD = Fn10146(m, b+144, b+128)
		a = m.M
		B = base.B2i32(eD == 0)
		goto i
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(da))
	goto i
ao:
	if base.B2i32(Z == 0) != 0 {
		L = 1
		goto z
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = is
	eH = Fn10003(m, b+32)
	a = m.M
	L = base.B2i32(eH == 0)
	goto z
ap:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iy
	goto c
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aS, b, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, p, q, a3, a4 int32
	var a5, a6, a7, K, f, L, v, a8, a9, ba, N, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, w, bm, x, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, r, bw, O, bx int32
	var c, y, by, bz, P, Q, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, R, bV, bW, bX, bY int64
	var bZ, b0, b1, h, S, T, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, g, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, U, V, cu, W, cv, cw, cx, s, X, Y, Z, aa, cy int64
	var z, ab, ac, ad, ae, cz, A, af, cA, B, ag, ah, ai, aj, cB, C int64
	var ak, al, am, an, cC, D, cD, cE, cF, cG, cH, cI, ao, cJ, ap, cK int64
	var cL, cM, cN, cO, E, aq, cP, cQ, cR, cS, cT, cU, cV, cW, cX, i int64
	var cY, cZ, ar, as, c0, c1, at, c2, c3, c4, c5, au, c6, av, aw, c7 int64
	var c8, c9, da, db, dc, ax, ay, dd, de, F, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, az, dp, dq, G, dr, ds, dt, aA, aB, du, dv, dw int64
	var dx, aC, aD, dy, dz, dA, dB, dC, dD, dE, dF, aE, dG, dH, aF, dI int64
	var dJ, dK, dL, aG, dM, H, aH, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var t, u, aI, dW, dX, dY, dZ, d0, d1 int64
	var d2, I, aJ, aK, d3, d4, d5, e, d, d6, d7, d8, d9, j, k, l float64
	var n, ea, eb, ec, ed, J, ee, ef, eg, aL, aM, eh, ei, ej, aN, aO float64
	var aP, ek, el, em, en, aQ, o, aR float64
	_ = a3
	aS = m.G0
	b = aS - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+1264)) < 131073 {
		goto q
	}
	Fn8678(m, b+1264)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
q:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if y != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(d2))))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aW)
H:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(P+-1) {
		goto I
	}
	I = float64(0)
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_gt(aJ, I)|base.F64_lt(aJ, I) == 1 {
		goto r
	}
	o = I
	u = 195
b:
	r = -32
J:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	if bw != base.I32_trunc_sat_f64_u(o) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40]))) = 0
K:
	O = r + 4
	if O != 0 {
		r = O
		goto J
	}
	aR = o
	aI = u
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aR
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == 0 {
		goto M
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
N:
	m.G0 = b + 3312
	return
a:
	return
G:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	Fn9872(m, b+1232, b+904)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto H
r:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	Fn10157(m, b+1216, b+872, 585360, 4502688)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if bE&4294967167 != 67 {
		goto O
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bI
	Fn10122(m, b+1200, b+824, b+808)
	a = m.M
P:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	Fn10157(m, b+1088, b+792, 444304, 4502760)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = R
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if bW != 1 {
		goto s
	}
	if R != 1 {
		goto s
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	h = 1
	e = base.F64_add(d3, d4)
Q:
	S = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(S) {
		goto R
	}
	T = S
S:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = base.I32_wrap_i64(y)
	a3 = base.B2i32(q != 72)
	d = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = d
	if q != 72 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	d6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(d6))))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(a4)
V:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if b6 != 1 {
		goto t
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if b7 != 1 {
		goto t
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_lt(d7, d8) != 0 {
		goto u
	}
W:
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dF
	Fn10157(m, b+1088, b+696, 585360, 4502976)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aE
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dG
	if aE != 1 {
		goto v
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if dH != 1 {
		goto v
	}
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aF
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	el = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_add(ek, el)
	H = aF
X:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if aH&4294967167 != 67 {
		goto Y
	}
	if H&4294967167 != 67 {
		goto c
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dQ
	Fn10122(m, b+1184, b+616, b+600)
	a = m.M
w:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dV
	t = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if t&-129 != 67 {
		aR = aQ
		aI = t
		goto L
	}
	o = aQ
	u = t
	goto b
I:
	Q = 195
	aK = float64(0)
	if P == 0 {
		o = aK
		u = Q
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bB
	aY = Fn10003(m, b+888)
	a = m.M
	if aY == 0 {
		o = aK
		u = Q
		goto b
	}
	goto r
O:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	Fn9559(m, b+1088, b+856, b+840)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bO
	goto P
s:
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	Fn9558(m, b+1088, b+776, b+760)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	h = b1
	e = d5
	goto Q
R:
	T = 9221120237041090560
	goto S
U:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b3
	Fn9872(m, b+1088, b+744)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b5
	goto V
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = d
	cc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cd
	if q != 72 {
		goto Z
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	f = base.I32_trunc_sat_f64_u(d)
aa:
	if 2147483646 < uint32(f) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto y
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = base.I32_trunc_sat_f64_u(d9)
	v = p + L
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a8) <= uint32(f) {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a9) <= uint32(f) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(p+ba+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cu
	if base.I32_wrap_i64(V) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(L)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cv
	Fn9424(m, b+1120, b+488, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
ac:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cx
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	j = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	Y = X + -1
	if 3 < uint64(Y) {
		goto g
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ad
	}
	Z = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Z) {
		goto ae
	}
	aa = Z
af:
	z = aa
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto h
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ag
	}
	ad = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ad) {
		goto ah
	}
	ae = ad
ai:
	A = ae
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = A
	af = h + -1
	if 3 < uint64(af) {
		goto i
	}
	switch base.I32_wrap_i64(af) {
	default:
		B = T
	case 1, 2:
		goto i
	case 3:
		goto aj
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	l = *(*float64)(unsafe.Add(a, uint32(l6)))
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto j
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ak
	}
	ai = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ai) {
		goto al
	}
	aj = ai
am:
	C = aj
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = C
	n = *(*float64)(unsafe.Add(a, uint32(l7)))
	ak = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto k
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto an
	}
	am = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(am) {
		goto ao
	}
	an = am
ap:
	D = an
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = D
	cD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cI
	Fn9895(m, b+1088, b+472, b+456, b+440, 5, b+1000)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ao
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	if h != 1 {
		goto E
	}
	if ao != 1 {
		goto E
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ap
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_add(e, ea)
	E = ap
aq:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if aq&4294967167 != 67 {
		goto ar
	}
	if E&4294967167 != 67 {
		goto l
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cS
	Fn10122(m, b+1088, b+360, b+344)
	a = m.M
as:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	i = cX
	J = ed
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = d
	if y != 72 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	ee = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(ee))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bi)
	w = b + 1168
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	eg = *(*float64)(unsafe.Add(a, uint32(w)))
	aL = base.F64_add(eg, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aL
	aM = aL
av:
	if base.F64_lt(d, aM) == 0 {
		goto aw
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	Fn10157(m, b+1088, b+168, 585376, 4502832)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c6
	x = base.I32_wrap_i64(au)
	if x < 6 {
		goto m
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eh) == 0) != 0 {
		goto m
	}
	if x|128 == 195 {
		goto m
	}
	av = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aw
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn9293(m, b+1088, b+152, b+136)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = da
ax:
	ax = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = de
	Fn9233(m, b+1088, b+120, b+104)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = F
	df = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = df
	if i&4294967167 != 67 {
		goto ay
	}
	if F&4294967167 != 67 {
		goto n
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn10122(m, b+1088, b+56, b+40)
	a = m.M
az:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	az = do
	aN = ej
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aN
o:
	d = base.F64_add(d, float64(1))
	goto T
t:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cb
	a6 = Fn10149(m, b+728, b+712)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != -1 {
		goto W
	}
	goto u
d:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = U
	goto e
Z:
	if q&-129 != 67 {
		goto aB
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cl
	Fn9060(m, b+1088, b+552, b+536)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cn
	goto f
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aC
	}
	K = 0
aD:
	f = K
	goto aa
aC:
	K = -1
	goto aD
y:
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ch
	Fn9878(m, b+1136, b+520, b+504)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
ab:
	if g&4398046511104 != 0 {
		N = b + 1088
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
aB:
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cr
	Fn9878(m, b+1088, b+584, b+568)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ct
	goto f
g:
	z = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto z
ad:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
aE:
	cy = Fn9997(m, j)
	a = m.M
	z = cy
	goto z
ae:
	aa = 9221120237041090560
	goto af
h:
	A = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto A
ag:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
aF:
	cz = Fn9997(m, k)
	a = m.M
	A = cz
	goto A
ah:
	ae = 9221120237041090560
	goto ai
i:
	B = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto B
aj:
	if base.F64_ge(e, float64(0))&base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto i
	}
	cA = Fn9997(m, e)
	a = m.M
	B = cA
	goto B
j:
	C = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto C
ak:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto j
	}
aG:
	cB = Fn9997(m, l)
	a = m.M
	C = cB
	goto C
al:
	aj = 9221120237041090560
	goto am
k:
	D = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto D
an:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aH
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto k
	}
aH:
	cC = Fn9997(m, n)
	a = m.M
	D = cC
	goto D
ao:
	an = 9221120237041090560
	goto ap
E:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cN
	Fn9558(m, b+1104, b+424, b+408)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	E = cO
	goto aq
l:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	Fn9559(m, b+1088, b+392, b+376)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto as
ar:
	if aq != 1 {
		goto l
	}
	if E != 1 {
		goto l
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	i = 1
	J = base.F64_add(eb, ec)
	goto at
au:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cZ
	Fn9872(m, b+1168, b+328)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if base.I32_wrap_i64(ar) != 4 {
		goto aI
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = as
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c1
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	Fn9070(m, b+1152, 1, b+296, b+280)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aM = ef
	goto av
aI:
	if ar == 1 {
		w = b + 1168
		goto F
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	Fn9067(m, b+1088, b+312)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = b + 1088
	goto F
aw:
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dq
	Fn10157(m, b+1088, b+264, 56584, 4502904)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = G
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dr
	if 1 < uint64(G+-1) {
		goto aJ
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto p
	}
	goto o
m:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dc
	goto ax
n:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	Fn9559(m, b+1088, b+88, b+72)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto az
ay:
	if i != 1 {
		goto n
	}
	if F != 1 {
		goto n
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	az = 1
	aN = base.F64_add(J, ei)
	goto aA
p:
	if i&4294967167 != 67 {
		goto aK
	}
	aA = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aB
	du = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn10122(m, b+1088, b+200, b+184)
	a = m.M
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dx
aL:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dD
	goto o
aJ:
	if G == 0 {
		goto p
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dt
	br = Fn10003(m, b+248)
	a = m.M
	if br != 0 {
		goto o
	}
	goto p
aK:
	aC = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	Fn9559(m, b+1088, b+232, b+216)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dB
	goto aL
v:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dL
	Fn9558(m, b+1088, b+680, b+664)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aG
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dM
	H = aG
	goto X
c:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dU
	Fn9559(m, b+1184, b+648, b+632)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto w
Y:
	if aH != 1 {
		goto c
	}
	if H != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	em = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	en = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_add(em, en)
	goto w
M:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
	goto N
}
func Fn6191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cc, a, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, d, l, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, C, r, cL, cM, n, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, D, s, cW, E, f, cX, cY, F, cZ, c0, G, g int32
	var c1, c2, H, c3, c4, c5, c6, c7, c8, c9, da, db, dc, I, t, dd int32
	var de, o, u, df, J, h, dg, dh, K, di, dj, L, j, dk, dl, N int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var O, P, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, v, dN, Q int32
	var i, dO, dP, R, dQ, dR, S, k, dS, dT, T, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, U, e, V, d8, d9 int32
	var c, ea, eb, ec, ed, ee, ef, p, eg, eh, ei, ej, W, ek, el, em int64
	var w, en, eo, ep, X, Y, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, eA, eB, aj, ak, al, am int64
	var eC, eD, an, ao, ap, aq, ar, as, at, au, eE, eF, av, aw, ax, ay int64
	var az, eG, aA, aB, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, aC, aD, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, aE, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, aF, aG, x, fu, fv, fw, fx, fy int64
	var fz, aH, fA, fB, fC, fD, fE, aI, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, aJ, fQ, aK, aL, fR, fS, aM, aN, aO, aP, aQ, aR, fT int64
	var fU, fV, fW, aS, aT, y, fX, aU, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, aV, gd, ge, gf, gg, gh, aW, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, aX, aY, aZ, a0, gw int64
	var gx, a1, a2, a3, a4, gy, gz, a5, a6, gA, gB, a7, a8, q, a9, gC int64
	var ba, bb, gD, gE, bc, gF, gG, gH, z, gI, gJ, gK, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, A, gL, gM, gN, gO, gP, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, gQ, gR, gS, gT, bx, by, gU, gV, gW, bz int64
	var gX, gY, gZ, g0, g1, g2, g3, bA, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, hf, hg, bB, bC, bD, bE, bF, bG, bH, bI, hh, hi, bJ int64
	var bK, bL, bM, hj, hk, bN, bO, bP, bQ, bR, bS, hl, hm, hn, ho, bT int64
	var bU, bV, hp, hq, hr, hs, ht, hu, hv, bW, hw, hx, hy, hz, hA int64
	var hB, bX, bY, bZ, B, hC, b0, b1, hD, hE, hF, hG, hH, hI, b2, b3 float64
	var hJ, hK, hL, hM, hN, b4, b5, b6, b7, b8, b9, ca, hO, hP, cb, hQ float64
	var hR, hS, hT, hU, hV, hW float64
	cc = m.G0
	a = cc - 4992
	m.G0 = a
	if 33030144 <= uint32(a+2928) {
		goto g
	}
	cd = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cd-(a+2928)) < 131073 {
		goto g
	}
	Fn8678(m, a+2928)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	ea = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eb
	Fn10157(m, a+2896, a+2080, 127032, 5183016)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ef
	Fn9900(m, a+2880, a+2064, a+2048)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = p
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eh
	Fn6187(m, a+2912, l1, a+2032, a+2016)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ej
	Fn10157(m, a+4976, a+2000, 622176, 5183088)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = W
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = ek
	if base.I32_wrap_i64(W) != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 1
	cj = *(*int32)(unsafe.Add(b, _consts[1]))
	hB = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	ck = *(*int32)(unsafe.Add(b, uint32(cj+base.I32_trunc_sat_f64_u(hB))))
	bX = base.F64_convert_i32_u(ck)
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = bX
	bZ = bX
m:
	if base.F64_eq(bZ, float64(2)) != 0 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
i:
	m.G0 = a + 4992
	return
a:
	return
h:
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ep
	Fn10157(m, a+2864, a+1968, 622176, 5183160)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = X
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = X
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = er
	Fn9878(m, a+2848, a+1952, a+1936)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = et
	Fn10157(m, a+2832, a+1920, 3152, 5183232)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ev
	Fn10157(m, a+2816, a+1904, 139696, 5183304)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ex
	cq = Fn10129(m, a+1888, 598792, 12)
	b = m.M
	if cq == 0 {
		goto b
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ez
	Fn10157(m, a+4976, a+1872, 622176, 5183376)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aa
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ab
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = Z
	Fn9878(m, a+4976, a+1856, a+1840)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ad
	Fn10157(m, a+4976, a+1824, 3152, 5183448)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = af
	Fn10157(m, a+4976, a+1808, 139696, 5183520)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ah
	cv = Fn10129(m, a+1792, 595240, 10)
	b = m.M
	if cv == 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = eB
	Fn10157(m, a+4976, a+1776, 622176, 5183592)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ak
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aj
	Fn9878(m, a+2800, a+1760, a+1744)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eD
	Fn10157(m, a+4976, a+1728, 622176, 5183664)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ao
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ap
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = an
	Fn9878(m, a+4976, a+1712, a+1696)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ar
	Fn10157(m, a+4976, a+1680, 3152, 5183736)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = at
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eF
	Fn10157(m, a+4976, a+1664, 622176, 5183808)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ax
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = av
	Fn9878(m, a+2768, a+1648, a+1632)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 37
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = B
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	l = d + l1
	az = int64(*(*uint8)(unsafe.Add(b, uint32(l)+1120)))
	hC = *(*float64)(unsafe.Add(b, uint32(l)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = az
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eG
	Fn10157(m, a+4976, a+1616, 487464, 5183880)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aA
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eI
	Fn10157(m, a+2752, a+1600, 3152, 5183952)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eK
	Fn10157(m, a+2736, a+1584, 111656, 5184024)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eM
	Fn10157(m, a+2720, a+1568, 183536, 5184096)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eO
	Fn10157(m, a+2704, a+1552, 111736, 5184168)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eS
	Fn10157(m, a+2672, a+1536, 97168, 5184240)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eU
	Fn10157(m, a+2656, a+1520, 183536, 5184312)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = eW
	Fn10157(m, a+2640, a+1504, 111736, 5184384)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if aD != 1 {
		goto n
	}
	n = base.B2i32(aC == 1) & base.F64_eq(b0, b1)
c:
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_s(n)
	e5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e6
	Fn10157(m, a+2608, a+1424, 97168, 5184456)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e8
	Fn10157(m, a+2592, a+1408, 183536, 5184528)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fa
	Fn5507(m, a+4976, l1, a+1392)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	hD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = aE
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = hD
	if aE&4294967167 != 67 {
		goto o
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fc
p:
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fi
	Fn10157(m, a+2560, a+1360, 3152, 5184600)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fk
	Fn10157(m, a+2544, a+1344, 111656, 5184672)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fm
	Fn10157(m, a+2528, a+1328, 183536, 5184744)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fo
	Fn5507(m, a+2512, l1, a+1312)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if fp&4294967167 != 67 {
		goto q
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = fr
r:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aG
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 4694101424315826176
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = fv
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = 4694101561754779648
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 0
	D = a + 4976
	Fn10143(m, D, 5, a+2256)
	b = m.M
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	hE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	s = Fn10106(m, 0, 2)
	b = m.M
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fy
	Fn10157(m, D, a+1280, 128032, 5184816)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	hF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	E = 3
	Fn9120(m, a+2480, E)
	b = m.M
	hG = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	f = d + base.I32_trunc_sat_f64_u(hG)
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(fz)
	cX = 195
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(cX)
	cY = 7
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(cY)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = hF
	*(*int64)(unsafe.Add(b, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(E)
	F = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	if F != 0 {
		goto s
	}
	cZ = Fn10115(m, 681560)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(cZ)
	aH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aH
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fC
	Fn9394(m, a+4976, a+1264, 2438664, a+1248)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
t:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fE
	Fn10112(m, s, 0, a+1232)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+s))) = 1
	G = 3
	Fn9120(m, a+2464, G)
	b = m.M
	hH = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	g = d + base.I32_trunc_sat_f64_u(hH)
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(fw)
	c1 = 195
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(c1)
	c2 = 72
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(c2)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4694100805840535552
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = hE
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = base.F64_convert_i32_u(s)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(G)
	H = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	if H != 0 {
		goto u
	}
	c3 = Fn10115(m, 681600)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(c3)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aI
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fH
	Fn9394(m, a+4976, a+1216, 2438736, a+1200)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
v:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fP
	Fn9876(m, a+4976, a+1184, a+1168, a+1152, a+1136)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = B
	aJ = int64(*(*uint8)(unsafe.Add(b, uint32(l)+1120)))
	hI = *(*float64)(unsafe.Add(b, uint32(l)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = hI
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aJ
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fQ
	Fn10157(m, a+4976, a+1120, 487464, 5184888)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aK
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fS
	Fn10157(m, a+4976, a+1104, 3152, 5184960)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aM
	Fn10157(m, a+4976, a+1088, 183536, 5185032)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aO
	Fn10157(m, a+4976, a+1072, 111736, 5185104)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aQ
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = fU
	Fn10157(m, a+2688, a+1056, 594632, 5185176)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fW
	Fn10157(m, a+4976, a+1040, 183536, 5185248)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aS
	Fn10157(m, a+4976, a+1024, 111736, 5185320)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = y
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = fX
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if aU != 1 {
		goto w
	}
	o = base.B2i32(y == 1) & base.F64_eq(b2, b3)
d:
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_s(o)
	u = Fn10106(m, 0, 2)
	b = m.M
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f7
	Fn10157(m, a+2624, a+944, 128032, 5185392)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = f9
	J = 3
	Fn9120(m, a+4976, J)
	b = m.M
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = gb
	hJ = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	h = d + base.I32_trunc_sat_f64_u(hJ)
	dg = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(dg)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4688354277037441024
	hK = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = hK
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*uint8)(unsafe.Add(b, uint32(h)+17)) = uint8(gc)
	dh = 7
	*(*uint8)(unsafe.Add(b, uint32(h)+18)) = uint8(dh)
	*(*int64)(unsafe.Add(b, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(J)
	K = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[45])))
	if K != 0 {
		goto x
	}
	di = Fn10115(m, 681688)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(di)
	aV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aV
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gf
	Fn9394(m, a+4976, a+928, 2438808, a+912)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
y:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gh
	Fn10112(m, u, 0, a+896)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+u))) = 1
	L = 3
	Fn9120(m, a+2576, L)
	b = m.M
	hL = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	j = d + base.I32_trunc_sat_f64_u(hL)
	dk = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(dk)
	dl = 18439
	*(*uint16)(unsafe.Add(b, uint32(j)+17)) = uint16(dl)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4694102455107977216
	*(*int64)(unsafe.Add(b, uint32(j)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = base.F64_convert_i32_u(u)
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(L)
	N = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[46])))
	if N != 0 {
		goto z
	}
	dm = Fn10115(m, 681728)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(dm)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aW
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gk
	Fn9394(m, a+4976, a+880, 2438880, a+864)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
A:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gt
	Fn9876(m, a+4976, a+848, a+832, a+816, a+800)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gv
	Fn10157(m, a+4976, a+784, 622144, 5185464)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aX
	Fn10157(m, a+4976, a+768, 139696, 5185536)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aZ
	dr = Fn10129(m, a+752, 215840, 4)
	b = m.M
	if dr == 0 {
		goto B
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gx
	Fn10157(m, a+4976, a+736, 622144, 5185608)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a1
	Fn10157(m, a+4976, a+720, 598072, 5185680)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a3
	du = Fn10129(m, a+704, 598056, 5)
	b = m.M
	if du != 0 {
		goto C
	}
B:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto i
D:
	if base.I32_wrap_i64(w) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bY) != 2 {
		goto b
	}
	goto h
l:
	el = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = em
	Fn9872(m, a+4976, a+1984)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = w
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = en
	bY = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	if w != 1 {
		goto D
	}
	bZ = bY
	goto m
n:
	C = base.I32_wrap_i64(aC)
	r = base.I32_wrap_i64(aD)
	if r&-129 != 67 {
		goto E
	}
	if C&-129 == 67 {
		eX = *(*int64)(unsafe.Add(b, uint32(a)+2712))
		*(*int64)(unsafe.Add(b, uint32(a)+1464)) = eX
		eY = *(*int64)(unsafe.Add(b, uint32(a)+2704))
		*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eY
		eZ = *(*int64)(unsafe.Add(b, uint32(a)+2640))
		*(*int64)(unsafe.Add(b, uint32(a)+1440)) = eZ
		e0 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
		*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e0
		cL = Fn10130(m, a+1456, a+1440)
		b = m.M
		n = cL
		goto c
	}
E:
	if r != C {
		n = 0
		goto c
	}
	if r == 4 {
		e1 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
		*(*int64)(unsafe.Add(b, uint32(a)+1496)) = e1
		e2 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
		*(*int64)(unsafe.Add(b, uint32(a)+1488)) = e2
		e3 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
		*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e3
		e4 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
		*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e4
		cM = Fn10146(m, a+1488, a+1472)
		b = m.M
		n = base.B2i32(cM == 0)
		goto c
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(b0) == base.I32_trunc_sat_f64_u(b1))
	goto c
o:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fe
	Fn9072(m, a+2336, a+1376)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto p
q:
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ft
	Fn9072(m, a+4976, a+1296)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto r
s:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(F)
	goto t
u:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(H)
	goto v
w:
	I = base.I32_wrap_i64(y)
	t = base.I32_wrap_i64(aU)
	if t&-129 != 67 {
		goto F
	}
	if I&-129 == 67 {
		fY = *(*int64)(unsafe.Add(b, uint32(a)+2728))
		*(*int64)(unsafe.Add(b, uint32(a)+984)) = fY
		fZ = *(*int64)(unsafe.Add(b, uint32(a)+2720))
		*(*int64)(unsafe.Add(b, uint32(a)+976)) = fZ
		f0 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
		*(*int64)(unsafe.Add(b, uint32(a)+960)) = f0
		f1 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
		*(*int64)(unsafe.Add(b, uint32(a)+968)) = f1
		dd = Fn10130(m, a+976, a+960)
		b = m.M
		o = dd
		goto d
	}
F:
	if t != I {
		o = 0
		goto d
	}
	if t == 4 {
		f2 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
		*(*int64)(unsafe.Add(b, uint32(a)+1016)) = f2
		f3 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
		*(*int64)(unsafe.Add(b, uint32(a)+1008)) = f3
		f4 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
		*(*int64)(unsafe.Add(b, uint32(a)+992)) = f4
		f5 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
		*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f5
		de = Fn10146(m, a+1008, a+992)
		b = m.M
		o = base.B2i32(de == 0)
		goto d
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(b2) == base.I32_trunc_sat_f64_u(b3))
	goto d
x:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(K)
	goto y
z:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(N)
	goto A
C:
	gy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gz
	Fn10157(m, a+4976, a+688, 127056, 5185752)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = a6
	gA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a5
	Fn9900(m, a+4976, a+672, a+656)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a8
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a7
	Fn6187(m, a+2448, l1, a+640, a+624)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = B
	a9 = int64(*(*uint8)(unsafe.Add(b, uint32(l)+1120)))
	hM = *(*float64)(unsafe.Add(b, uint32(l)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a9
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gC
	Fn10157(m, a+4976, a+608, 487464, 5185824)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ba
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gE
	Fn10157(m, a+4976, a+592, 622176, 5185896)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bc
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gF
	if base.I32_wrap_i64(bc) != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	hN = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	dA = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(hN))))
	b4 = base.F64_convert_i32_u(dA)
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = b4
	b6 = b4
H:
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 2
	O = base.F64_eq(b6, float64(2))
	if O != 0 {
		goto I
	}
	b7 = float64(0)
J:
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = b7
	if O != 0 {
		goto j
	}
e:
	A = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = A
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gL
	if 1 < uint64(A+-1) {
		goto K
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto k
	}
f:
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gR
	v = Fn10106(m, 0, 2)
	b = m.M
	gS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gT
	Fn10157(m, a+4976, a+352, 128032, 5186400)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bx
	Q = 3
	Fn9120(m, a+4976, Q)
	b = m.M
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gV
	hO = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	i = d + base.I32_trunc_sat_f64_u(hO)
	dO = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(dO)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4688354277037441024
	hP = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = hP
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(gW)
	dP = 7
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(dP)
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(Q)
	R = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[47])))
	if R != 0 {
		goto L
	}
	dQ = Fn10115(m, 681808)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(dQ)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bz
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gZ
	Fn9394(m, a+4976, a+336, 2438952, a+320)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
M:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g1
	Fn10112(m, v, 0, a+304)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+v))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 72
	cb = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = cb
	S = 3
	Fn9120(m, a+4976, S)
	b = m.M
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = g3
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	k = d + base.I32_trunc_sat_f64_u(hQ)
	dS = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(dS)
	dT = 18439
	*(*uint16)(unsafe.Add(b, uint32(k)+17)) = uint16(dT)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4694103554619604992
	*(*int64)(unsafe.Add(b, uint32(k)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(k)+40)) = cb
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(S)
	T = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[48])))
	if T != 0 {
		goto N
	}
	dU = Fn10115(m, 681848)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2112)) = base.F64_convert_i32_u(dU)
	bA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bA
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g6
	Fn9394(m, a+4976, a+288, 2439024, a+272)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
O:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = he
	Fn9876(m, a+4976, a+256, a+240, a+224, a+208)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hg
	Fn10157(m, a+4976, a+192, 594632, 5186472)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bB
	Fn10157(m, a+4976, a+176, 594416, 5186544)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bD
	Fn10157(m, a+4976, a+160, 183536, 5186616)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bF
	Fn10157(m, a+4976, a+144, 111736, 5186688)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bH
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hi
	Fn10157(m, a+4976, a+128, 3152, 5186760)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bJ
	Fn10157(m, a+4976, a+112, 111688, 5186832)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bL
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hk
	Fn10157(m, a+4976, a+96, 594632, 5186904)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bN
	Fn10157(m, a+4976, a+80, 183536, 5186976)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bP
	Fn10157(m, a+4976, a+64, 111736, 5187048)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bR
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ho
	Fn10157(m, a+4976, a+48, 622144, 5187120)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bT
	Fn10157(m, a+4976, a+32, 142488, 5187192)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bV
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = hp
	hR = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	U = 5
	Fn9120(m, a+4976, U)
	b = m.M
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hr
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	e = d + base.I32_trunc_sat_f64_u(hS)
	hT = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = hT
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(hs)
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	*(*float64)(unsafe.Add(b, uint32(e)+32)) = hU
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*uint8)(unsafe.Add(b, uint32(e)+17)) = uint8(ht)
	hV = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(e)+40)) = hV
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*uint8)(unsafe.Add(b, uint32(e)+18)) = uint8(hu)
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	*(*float64)(unsafe.Add(b, uint32(e)+48)) = hW
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*uint8)(unsafe.Add(b, uint32(e)+19)) = uint8(hv)
	*(*uint8)(unsafe.Add(b, uint32(e)+20)) = uint8(bV)
	*(*float64)(unsafe.Add(b, uint32(e)+56)) = hR
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(U)
	V = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[49])))
	if V != 0 {
		goto P
	}
	d8 = Fn10115(m, 681968)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(d8)
	bW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bW
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a))) = hy
	Fn9394(m, a+4976, a+16, 2439096, a)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
Q:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(l0))) = hA
	goto i
j:
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gK
	Fn10157(m, a+4976, a+560, 622176, 5185968)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = be
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bf
	bg = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bd
	Fn9878(m, a+4976, a+544, a+528)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bh
	Fn10157(m, a+4976, a+512, 3152, 5186040)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bj
	Fn10157(m, a+4976, a+496, 139696, 5186112)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bl
	dG = Fn10129(m, a+480, 595928, 9)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_s(dG)
	goto e
R:
	if base.I32_wrap_i64(z) == 1 {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = 0
	goto e
G:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gH
	Fn9872(m, a+4976, a+576)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = z
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gI
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	if z != 1 {
		goto R
	}
	b6 = b5
	goto H
I:
	b7 = float64(1)
	goto J
S:
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 2
	P = base.I32_trunc_sat_f64_u(b5)
	if P == 2 {
		goto T
	}
	b8 = float64(0)
U:
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = b8
	if P != 2 {
		goto e
	}
	goto j
T:
	b8 = float64(1)
	goto U
k:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gP
	Fn10157(m, a+4976, a+448, 622176, 5186184)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bo
	bp = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bp
	bq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bn
	Fn9878(m, a+4976, a+432, a+416)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = br
	Fn10157(m, a+4976, a+400, 3152, 5186256)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bt
	Fn10157(m, a+4976, a+384, 139696, 5186328)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bv
	dM = Fn10129(m, a+368, 595240, 10)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_s(dM)
	goto f
K:
	if A == 0 {
		goto f
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gN
	dH = Fn10003(m, a+464)
	b = m.M
	if dH == 0 {
		goto f
	}
	goto k
L:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(R)
	goto M
N:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(T)
	goto O
P:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(V)
	goto Q
}
