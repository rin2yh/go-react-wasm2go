package p34

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p33"
	"unsafe"
)

func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ck, b, cl, cm, cn, co, g, ag, F, cp, cq, cr, cs, ct, h, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, L, cD, cE, cF, ah, k, ai, N int32
	var cG, cH, cI, aj, cJ, cK, cL, cM, cN, ak, al, am, cO, an, ao, l int32
	var ap, O, cP, cQ, cR, aq, cS, cT, cU, cV, cW, cX, cY, cZ, ar, n int32
	var as, P, c0, c1, c2, at, c3, c4, c5, c6, c7, c8, c9, da, au, o int32
	var av, Q, db, dc, dd, aw, de, df, dg, dh, R, di, dj, dk, dl, ax int32
	var G, dm, dn, do, H, dp, dq, S, dr, ds, i, f, dt, du, dv, dw int32
	var dx, dy, ay, p, az, T, dz, dA, dB, aA, dC, dD, dE, dF, dG, aB int32
	var aC, dH, aD, q, aE, U, dI, dJ, dK, aF, dL, dM, dN, dO, dP, dQ int32
	var dR, aG, r, j, aH, aI, V, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, aJ, s, aK, W, d4, d5, d6, aL, d7, d8, d9, ea, eb int32
	var ec, aM, t, aN, X, ed, ee, ef, aO, eg, eh, ei, ej, aP, ek, el int32
	var c, em, en, eo, ep, aQ, eq, er, I, aR, aS, es, et, eu, ev, ew int64
	var ex, ey, ez, aT, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aU, eX, eY, aV, eZ int64
	var e0, aW, aX, e1, e2, e3, e4, e5, e6, e7, e8, aY, aZ, u, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var a0, a1, fr, a2, fs, ft, fu, fv, fw, fx, fy, Y, fz, a3, fA, fB int64
	var fC, fD, v, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, fV, a4, a5, fW, a6, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, a7, a8, Z, f6, f7, f8, f9, ga, aa, gb, gc, gd, w, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, a9, ba, gx, bb, gy, gz, gA, bc, bd, gB, gC, be, bf, gD, gE int64
	var x, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, bg, bh, gV, bi, gW, gX, gY, bj, bk, gZ, g0, g1, g2, g3, g4 int64
	var bl, bm, g5, g6, ab, ac, bn, bo, g7, g8, g9, ha, hb, hc, bp, bq int64
	var hd, he, hf, hg, br, bs, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, bt, bu, ht, hu, hv, hw, hx, hy, bv, bw, hz, hA, bx, by int64
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, y, hL, hM, hN, hO, hP int64
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, bz, bA, h3 int64
	var bB, h4, h5, h6, h7, h8, h9, ia, ad, ib, bC, ic, id, ie, ig, bD int64
	var z, bE, bF, ih, bG, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, bH, bI, iD, iE, iF, iG int64
	var bJ, iH, iI, bK, A, bL, bM, iJ, bN, iK, iL, iM, iN, iO, iP, iQ int64
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6 int64
	var bO, bP, i7, i8, B, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj int64
	var jk, jl, jm, jn, jo, jp, jq, bQ, bR, jr, bS, js, jt, ju, jv, jw int64
	var jx, jy, bT, bU, ae, jz, jA, jB, C, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, bV, bW, jU, bX, jV int64
	var jW, jX, jY, jZ, j0, j1, bY, bZ, b0, j2, j3, b1 int64
	var b2, b3, j4, D, j5, j6, e, j7, j8, j9, ka, kb, J, K, b4, b5 float64
	var kc, b6, b7, b8, b9, kd, ke, kf, kg, E, kh, ca, ki, d, kj, kk float64
	var kl, cb, cc, km, cd, ce, kn, ko, af, cf, kp, cg, ch, kq, kr, ci float64
	var ks, cj float64
	_, _, _, _, _, _ = cp, cu, cv, cO, dt, du
	ck = m.G0
	b = ck - 4672
	m.G0 = b
	if 33030144 <= uint32(b+2624) {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cl-(b+2624)) < 131073 {
		goto L
	}
	Fn1428(m, b+2624)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
L:
	c = 0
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
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = en
	Fn3808(m, b+2608, b+1984, 155224, 1194272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ep
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aQ+-1) {
		goto as
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto M
	}
N:
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hs
	Fn436(m, b+2608, b, b+864)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if S < 6 {
		goto i
	}
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ki) == 0) != 0 {
		goto i
	}
	if S|128 == 195 {
		goto i
	}
	bt = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bu
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	Fn1766(m, b+2368, b+848, b+832)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hw
at:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hA
	Fn1711(m, l4, b+816, b+800)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 7
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bx
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dt = base.B2i32(f != 72)
	du = base.B2i32(f&-129 != 67)
	d = float64(0)
au:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = by
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = by
	if f != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	kj = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(kj))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(dv)
aw:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if hG != 1 {
		goto ax
	}
	kk = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(d, kk) != 0 {
		goto O
	}
ay:
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bY != 7 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	ks = *(*float64)(unsafe.Add(a, uint32(l3)))
	aP = base.I32_trunc_sat_f64_u(ks)
	if aP != 0 {
		goto aA
	}
	cj = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cj
	if aP != 0 {
		goto P
	}
b:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	m.G0 = b + 4672
	return
a:
	return
aC:
	Fn3696(m, 42, 84208)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1512(m, b+2368, 2)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = I
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aR
	*(*int64)(unsafe.Add(a, uint32(l3))) = aR
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = base.I32_wrap_i64(I)
	j4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cp = base.B2i32(F != 72)
	D = float64(0)
aD:
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aS
	es = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aS
	if F != 72 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	j5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	cq = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(j5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(cq)
aF:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if ev != 1 {
		goto aG
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(D, j6) == 0 {
		goto Q
	}
aH:
	if F != 72 {
		goto aI
	}
	if base.F64_gt(D, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto R
	}
	o = base.I32_trunc_sat_f64_u(D)
aJ:
	if 2147483646 < uint32(o) {
		goto S
	}
	if base.F64_ne(D, base.F64_convert_i32_u(o)) != 0 {
		goto S
	}
	kf = *(*float64)(unsafe.Add(a, uint32(l4)))
	av = base.I32_trunc_sat_f64_u(kf)
	Q = g + av
	db = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(db) <= uint32(o) {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(dc) <= uint32(o) {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+dd+o<<3)))
	if x == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(x) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = x
k:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bh
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gV
	if base.I32_wrap_i64(bh) != 0 {
		goto aL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(av)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bi
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gW
	Fn2158(m, b+2544, b+1104, o)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
aL:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gY
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if R < 6 {
		goto m
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kg) == 0) != 0 {
		goto m
	}
	if R|128 == 195 {
		goto m
	}
	bj = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bk
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bk
	Fn1766(m, b+2368, b+1088, b+1072)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g2
aM:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bl
	bm = 4664066752374636544
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bl
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g6
	Fn1711(m, b+2528, b+1056, b+1040)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dk != 1 {
		goto aN
	}
	if ag == 72 {
		goto aO
	}
	if ag != 0 {
		goto aP
	}
	Fn3696(m, 42, 84208)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if aQ == 0 {
		goto N
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = er
	co = Fn3682(m, b+1968)
	a = m.M
	if co == 0 {
		goto N
	}
	goto M
aQ:
	Fn3696(m, 42, 84208)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eu
	Fn2466(m, b+2576, b+1952)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aF
Q:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cu = base.B2i32(h != 72)
	cv = base.B2i32(h&-129 != 67)
	e = float64(0)
aR:
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aT
	eA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eA
	if h != 72 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	j7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(j7))))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(cw)
aT:
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eF != 1 {
		goto T
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if eG != 1 {
		goto T
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_lt(j8, j9) != 0 {
		goto U
	}
	goto b
aG:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ez
	cs = Fn3802(m, b+1936, b+1920)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == -1 {
		goto aH
	}
	goto Q
aU:
	Fn3696(m, 42, 84208)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eC
	Fn2466(m, b+2368, b+1904)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eE
	goto aT
U:
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eO
	Fn3808(m, b+2464, b+1856, 84000, 1675880)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eU
	Fn2472(m, b+2432, b+1840, b+1824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eW
	Fn3808(m, b+2416, b+1808, 3152, 1675952)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if L < 6 {
		goto n
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ka) == 0) != 0 {
		goto n
	}
	if L|128 == 195 {
		goto n
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aU
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eY
	aV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aU
	Fn1766(m, b+2400, b+1792, b+1776)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
aV:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aW
	aX = 4664066752374636544
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aW
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e2
	Fn1711(m, b+2384, b+1760, b+1744)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e5
	Fn2465(m, b+2368, b+1728, b+1712, b+1696)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aY
	if h != 72 {
		goto aW
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto V
	}
	k = base.I32_trunc_sat_f64_u(e)
aX:
	if 2147483646 < uint32(k) {
		goto W
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto W
	}
	kb = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = base.I32_trunc_sat_f64_u(kb)
	N = g + ai
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(cG) <= uint32(k) {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cH) <= uint32(k) {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	u = *(*int64)(unsafe.Add(a, uint32(g+cI+k<<3)))
	if u == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(u) {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = u
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a1
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fr
	if base.I32_wrap_i64(a1) != 0 {
		goto aZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(ai)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a2
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fs
	Fn2158(m, b+2368, b+1584, k)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fu
aZ:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fw
q:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fy
	Fn3808(m, b+2368, b+1568, 120760, 1194344)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Y
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fz
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	J = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	K = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if Y != 1 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	ak = base.B2i32(a3 != 1) | base.F64_ne(K, J)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(ak)
	if ak != 0 {
		goto d
	}
r:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Z
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f6
	if 1 < uint64(Z+-1) {
		goto a1
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto X
	}
s:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aa
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gb
	if 1 < uint64(aa+-1) {
		goto a2
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto Y
	}
t:
	gD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gE
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	e = base.F64_add(ke, float64(1))
	goto aR
T:
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eK
	cy = Fn3802(m, b+1888, b+1872)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != -1 {
		goto b
	}
	goto U
n:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e0
	goto aV
o:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a0
	goto p
aW:
	if h&-129 != 67 {
		goto a3
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fi
	Fn1680(m, b+2368, b+1648, b+1632)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fk
	goto q
V:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a4
	}
	ah = 0
a5:
	k = ah
	goto aX
a4:
	ah = -1
	goto a5
W:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fc
	Fn2472(m, b+2368, b+1616, b+1600)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fe
	goto q
aY:
	if u&4398046511104 != 0 {
		aj = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto p
a3:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fo
	Fn2472(m, b+2368, b+1680, b+1664)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fq
	goto q
e:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if c8 == 0 {
		goto aU
	}
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bc
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bd
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bd
	Fn1560(m, b+2368, b+1232, 155240, b+1216, 1194488, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = be
	goto t
f:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ba
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gx
	if base.I32_wrap_i64(ba) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(as)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bb
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gy
	Fn2158(m, b+2448, b+1248, n)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
a6:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gA
	goto e
u:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a9
	goto f
a7:
	Fn3696(m, 42, 84208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h != 72 {
		goto a8
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	l = base.I32_trunc_sat_f64_u(e)
a9:
	if 2147483646 < uint32(l) {
		goto aa
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto aa
	}
	kc = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = base.I32_trunc_sat_f64_u(kc)
	O = g + ap
	cP = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cP) <= uint32(l) {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(cQ) <= uint32(l) {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	v = *(*int64)(unsafe.Add(a, uint32(g+cR+l<<3)))
	if v == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(v) {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = v
w:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a5
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fW
	if base.I32_wrap_i64(a5) != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(ap)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a6
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fX
	Fn2158(m, b+2368, b+1424, l)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fZ
bb:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f1
x:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if cW == 0 {
		goto a7
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f5
	Fn1560(m, b+2368, b+1408, 120760, b+1392, 1194416, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a7
	goto r
a0:
	al = base.I32_wrap_i64(a3)
	am = base.I32_wrap_i64(Y)
	if am&-129 != 67 {
		goto bc
	}
	if al&-129 == 67 {
		goto bd
	}
bc:
	if am == al {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4607182418800017408
	goto d
bd:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fD
	an = Fn3789(m, b+1552, b+1536)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	if an != 0 {
		goto bf
	}
	b5 = float64(1)
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = b5
	if an != 0 {
		goto r
	}
	goto d
be:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	cO = base.B2i32(base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(J))
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(J) {
		goto bh
	}
	b4 = float64(0)
bi:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = b4
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(J) {
		goto d
	}
	goto r
bh:
	b4 = float64(1)
	goto bi
bf:
	b5 = float64(0)
	goto bg
v:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a4
	goto w
a8:
	if h&-129 != 67 {
		goto bj
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fN
	Fn1680(m, b+2368, b+1488, b+1472)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fP
	goto x
Z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bk
	}
	ao = 0
bl:
	l = ao
	goto a9
bk:
	ao = -1
	goto bl
aa:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fH
	Fn2472(m, b+2368, b+1456, b+1440)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fJ
	goto x
ba:
	if v&4398046511104 != 0 {
		aq = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto w
bj:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fT
	Fn2472(m, b+2368, b+1520, b+1504)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fV
	goto x
X:
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ga
	goto s
a1:
	if Z == 0 {
		goto s
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f8
	cY = Fn3682(m, b+1376)
	a = m.M
	if cY == 0 {
		goto s
	}
	goto X
Y:
	if h != 72 {
		goto bm
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	n = base.I32_trunc_sat_f64_u(e)
bn:
	if 2147483646 < uint32(n) {
		goto ac
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto ac
	}
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = base.I32_trunc_sat_f64_u(kd)
	P = g + as
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(c0) <= uint32(n) {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(c1) <= uint32(n) {
		goto u
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	w = *(*int64)(unsafe.Add(a, uint32(g+c2+n<<3)))
	if w == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(w) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = w
	goto f
a2:
	if aa == 0 {
		goto t
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gd
	cZ = Fn3682(m, b+1360)
	a = m.M
	if cZ == 0 {
		goto t
	}
	goto Y
bm:
	if h&-129 != 67 {
		goto bp
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gn
	Fn1680(m, b+2368, b+1312, b+1296)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gq
	goto e
ab:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bq
	}
	ar = 0
br:
	n = ar
	goto bn
bq:
	ar = -1
	goto br
ac:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gh
	Fn2472(m, b+2368, b+1280, b+1264)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gj
	goto e
bo:
	if w&4398046511104 != 0 {
		at = b + 2368
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto f
bp:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gu
	Fn2472(m, b+2368, b+1344, b+1328)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gw
	goto e
j:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bg
	goto k
aI:
	if F&-129 != 67 {
		goto bs
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gM
	Fn1680(m, b+2368, b+1168, b+1152)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gO
	goto l
R:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bt
	}
	au = 0
bu:
	o = au
	goto aJ
bt:
	au = -1
	goto bu
S:
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gI
	Fn2472(m, b+2560, b+1136, b+1120)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto l
aK:
	if x&4398046511104 != 0 {
		aw = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto k
bs:
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gS
	Fn2472(m, b+2368, b+1200, b+1184)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gU
	goto l
m:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g4
	goto aM
y:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hq
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ca = base.F64_add(kh, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ca
	D = ca
	goto aD
aN:
	if I&4294967295 == 0 {
		goto aQ
	}
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = br
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bs
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hh
	Fn1765(m, b+2368, b+1024, b+1008, b+992)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hm
	H = b + 2480
	goto y
aP:
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bp
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bq
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bp
	Fn1765(m, b+2496, b+912, b+896, b+880)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	H = b + 2496
	goto y
aO:
	E = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	G = base.I32_trunc_sat_f64_u(E)
bv:
	if 2147483646 < uint32(G) {
		goto ae
	}
	if base.F64_ne(E, base.F64_convert_i32_u(G)) != 0 {
		goto ae
	}
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ab
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	Fn3773(m, base.I32_trunc_sat_f64_u(j4), G, b+928)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ac
bw:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hc
	H = b + 2496
	goto y
ad:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bx
	}
	ax = 0
by:
	G = ax
	goto bv
bx:
	ax = -1
	goto by
ae:
	bn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bn
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bo
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	Fn1765(m, b+2480, b+976, b+960, b+944)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto bw
i:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hy
	goto at
av:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hD
	Fn2466(m, b+2368, b+784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hF
	goto aw
O:
	if f != 72 {
		goto bz
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto af
	}
	p = base.I32_trunc_sat_f64_u(d)
bA:
	if 2147483646 < uint32(p) {
		goto ag
	}
	if base.F64_ne(d, base.F64_convert_i32_u(p)) != 0 {
		goto ag
	}
	kl = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = base.I32_trunc_sat_f64_u(kl)
	T = i + az
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dz) <= uint32(p) {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dA) <= uint32(p) {
		goto z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	y = *(*int64)(unsafe.Add(a, uint32(i+dB+p<<3)))
	if y == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(y) {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = y
A:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bA
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h3
	if base.I32_wrap_i64(bA) != 0 {
		goto bC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(az)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h4
	Fn2158(m, b+2368, b+608, p)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h6
bC:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h8
B:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ia
	Fn3808(m, b+2368, b+592, 3152, 1194560)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ad
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ib
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cb = *(*float64)(unsafe.Add(a, uint32(l4)))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if ad != 1 {
		goto bD
	}
	if bC != 1 {
		goto c
	}
	if base.F64_ne(cc, cb) != 0 {
		goto c
	}
ah:
	if f != 72 {
		goto bE
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	q = base.I32_trunc_sat_f64_u(d)
bF:
	if 2147483646 < uint32(q) {
		goto aj
	}
	if base.F64_ne(d, base.F64_convert_i32_u(q)) != 0 {
		goto aj
	}
	km = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = base.I32_trunc_sat_f64_u(km)
	U = i + aE
	dI = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(dI) <= uint32(q) {
		goto bG
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(q) < uint32(dJ) {
		goto bH
	}
bG:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bD
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bF
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ih
	if base.I32_wrap_i64(bF) != 0 {
		goto bI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aE)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ii
	Fn2158(m, b+2512, b+448, q)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
bI:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ik
C:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dP == 0 {
		goto bJ
	}
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bH
	bI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bI
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bI
	Fn1560(m, b+2368, b+432, 120760, b+416, 1194632, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iG
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bJ+-1) {
		goto bK
	}
	cd = *(*float64)(unsafe.Add(a, uint32(l5)))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto ak
	}
	goto b
ax:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hK
	dx = Fn3802(m, b+768, b+752)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != -1 {
		goto ay
	}
	goto O
z:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bz
	goto A
bz:
	if f&-129 != 67 {
		goto bL
	}
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hU
	Fn1680(m, b+2368, b+672, b+656)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hW
	goto B
af:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bM
	}
	ay = 0
bN:
	p = ay
	goto bA
bM:
	ay = -1
	goto bN
ag:
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hO
	Fn2472(m, b+2368, b+640, b+624)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hQ
	goto B
bB:
	if y&4398046511104 != 0 {
		aA = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto A
bL:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h0
	Fn2472(m, b+2368, b+704, b+688)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h2
	goto B
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ko = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = base.F64_convert_i32_u(base.B2i32(d3 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ko) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = af
	cf = float64(0)
	if base.F64_gt(af, cf)|base.F64_lt(af, cf) != 0 {
		goto bO
	}
	if f != 72 {
		goto bP
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto al
	}
	s = base.I32_trunc_sat_f64_u(d)
bQ:
	if 2147483646 < uint32(s) {
		goto am
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto am
	}
	kp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = base.I32_trunc_sat_f64_u(kp)
	W = i + aK
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(d4) <= uint32(s) {
		goto D
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(d5) <= uint32(s) {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	B = *(*int64)(unsafe.Add(a, uint32(i+d6+s<<3)))
	if B == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(B) {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = B
E:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bR
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jr
	if base.I32_wrap_i64(bR) != 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(aK)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	js = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = js
	Fn2158(m, b+2368, b+144, s)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ju
bS:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jw
F:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jy
	Fn3808(m, b+2368, b+128, 119760, 1194776)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bT
bO:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ae
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jz
	if 1 < uint64(ae+-1) {
		goto bT
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto G
	}
an:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = j1
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	ci = base.F64_add(kr, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = ci
	d = ci
	goto au
bD:
	aB = base.I32_wrap_i64(bC)
	aC = base.I32_wrap_i64(ad)
	if aC&-129 != 67 {
		goto bU
	}
	if aB&-129 == 67 {
		goto bV
	}
bU:
	if aC != aB {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cc) == base.I32_trunc_sat_f64_u(cb) {
		goto ah
	}
	goto c
bV:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ig
	dH = Fn3789(m, b+576, b+560)
	a = m.M
	if dH == 0 {
		goto c
	}
	goto ah
bE:
	if f&-129 != 67 {
		goto bW
	}
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iu
	Fn1680(m, b+2368, b+512, b+496)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iw
	goto C
ai:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bX
	}
	aD = 0
bY:
	q = aD
	goto bF
bX:
	aD = -1
	goto bY
aj:
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = io
	Fn2472(m, b+2368, b+480, b+464)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iq
	goto C
bH:
	dK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	z = *(*int64)(unsafe.Add(a, uint32(i+dK+q<<3)))
	if z == 0 {
		bE = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bE
		*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bE
		goto g
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2368)) = z
		goto g
	}
	if z&4398046511104 != 0 {
		aF = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto g
bW:
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iA
	Fn2472(m, b+2368, b+544, b+528)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iC
	goto C
bZ:
	Fn3696(m, 42, 84208)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn3696(m, 42, 84208)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if f != 72 {
		goto b0
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	r = base.I32_trunc_sat_f64_u(d)
b1:
	if 2147483646 < uint32(r) {
		goto ap
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto ap
	}
	j = b + 2368
	kn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = base.I32_trunc_sat_f64_u(kn)
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aI + aH
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(dS) <= uint32(r) {
		goto b2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(r) < uint32(dT) {
		goto b3
	}
b2:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(j))) = bK
h:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bM
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iJ
	if base.I32_wrap_i64(bM) != 0 {
		goto b4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aH)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iK
	Fn2158(m, b+2368, b+288, r)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iM
b4:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iO
H:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if dZ == 0 {
		goto bZ
	}
	bO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bO
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bP
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bP
	Fn1560(m, b+2368, b+272, 155240, b+256, 1194704, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
bK:
	if bJ == 0 {
		goto b
	}
	iH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iI
	dR = Fn3682(m, b+400)
	a = m.M
	if dR == 0 {
		goto b
	}
	goto ak
b0:
	if f&-129 != 67 {
		goto b5
	}
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iY
	Fn1680(m, b+2368, b+352, b+336)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = i0
	goto H
ao:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b6
	}
	aG = 0
b7:
	r = aG
	goto b1
b6:
	aG = -1
	goto b7
ap:
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iS
	Fn2472(m, b+2368, b+320, b+304)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iU
	goto H
b3:
	dU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	A = *(*int64)(unsafe.Add(a, uint32(aI+dU+r<<3)))
	if A == 0 {
		bL = 0
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = bL
		*(*int64)(unsafe.Add(a, uint32(j))) = bL
		goto h
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(j))) = A
		goto h
	}
	if A&4398046511104 != 0 {
		Fn3677(m, j, A)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto h
b5:
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i4
	Fn2472(m, b+2368, b+384, b+368)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = i6
	goto H
D:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bQ
	goto E
bP:
	if f&-129 != 67 {
		goto b8
	}
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ji
	Fn1680(m, b+2368, b+208, b+192)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jk
	goto F
al:
	if base.F64_gt(d, float64(0)) != 0 {
		goto b9
	}
	aJ = 0
ca:
	s = aJ
	goto bQ
b9:
	aJ = -1
	goto ca
am:
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jc
	Fn2472(m, b+2368, b+176, b+160)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = je
	goto F
bR:
	if B&4398046511104 != 0 {
		aL = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto E
b8:
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jo
	Fn2472(m, b+2368, b+240, b+224)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jq
	goto F
G:
	if f != 72 {
		goto cb
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto aq
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto aq
	}
	t = base.I32_trunc_sat_f64_u(d)
cc:
	if 2147483646 < uint32(t) {
		goto ar
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto ar
	}
	kq = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = base.I32_trunc_sat_f64_u(kq)
	X = i + aN
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(ed) <= uint32(t) {
		goto I
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(ee) <= uint32(t) {
		goto I
	}
	ef = *(*int32)(unsafe.Add(a, uint32(X)+4))
	C = *(*int64)(unsafe.Add(a, uint32(i+ef+t<<3)))
	if C == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(C) {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = C
J:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bW
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jU
	if base.I32_wrap_i64(bW) != 0 {
		goto ce
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(aN)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b))) = jV
	Fn2158(m, b+2512, b, t)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
ce:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jX
K:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jZ
	goto an
bT:
	if ae == 0 {
		goto G
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jB
	ec = Fn3682(m, b+112)
	a = m.M
	if ec != 0 {
		goto an
	}
	goto G
I:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bV
	goto J
cb:
	if f&-129 != 67 {
		goto cf
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jL
	Fn1680(m, b+2368, b+64, b+48)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jN
	goto K
aq:
	if base.F64_gt(d, float64(0)) != 0 {
		goto cg
	}
	aM = 0
ch:
	t = aM
	goto cc
cg:
	aM = -1
	goto ch
ar:
	jC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jF
	Fn2472(m, b+2368, b+32, b+16)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jH
	goto K
cd:
	if C&4398046511104 != 0 {
		aO = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto J
cf:
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jR
	Fn2472(m, b+2368, b+96, b+80)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jT
	goto K
P:
	bZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bZ
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b0
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j2
	Fn1560(m, b+2368, b+736, 120760, b+720, 1194848, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	if bY == 0 {
		goto aC
	}
	goto P
aA:
	cj = float64(1)
	goto aB
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bc, a, bd, be, bf, P, Q, R, f, t, S, bg, bh, bi, bj, bk int32
	var T, u, bl, U, j, bm, bn, bo, V, bp, bq, br, bs, bt, bu, bv int32
	var bw, A, W, X, k, Y, B, bx, by, bz, Z, bA, bB, bC, bD, bE int32
	var bF, bG, aa, ab, bH, bI, bJ, bK, bL, bM, v, bN, bO, bP, bQ, bR int32
	var ac, l, ad, C, bS, bT, bU, ae, bV, bW, bX, bY, bZ, b0, b1, af int32
	var ag, b2, b3, b4, b5, b6, b7 int32
	var c, b8, b9, ca, cb, cc, ah, ai, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, aj, n, cp, cq, cr, cs, ct, ak, D, cu, al, cv int64
	var cw, am, E, cx, cy, cz, cA, cB, an, ao, ap, cC, cD, aq, cE, cF int64
	var ar, cG, cH, cI, w, o, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, as, F, cW, at, cX, au, cY, av, G, cZ, aw, ax, c0 int64
	var c1, ay, az, c2, c3, aA, aB, aC, c4, c5, c6, c7, c8, c9, aD, aE int64
	var da, db, aF, dc, dd, de, aG, g, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, x, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, r int64
	var dB, dC, dD, H, dE, dF, dG, dH, dI, p, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, aH, I, dW, aI, dX, dY, aJ, J, dZ int64
	var aK, aL, d0, d1, aM, aN, d2, d3, aO, aP, aQ, d4, d5, d6, d7, d8 int64
	var d9, aR, aS, ea, eb, aT, ec, ed, ee, K, h, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, y, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA int64
	var q, aU, L, aV, d, aW, eB, eC, eD, aX, aY, aZ, eE, eF, a0, i float64
	var z, eG, eH, eI, a1, a2, a3, a4, eJ, a5, a6, a7, e, s, eK, eL float64
	var N, eM, eN, eO, eP, a8, a9, ba, bb, eQ, O float64
	_ = bN
	bc = m.G0
	a = bc - 3584
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto p
	}
	bd = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bd-(a+1504)) < 131073 {
		goto p
	}
	Fn1428(m, a+1504)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
p:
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
	b8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if b8 == 1 {
		P = l3
		goto E
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ca
	Fn1524(m, a+3568, a+1184)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	P = a + 3568
E:
	q = *(*float64)(unsafe.Add(b, uint32(P)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
G:
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l3))) = base.F64_convert_i32_u(int32(uint32(R)>>2) & 1)
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	t = f + l1
	d = float64(0)
H:
	S = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if S == 72 {
		goto I
	}
	cb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cc
	Fn2466(m, a+3568, a+1168)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = aW
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ai
	if ah != ai {
		goto J
	}
	if base.F64_lt(d, aW) != 0 {
		goto q
	}
r:
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(b, uint32(l0))) = aj
	m.G0 = a + 3584
	return
a:
	return
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		Q = 0
		goto K
	}
	aU = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aU)), q)
	if base.F64_lt(L, float64(0)) != 0 {
		goto L
	}
	aV = L
M:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
K:
	R = Q
	goto G
L:
	aV = base.F64_add(L, aU)
	goto M
s:
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = E
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cx
	Fn3808(m, a+1472, a+1008, 140544, 1207088)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cB
	Fn3808(m, a+3568, a+992, 155704, 1207160)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = an
	ap = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(ap+-1) {
		goto N
	}
	aY = *(*float64)(unsafe.Add(b, uint32(l3)))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto t
	}
u:
	a7 = float64(0)
	v = *(*int32)(unsafe.Add(b, uint32(a)+1496))
	e = a7
	r = 0
	s = a7
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = e
	bN = base.B2i32(v != 72)
	if v != 72 {
		goto O
	}
	eK = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	bO = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(eK))))
	H = 1
	N = base.F64_convert_i32_u(bO)
P:
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = N
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if dE != 1 {
		goto w
	}
	if H != 1 {
		goto w
	}
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	if base.F64_lt(eM, N) == 0 {
		goto b
	}
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = e
	if v != 72 {
		goto R
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto x
	}
	l = base.I32_trunc_sat_f64_u(e)
S:
	if 2147483646 < uint32(l) {
		goto y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(l)) != 0 {
		goto y
	}
	eN = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	ad = base.I32_trunc_sat_f64_u(eN)
	C = f + ad
	bS = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bS) <= uint32(l) {
		goto h
	}
	bT = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bT) <= uint32(l) {
		goto h
	}
	bU = *(*int32)(unsafe.Add(b, uint32(C)+4))
	p = *(*int64)(unsafe.Add(b, uint32(f+bU+l<<3)))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = p
i:
	I = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = I
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dW
	if base.I32_wrap_i64(I) != 0 {
		aJ = I
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(ad)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aI
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dX
	Fn2158(m, a+1376, a+336, l)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	aJ = dY
U:
	eP = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	J = aJ
	a8 = eP
V:
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = J
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dZ
	Fn3808(m, a+3568, a+320, 148400, 1207664)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aK
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d1
	Fn3808(m, a+3568, a+304, 134536, 1207736)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aM
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d3
	Fn3808(m, a+3568, a+288, 155648, 1207808)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = s
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if aQ != 1 {
		goto W
	}
	if r != 1 {
		goto c
	}
	if base.F64_ne(a9, s) != 0 {
		goto c
	}
d:
	ee = int64(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ee
	eQ = *(*float64)(unsafe.Add(b, uint32(t)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = eQ
	O = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	K = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if base.I32_wrap_i64(K) != 7 {
		goto X
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto Y
	}
X:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = h
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	Fn467(m, a+3568, l1, a+176, a+160, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eq
	e = base.F64_add(e, float64(1))
	r = K
	s = O
	goto v
g:
	D = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = D
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cu
	if base.I32_wrap_i64(D) != 0 {
		am = D
		goto Z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(T)
	al = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = al
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cv
	Fn2158(m, a+1456, a+1024, j)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	am = cw
Z:
	eD = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	aX = eD
	E = am
	goto s
j:
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = ak
	goto g
k:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	eC = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	aX = eC
	E = ct
	goto s
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(d)
ab:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	bm = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(bm) <= uint32(j) {
		goto j
	}
	bn = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(bn) <= uint32(j) {
		goto j
	}
	bo = *(*int32)(unsafe.Add(b, uint32(u)+4))
	n = *(*int64)(unsafe.Add(b, uint32(f+bo+j<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = n
	goto g
I:
	eB = *(*float64)(unsafe.Add(b, uint32(l2)))
	T = base.I32_trunc_sat_f64_u(eB)
	u = f + T
	bl = *(*int32)(unsafe.Add(b, uint32(u)))
	if base.F64_lt(d, base.F64_convert_i32_u(bl)) != 0 {
		goto aa
	}
	goto r
q:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = d
	if S&-129 != 67 {
		goto ad
	}
	ch = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ck
	Fn1680(m, a+3568, a+1088, a+1072)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto k
J:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cg
	bh = Fn3802(m, a+1152, a+1136)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != -1 {
		goto r
	}
	goto q
ad:
	cl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = co
	Fn2472(m, a+3568, a+1120, a+1104)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto k
z:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ae
	}
	U = 0
af:
	j = U
	goto ab
ae:
	U = -1
	goto af
A:
	cp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cs
	Fn2472(m, a+3568, a+1056, a+1040)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto k
ac:
	if n&4398046511104 != 0 {
		V = a + 3568
		*(*int64)(unsafe.Add(b, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
b:
	d = base.F64_add(d, float64(1))
	goto H
t:
	aq = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1496)))
	if aq != 72 {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	bu = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(eE))))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(bu)
	A = a + 1472
B:
	eF = *(*float64)(unsafe.Add(b, uint32(A)))
	a0 = base.F64_add(eF, float64(-1))
	if base.F64_ge(a0, float64(0)) == 0 {
		goto b
	}
	W = base.I32_wrap_i64(aq)
	i = a0
	w = 0
	z = float64(0)
ah:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = i
	if W != 72 {
		goto ai
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto C
	}
	k = base.I32_trunc_sat_f64_u(i)
aj:
	if 2147483646 < uint32(k) {
		goto D
	}
	if base.F64_ne(i, base.F64_convert_i32_u(k)) != 0 {
		goto D
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	Y = base.I32_trunc_sat_f64_u(eG)
	B = f + Y
	bx = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(bx) <= uint32(k) {
		goto l
	}
	by = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(by) <= uint32(k) {
		goto l
	}
	bz = *(*int32)(unsafe.Add(b, uint32(B)+4))
	o = *(*int64)(unsafe.Add(b, uint32(f+bz+k<<3)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = o
m:
	F = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = F
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cW
	if base.I32_wrap_i64(F) != 0 {
		av = F
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(Y)
	at = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = at
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cX
	Fn2158(m, a+3568, a+832, k)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = au
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cY
	av = au
al:
	eI = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	G = av
	a1 = eI
am:
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = G
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cZ
	Fn3808(m, a+3568, a+816, 148400, 1207232)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aw
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c1
	Fn3808(m, a+3568, a+800, 134536, 1207304)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ay
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c3
	Fn3808(m, a+3568, a+784, 155648, 1207376)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = z
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if aC != 1 {
		goto an
	}
	if w != 1 {
		goto e
	}
	if base.F64_ne(a2, z) != 0 {
		goto e
	}
f:
	de = int64(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = de
	eJ = *(*float64)(unsafe.Add(b, uint32(t)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = eJ
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if base.I32_wrap_i64(aG) != 7 {
		goto ao
	}
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto ap
	}
ao:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = g
	df = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g
	Fn467(m, a+3568, l1, a+672, a+656, a+640, a+624, a+608, a+592, a+576)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dq
aq:
	a6 = base.F64_add(i, float64(-1))
	if base.F64_ge(a6, float64(0)) != 0 {
		i = a6
		w = aG
		z = a5
		goto ah
	}
	goto b
N:
	if ap == 0 {
		goto u
	}
	cC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cD
	bt = Fn3682(m, a+976)
	b = m.M
	if bt == 0 {
		goto u
	}
	goto t
ag:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cF
	Fn2466(m, a+3568, a+960)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ar
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cG
	if ar == 1 {
		A = a + 1472
		goto B
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cI
	Fn1524(m, a+3568, a+944)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	A = a + 3568
	goto B
l:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = as
	goto m
n:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	eH = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	G = cV
	a1 = eH
	goto am
ai:
	if W&-129 != 67 {
		goto ar
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cQ
	Fn1680(m, a+3568, a+896, a+880)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto n
C:
	if base.F64_gt(i, float64(0)) != 0 {
		goto as
	}
	X = 0
at:
	k = X
	goto aj
as:
	X = -1
	goto at
D:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cM
	Fn2472(m, a+3568, a+864, a+848)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto n
ak:
	if o&4398046511104 != 0 {
		Z = a + 3568
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
ar:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cU
	Fn2472(m, a+3568, a+928, a+912)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto n
e:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c9
	Fn3808(m, a+3568, a+736, 134600, 1207448)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aD
	da = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = db
	Fn2476(m, a+1328, a+720, a+704)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if 1 < uint64(aF+-1) {
		goto au
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto f
	}
	goto b
an:
	aa = base.I32_wrap_i64(w)
	ab = base.I32_wrap_i64(aC)
	if ab&-129 != 67 {
		goto av
	}
	if aa&-129 == 67 {
		goto aw
	}
av:
	if ab != aa {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a2) != base.I32_trunc_sat_f64_u(z) {
		goto e
	}
	goto f
aw:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c7
	bH = Fn3789(m, a+768, a+752)
	b = m.M
	if bH != 0 {
		goto f
	}
	goto e
au:
	if aF == 0 {
		goto f
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dd
	bK = Fn3682(m, a+688)
	b = m.M
	if bK != 0 {
		goto b
	}
	goto f
ap:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = x
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dy
	Fn3635(m, a+3568, a+560, a+544, a+528, a+512, a+496)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dA
	goto aq
O:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dC
	Fn2466(m, a+3568, a+480)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	eL = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	H = dD
	N = eL
	goto P
w:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dI
	bQ = Fn3802(m, a+464, a+448)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != -1 {
		goto b
	}
	goto Q
h:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aH
	goto i
o:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	eO = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	J = dV
	a8 = eO
	goto V
R:
	if v&-129 != 67 {
		goto ax
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dQ
	Fn1680(m, a+3568, a+400, a+384)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto o
x:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ay
	}
	ac = 0
az:
	l = ac
	goto S
ay:
	ac = -1
	goto az
y:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dM
	Fn2472(m, a+3568, a+368, a+352)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto o
T:
	if p&4398046511104 != 0 {
		ae = a + 3568
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
ax:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dU
	Fn2472(m, a+3568, a+432, a+416)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto o
c:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d9
	Fn3808(m, a+3568, a+240, 134600, 1207880)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eb
	Fn2476(m, a+1248, a+224, a+208)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(aT+-1) {
		goto aA
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto b
	}
	goto d
W:
	af = base.I32_wrap_i64(r)
	ag = base.I32_wrap_i64(aQ)
	if ag&-129 != 67 {
		goto aB
	}
	if af&-129 == 67 {
		goto aC
	}
aB:
	if ag != af {
		goto c
	}
	if base.I32_trunc_sat_f64_u(a9) != base.I32_trunc_sat_f64_u(s) {
		goto c
	}
	goto d
aC:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d7
	b2 = Fn3789(m, a+272, a+256)
	b = m.M
	if b2 != 0 {
		goto d
	}
	goto c
aA:
	if aT == 0 {
		goto d
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ed
	b5 = Fn3682(m, a+192)
	b = m.M
	if b5 != 0 {
		goto b
	}
	goto d
Y:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = y
	er = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = es
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	et = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a))) = ey
	Fn3635(m, a+3568, a+64, a+48, a+32, a+16, a)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = eA
	e = base.F64_add(e, float64(1))
	r = K
	s = O
	goto v
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var fk, b, fl, fm, bv, c, P, fn, Q, aN, fo, bw, bx, by, fp, fq int32
	var bz, l, fr, R, aO, fs, bA, bB, bC, bD, ft, bE, n, fu, S, aP int32
	var fv, bF, bG, bH, fw, fx, fy, bI, o, fz, T, aQ, fA, bJ, bK, bL int32
	var fB, fC, fD, bM, p, fE, U, aR, fF, bN, bO, bP, fG, fH, bQ, aS int32
	var bR, q, fI, V, aT, fJ, bS, bT, bU, bV, fK, bW, bX, r, fL, W int32
	var aU, fM, bY, bZ, b0, fN, fO, b1, d, fP, X, aV, fQ, b2, b3, b4 int32
	var b5, fR, fS, Y, aW, fT, b6, b7, b8, b9, fU, fV, ca, s, fW, Z int32
	var aX, fX, cb, cc, cd, ce, fY, fZ, cf, t, f0, aa, aY, f1, cg, ch int32
	var ci, cj, f2, ck, ab, f3, ac, aZ, f4, cl, cm, cn, f5, f6, f7, f8 int32
	var co, u, f9, ad, a0, ga, cp, cq, cr, cs, gb, ct, ae, gc, af, a1 int32
	var gd, cu, cv, cw, ge, gf, gg, cx, v, gh, ag, a2, gi, cy, cz, cA int32
	var cB, gj, gk, ah, a3, gl, cC, cD, cE, cF, gm, gn, cG, w, gp, ai int32
	var a4, gq, cH, cI, cJ, cK, gr, gs, aj, a5, gt, cL, cM, cN, cO, gu int32
	var gv, ak, a6, gw, cP, cQ, cR, cS, gx, gy, cT, x, gz, al, a7, gA int32
	var cU, cV, cW, cX, gB, gC, cY, y, gD, am, a8, gE, cZ, c0, c1, c2 int32
	var gF, gG, gH, c3, z, gI, an, a9, gJ, c4, c5, c6, c7, gK, gL, gM int32
	var c8, A, gN, ao, ba, gO, c9, da, db, dc, gP, dd, B, gQ, ap, bb int32
	var gR, de, df, dg, dh, gS, di, C, gT, aq, bc, gU, dj, dk, dl, dm int32
	var gV, dn, D, gW, ar, bd, gX, do, dp, dq, dr, gY, ds, E, gZ, as int32
	var be, g0, dt, du, dv, dw, g1, dx, F, g2, at, bf, g3, dy, dz, dA int32
	var g4, g5, dB, au, g6, av, bg, g7, dC, dD, dE, g8, g9, dF, G, ha int32
	var aw, bh, hb, dG, dH, dI, dJ, hc, dK, H, hd, ax, bi, he, dL, dM int32
	var dN, hf, hg, hh, hi, dO, I, hj, ay, bj, hk, dP, dQ, dR, dS, hl int32
	var dT, az, hm, aA, bk, hn, dU, dV, dW, ho, hp, hq, dX, aB, hr, aC int32
	var bl, hs, dY, dZ, d0, ht, hu, hv, hw, d1, J, hx, aD, bm, hy, d2 int32
	var d3, d4, d5, hz, d6, d7, d8, bn, aE, hA, hB, hC, hD, K, hE, d9 int32
	var aF, ea, eb, hF, L, hG, aG, bo, hH, ec, ed, ee, ef, hI, eg, eh int32
	var hJ, hK, hL, hM, ei, ej, bp, aH, hN, hO, hP, N, aI, ek, hQ, hR int32
	var hS, hT, hU, el, O, hV, aJ, bq, hW, em, en, eo, ep, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii int32
	var e, f, ij, ik, il, im, in, io, eq, ip, iq, ir, is, er, es, et int64
	var it, iu, iv, iw, ix, eu, iy, iz, iA, iB, iC, ev, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, ew, ex, ey, iP, iQ, iR, iS, iT int64
	var g, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, ez, i6, i7 int64
	var i8, i9, ja, jb, jc, eA, jd, je, jf, jg, jh, ji, jj, jk, jl, eB int64
	var eC, jm, jn, jo, eD, jp, jq, jr, js, aK, aL, jt, ju, jv, jw, jx int64
	var jy, jz, jA, eE, jB, jC, jD, jE, eF, jF, jG, jH, jI, jJ, eG, jK int64
	var jL, jM, jN, eH, jO, jP, jQ, jR, eI, jS, jT, jU, jV, jW, eJ, jX int64
	var jY, jZ, j0, j1, eK, j2, j3, j4, j5, eL, eM, j6, j7, j8, eN, j9 int64
	var ka, kb, kc, eO, eP, kd, ke, kf, eQ, kg, kh, ki, kj, kk, eR, kl int64
	var km, kn, ko, kp, eS, kq, kr, ks, kt, ku, kv, kw, eT, kx, ky, kz int64
	var kA, kB, eU, kC, kD, kE, kF, kG, kH, eV, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, eW, kV, kW, kX, kY, eX, kZ, k0, k1 int64
	var k2, k3, eY, eZ, h, e0, k4, k5, k6, e1, k7, k8, k9, la, br, e2 int64
	var lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, e3, e4, i, e5 int64
	var ln, lo, lp, e6, lq, lr, ls, lt, lu, lv, lw, bs, lx, ly, lz, lA int64
	var aM, lB, e7, e8, j, e9, lC, lD, lE, lF, fa, lG, lH, lI, lJ, lK int64
	var lL, lM, fb, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ int64
	var ma, mb, fc, mc, md, me, fd, mf, mg, mh, mi, mj, mk, fe int64
	var ml, mm, mn, mo, mp, mq, ff, mr, k, bt, ms, mt, mu, mv, mw, mx float64
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN float64
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 float64
	var m4, m5, m6, m7, m8, fg, m9, na, nb, fh, fi, fj, bu, nc, nd float64
	fk = m.G0
	b = fk - 3968
	m.G0 = b
	if 33030144 <= uint32(b+1872) {
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fl-(b+1872)) < 131073 {
		goto c
	}
	Fn1428(m, b+1872)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(f) == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 4607182418800017408
	bv = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ml = *(*float64)(unsafe.Add(a, uint32(l3)))
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ij == 7 {
		goto ar
	}
	P = bv
as:
	if P == 0 {
		Q = bv
		goto at
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fn
at:
	if Q == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[4])))
	if int32(uint32(aN)>>16) != Q {
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bw = c + fo
	bx = aN & 65535
	by = bx << 3
	*(*int64)(unsafe.Add(a, uint32(bw+by+aN&65528)+8)) = 4607182418800017408
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))) = uint8(fp)
au:
	bz = 0
	mm = *(*float64)(unsafe.Add(a, uint32(l3)))
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if io == 7 {
		goto av
	}
	l = bz
aw:
	if l == 0 {
		R = bz
		goto ax
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	R = fr
ax:
	if R == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[5])))
	if int32(uint32(aO)>>16) != R {
		goto e
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bA = c + fs
	bB = aO & 65535
	bC = 3
	bD = bB << (uint(bC) % 32)
	mn = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(bA+bD+aO&65528)+8)) = mn
	*(*uint8)(unsafe.Add(a, uint32(bA+bB+bD&524224))) = uint8(eq)
	if uint32(base.I32_wrap_i64(eq)) < uint32(bC) {
		goto f
	}
	Fn3725(m, l)
	a = m.M
f:
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	et = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = et
	bE = 0
	mo = *(*float64)(unsafe.Add(a, uint32(l3)))
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if it == et {
		goto ay
	}
	n = bE
az:
	if n == 0 {
		S = bE
		goto aA
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	S = fu
aA:
	if S == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[6])))
	if int32(uint32(aP)>>16) != S {
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bF = c + fv
	bG = aP & 65535
	bH = bG << 3
	*(*int64)(unsafe.Add(a, uint32(bF+bH+aP&65528)+8)) = 0
	fw = 7
	*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))) = uint8(fw)
	Fn3725(m, n)
	a = m.M
aB:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if fy == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	eu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eu
	bI = 0
	mp = *(*float64)(unsafe.Add(a, uint32(l3)))
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iy == eu {
		goto aD
	}
	o = bI
aE:
	if o == 0 {
		T = bI
		goto aF
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	T = fz
aF:
	if T == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[7])))
	if int32(uint32(aQ)>>16) != T {
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bJ = c + fA
	bK = aQ & 65535
	bL = bK << 3
	*(*int64)(unsafe.Add(a, uint32(bJ+bL+aQ&65528)+8)) = 0
	fB = 7
	*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))) = uint8(fB)
	Fn3725(m, o)
	a = m.M
aG:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if fD == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	ev = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ev
	bM = 0
	mq = *(*float64)(unsafe.Add(a, uint32(l3)))
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iD == ev {
		goto aI
	}
	p = bM
aJ:
	if p == 0 {
		U = bM
		goto aK
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	U = fE
aK:
	if U == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[8])))
	if int32(uint32(aR)>>16) != U {
		goto i
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bN = c + fF
	bO = aR & 65535
	bP = bO << 3
	*(*int64)(unsafe.Add(a, uint32(bN+bP+aR&65528)+8)) = 0
	fG = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))) = uint8(fG)
	Fn3725(m, p)
	a = m.M
aL:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iJ
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(l1)
	bQ = c + l1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[9]))))
	ff = *(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = base.I64_extend_i32_u(aS) & 255
	bR = 0
	mr = *(*float64)(unsafe.Add(a, uint32(l3)))
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iK == 7 {
		goto aM
	}
	q = bR
aN:
	if q == 0 {
		V = bR
		goto aO
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	V = fI
aO:
	if V == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[11])))
	if int32(uint32(aT)>>16) != V {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bS = c + fJ
	bT = aT & 65535
	bU = 3
	bV = bT << (uint(bU) % 32)
	*(*float64)(unsafe.Add(a, uint32(bS+bV+aT&65528)+8)) = ff
	*(*uint8)(unsafe.Add(a, uint32(bS+bT+bV&524224))) = uint8(aS)
	if uint32(aS&255) < uint32(bU) {
		goto k
	}
	Fn3725(m, q)
	a = m.M
k:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ew
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	ey = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ey
	bW = 0
	bX = base.I32_trunc_sat_f64_u(k)
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iP == ey {
		goto aP
	}
	r = bW
aQ:
	if r == 0 {
		W = bW
		goto aR
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	W = fL
aR:
	if W == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[12])))
	if int32(uint32(aU)>>16) != W {
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bY = c + fM
	bZ = aU & 65535
	b0 = bZ << 3
	*(*int64)(unsafe.Add(a, uint32(bY+b0+aU&65528)+8)) = 0
	fN = 7
	*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))) = uint8(fN)
	Fn3725(m, r)
	a = m.M
aS:
	g = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = k
	b1 = 0
	if f == 7 {
		goto aT
	}
	d = b1
aU:
	if d == 0 {
		X = b1
		goto aV
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	X = fP
aV:
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if X == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[13])))
	if int32(uint32(aV)>>16) != X {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b2 = c + fQ
	b3 = aV & 65535
	b4 = 3
	b5 = b3 << (uint(b4) % 32)
	*(*float64)(unsafe.Add(a, uint32(b2+b5+aV&65528)+8)) = bt
	*(*uint8)(unsafe.Add(a, uint32(b2+b3+b5&524224))) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < uint32(b4) {
		goto n
	}
	Fn3725(m, d)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = bt
	if d != 0 {
		goto aW
	}
	Y = 0
aX:
	if Y == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[14])))
	if int32(uint32(aW)>>16) != Y {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b6 = c + fT
	b7 = aW & 65535
	b8 = 3
	b9 = b7 << (uint(b8) % 32)
	*(*float64)(unsafe.Add(a, uint32(b6+b9+aW&65528)+8)) = bt
	*(*uint8)(unsafe.Add(a, uint32(b6+b7+b9&524224))) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < uint32(b8) {
		goto p
	}
	Fn3725(m, d)
	a = m.M
p:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i4
	fV = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if fV == 0 {
		goto aY
	}
	ca = 0
	ms = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if i5 == 7 {
		goto aZ
	}
	s = ca
a0:
	if s == 0 {
		Z = ca
		goto a1
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	Z = fW
a1:
	if Z == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[15])))
	if int32(uint32(aX)>>16) != Z {
		goto q
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	fX = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	cb = c + fX
	cc = aX & 65535
	cd = 3
	ce = cc << (uint(cd) % 32)
	mt = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(cb+ce+aX&65528)+8)) = mt
	*(*uint8)(unsafe.Add(a, uint32(cb+cc+ce&524224))) = uint8(ez)
	if uint32(base.I32_wrap_i64(ez)) < uint32(cd) {
		goto r
	}
	Fn3725(m, s)
	a = m.M
r:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jb
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if fZ == 0 {
		goto a2
	}
	cf = 0
	mu = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if jc == 7 {
		goto a3
	}
	t = cf
a4:
	if t == 0 {
		aa = cf
		goto a5
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	aa = f0
a5:
	if aa == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[16])))
	if int32(uint32(aY)>>16) != aa {
		goto s
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	f1 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	cg = c + f1
	ch = aY & 65535
	ci = 3
	cj = ch << (uint(ci) % 32)
	mv = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(cg+cj+aY&65528)+8)) = mv
	*(*uint8)(unsafe.Add(a, uint32(cg+ch+cj&524224))) = uint8(eA)
	if uint32(base.I32_wrap_i64(eA)) < uint32(ci) {
		goto t
	}
	Fn3725(m, t)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	ck = 0
	mw = *(*float64)(unsafe.Add(a, uint32(l3)))
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jh == 7 {
		goto a6
	}
	ab = ck
a7:
	if ab == 0 {
		ac = ck
		goto a8
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = f3
a8:
	if ac == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[17])))
	if int32(uint32(aZ)>>16) != ac {
		goto u
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	cl = c + f4
	cm = aZ & 65535
	cn = cm << 3
	*(*int64)(unsafe.Add(a, uint32(cl+cn+aZ&65528)+8)) = 0
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cl+cm+cn&524224))) = uint8(f5)
a9:
	eB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eB
	eC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eC
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eC
	Fn1058(m, b+1840, b+1168)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if f8 == 0 {
		goto ba
	}
	co = 0
	mx = *(*float64)(unsafe.Add(a, uint32(l3)))
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jo == 7 {
		goto bb
	}
	u = co
bc:
	if u == 0 {
		ad = co
		goto bd
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	ad = f9
bd:
	if ad == 0 {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[18])))
	if int32(uint32(a0)>>16) != ad {
		goto v
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	ga = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	cp = c + ga
	cq = a0 & 65535
	cr = 3
	cs = cq << (uint(cr) % 32)
	my = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(cp+cs+a0&65528)+8)) = my
	*(*uint8)(unsafe.Add(a, uint32(cp+cq+cs&524224))) = uint8(eD)
	if uint32(base.I32_wrap_i64(eD)) < uint32(cr) {
		goto w
	}
	Fn3725(m, u)
	a = m.M
w:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	ct = 0
	mz = *(*float64)(unsafe.Add(a, uint32(l3)))
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jt == 7 {
		goto be
	}
	ae = ct
bf:
	if ae == 0 {
		af = ct
		goto bg
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = gc
bg:
	if af == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[19])))
	if int32(uint32(a1)>>16) != af {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	cu = c + gd
	cv = a1 & 65535
	cw = cv << 3
	*(*int64)(unsafe.Add(a, uint32(cu+cw+a1&65528)+8)) = 0
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(cu+cv+cw&524224))) = uint8(ge)
bh:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jz
	gg = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if gg == 0 {
		goto bi
	}
	cx = 0
	mA = *(*float64)(unsafe.Add(a, uint32(l3)))
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jA == 7 {
		goto bj
	}
	v = cx
bk:
	if v == 0 {
		ag = cx
		goto bl
	}
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	ag = gh
bl:
	if ag == 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+ag<<2&28)+uint32(_consts[20])))
	if int32(uint32(a2)>>16) != ag {
		goto y
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gi = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	cy = c + gi
	cz = a2 & 65535
	cA = 3
	cB = cz << (uint(cA) % 32)
	mB = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(cy+cB+a2&65528)+8)) = mB
	*(*uint8)(unsafe.Add(a, uint32(cy+cz+cB&524224))) = uint8(eE)
	if uint32(base.I32_wrap_i64(eE)) < uint32(cA) {
		goto z
	}
	Fn3725(m, v)
	a = m.M
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = k
	if d != 0 {
		goto bm
	}
	ah = 0
bn:
	if ah == 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[21])))
	if int32(uint32(a3)>>16) != ah {
		goto A
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gl = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cC = c + gl
	cD = a3 & 65535
	cE = 3
	cF = cD << (uint(cE) % 32)
	mC = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(cC+cF+a3&65528)+8)) = mC
	*(*uint8)(unsafe.Add(a, uint32(cC+cD+cF&524224))) = uint8(eF)
	if uint32(base.I32_wrap_i64(eF)) < uint32(cE) {
		goto B
	}
	Fn3725(m, d)
	a = m.M
B:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if gn == 0 {
		goto bo
	}
	cG = 0
	mD = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if jJ == 7 {
		goto bp
	}
	w = cG
bq:
	if w == 0 {
		ai = cG
		goto br
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	ai = gp
br:
	if ai == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[22])))
	if int32(uint32(a4)>>16) != ai {
		goto C
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gq = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	cH = c + gq
	cI = a4 & 65535
	cJ = 3
	cK = cI << (uint(cJ) % 32)
	mE = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(cH+cK+a4&65528)+8)) = mE
	*(*uint8)(unsafe.Add(a, uint32(cH+cI+cK&524224))) = uint8(eG)
	if uint32(base.I32_wrap_i64(eG)) < uint32(cJ) {
		goto D
	}
	Fn3725(m, w)
	a = m.M
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = k
	if d != 0 {
		goto bs
	}
	aj = 0
bt:
	if aj == 0 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[23])))
	if int32(uint32(a5)>>16) != aj {
		goto E
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gt = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cL = c + gt
	cM = a5 & 65535
	cN = 3
	cO = cM << (uint(cN) % 32)
	mF = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(cL+cO+a5&65528)+8)) = mF
	*(*uint8)(unsafe.Add(a, uint32(cL+cM+cO&524224))) = uint8(eH)
	if uint32(base.I32_wrap_i64(eH)) < uint32(cN) {
		goto F
	}
	Fn3725(m, d)
	a = m.M
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = k
	if d != 0 {
		goto bu
	}
	ak = 0
bv:
	if ak == 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+ak<<2&28)+uint32(_consts[24])))
	if int32(uint32(a6)>>16) != ak {
		goto G
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gw = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cP = c + gw
	cQ = a6 & 65535
	cR = 3
	cS = cQ << (uint(cR) % 32)
	mG = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(cP+cS+a6&65528)+8)) = mG
	*(*uint8)(unsafe.Add(a, uint32(cP+cQ+cS&524224))) = uint8(eI)
	if uint32(base.I32_wrap_i64(eI)) < uint32(cR) {
		goto H
	}
	Fn3725(m, d)
	a = m.M
H:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if gy == 0 {
		goto bw
	}
	cT = 0
	mH = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if jW == 7 {
		goto bx
	}
	x = cT
by:
	if x == 0 {
		al = cT
		goto bz
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	al = gz
bz:
	if al == 0 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[25])))
	if int32(uint32(a7)>>16) != al {
		goto I
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gA = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	cU = c + gA
	cV = a7 & 65535
	cW = 3
	cX = cV << (uint(cW) % 32)
	mI = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(cU+cX+a7&65528)+8)) = mI
	*(*uint8)(unsafe.Add(a, uint32(cU+cV+cX&524224))) = uint8(eJ)
	if uint32(base.I32_wrap_i64(eJ)) < uint32(cW) {
		goto J
	}
	Fn3725(m, x)
	a = m.M
J:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if gC == 0 {
		goto bA
	}
	cY = 0
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if j1 == 7 {
		goto bB
	}
	y = cY
bC:
	if y == 0 {
		am = cY
		goto bD
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	am = gD
bD:
	if am == 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+am<<2&28)+uint32(_consts[26])))
	if int32(uint32(a8)>>16) != am {
		goto K
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	gE = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	cZ = c + gE
	c0 = a8 & 65535
	c1 = 3
	c2 = c0 << (uint(c1) % 32)
	mK = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(cZ+c2+a8&65528)+8)) = mK
	*(*uint8)(unsafe.Add(a, uint32(cZ+c0+c2&524224))) = uint8(eK)
	if uint32(base.I32_wrap_i64(eK)) < uint32(c1) {
		goto L
	}
	Fn3725(m, y)
	a = m.M
L:
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eL
	eM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eM
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eM
	Fn1058(m, b+1840, b+864)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if gH == 0 {
		goto bE
	}
	c3 = 0
	mL = *(*float64)(unsafe.Add(a, uint32(l3)))
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j8 == 7 {
		goto bF
	}
	z = c3
bG:
	if z == 0 {
		an = c3
		goto bH
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	an = gI
bH:
	if an == 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[27])))
	if int32(uint32(a9)>>16) != an {
		goto M
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	gJ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	c4 = c + gJ
	c5 = a9 & 65535
	c6 = 3
	c7 = c5 << (uint(c6) % 32)
	mM = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(c4+c7+a9&65528)+8)) = mM
	*(*uint8)(unsafe.Add(a, uint32(c4+c5+c7&524224))) = uint8(eN)
	if uint32(base.I32_wrap_i64(eN)) < uint32(c6) {
		goto N
	}
	Fn3725(m, z)
	a = m.M
N:
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eO
	eP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eP
	kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eP
	Fn1058(m, b+1840, b+816)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if gM == 0 {
		goto bI
	}
	c8 = 0
	mN = *(*float64)(unsafe.Add(a, uint32(l3)))
	kf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kf == 7 {
		goto bJ
	}
	A = c8
bK:
	if A == 0 {
		ao = c8
		goto bL
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	ao = gN
bL:
	if ao == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+ao<<2&28)+uint32(_consts[28])))
	if int32(uint32(ba)>>16) != ao {
		goto O
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	gO = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	c9 = c + gO
	da = ba & 65535
	db = 3
	dc = da << (uint(db) % 32)
	mO = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(c9+dc+ba&65528)+8)) = mO
	*(*uint8)(unsafe.Add(a, uint32(c9+da+dc&524224))) = uint8(eQ)
	if uint32(base.I32_wrap_i64(eQ)) < uint32(db) {
		goto P
	}
	Fn3725(m, A)
	a = m.M
P:
	dd = 0
	mP = *(*float64)(unsafe.Add(a, uint32(l3)))
	kk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kk == 7 {
		goto bM
	}
	B = dd
bN:
	if B == 0 {
		ap = dd
		goto bO
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	ap = gQ
bO:
	if ap == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[29])))
	if int32(uint32(bb)>>16) != ap {
		goto Q
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	de = c + gR
	df = bb & 65535
	dg = 3
	dh = df << (uint(dg) % 32)
	mQ = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(de+dh+bb&65528)+8)) = mQ
	*(*uint8)(unsafe.Add(a, uint32(de+df+dh&524224))) = uint8(eR)
	if uint32(base.I32_wrap_i64(eR)) < uint32(dg) {
		goto R
	}
	Fn3725(m, B)
	a = m.M
R:
	di = 0
	mR = *(*float64)(unsafe.Add(a, uint32(l3)))
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kp == 7 {
		goto bP
	}
	C = di
bQ:
	if C == 0 {
		aq = di
		goto bR
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	aq = gT
bR:
	if aq == 0 {
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+aq<<2&28)+uint32(_consts[30])))
	if int32(uint32(bc)>>16) != aq {
		goto S
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	dj = c + gU
	dk = bc & 65535
	dl = 3
	dm = dk << (uint(dl) % 32)
	mS = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(dj+dm+bc&65528)+8)) = mS
	*(*uint8)(unsafe.Add(a, uint32(dj+dk+dm&524224))) = uint8(eS)
	if uint32(base.I32_wrap_i64(eS)) < uint32(dl) {
		goto T
	}
	Fn3725(m, C)
	a = m.M
T:
	ku = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kv
	dn = 0
	mT = *(*float64)(unsafe.Add(a, uint32(l3)))
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kw == 7 {
		goto bS
	}
	D = dn
bT:
	if D == 0 {
		ar = dn
		goto bU
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	ar = gW
bU:
	if ar == 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+ar<<2&28)+uint32(_consts[31])))
	if int32(uint32(bd)>>16) != ar {
		goto U
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	do = c + gX
	dp = bd & 65535
	dq = 3
	dr = dp << (uint(dq) % 32)
	mU = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(do+dr+bd&65528)+8)) = mU
	*(*uint8)(unsafe.Add(a, uint32(do+dp+dr&524224))) = uint8(eT)
	if uint32(base.I32_wrap_i64(eT)) < uint32(dq) {
		goto V
	}
	Fn3725(m, D)
	a = m.M
V:
	ds = 0
	mV = *(*float64)(unsafe.Add(a, uint32(l3)))
	kB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kB == 7 {
		goto bV
	}
	E = ds
bW:
	if E == 0 {
		as = ds
		goto bX
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	as = gZ
bX:
	if as == 0 {
		goto W
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+as<<2&28)+uint32(_consts[32])))
	if int32(uint32(be)>>16) != as {
		goto W
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	dt = c + g0
	du = be & 65535
	dv = 3
	dw = du << (uint(dv) % 32)
	mW = *(*float64)(unsafe.Add(a, uint32(l10)))
	*(*float64)(unsafe.Add(a, uint32(dt+dw+be&65528)+8)) = mW
	*(*uint8)(unsafe.Add(a, uint32(dt+du+dw&524224))) = uint8(eU)
	if uint32(base.I32_wrap_i64(eU)) < uint32(dv) {
		goto X
	}
	Fn3725(m, E)
	a = m.M
X:
	kG = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	eV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eV
	dx = 0
	mX = *(*float64)(unsafe.Add(a, uint32(l3)))
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kI == eV {
		goto bY
	}
	F = dx
bZ:
	if F == 0 {
		at = dx
		goto b0
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	at = g2
b0:
	if at == 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+at<<2&28)+uint32(_consts[33])))
	if int32(uint32(bf)>>16) != at {
		goto Y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	dy = c + g3
	dz = bf & 65535
	dA = dz << 3
	*(*int64)(unsafe.Add(a, uint32(dy+dA+bf&65528)+8)) = 0
	g4 = 7
	*(*uint8)(unsafe.Add(a, uint32(dy+dz+dA&524224))) = uint8(g4)
	Fn3725(m, F)
	a = m.M
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	dB = 0
	mY = *(*float64)(unsafe.Add(a, uint32(l3)))
	kN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kN == 7 {
		goto b2
	}
	au = dB
b3:
	if au == 0 {
		av = dB
		goto b4
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+au)+6)))
	av = g6
b4:
	if av == 0 {
		goto Z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+av<<2&28)+uint32(_consts[34])))
	if int32(uint32(bg)>>16) != av {
		goto Z
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c+au)+12))
	dC = c + g7
	dD = bg & 65535
	dE = dD << 3
	*(*int64)(unsafe.Add(a, uint32(dC+dE+bg&65528)+8)) = 0
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(dC+dD+dE&524224))) = uint8(g8)
b5:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kT
	dF = 0
	mZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kU == 7 {
		goto b6
	}
	G = dF
b7:
	if G == 0 {
		aw = dF
		goto b8
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	aw = ha
b8:
	if aw == 0 {
		goto aa
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+aw<<2&28)+uint32(_consts[35])))
	if int32(uint32(bh)>>16) != aw {
		goto aa
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	dG = c + hb
	dH = bh & 65535
	dI = 3
	dJ = dH << (uint(dI) % 32)
	m0 = *(*float64)(unsafe.Add(a, uint32(l12)))
	*(*float64)(unsafe.Add(a, uint32(dG+dJ+bh&65528)+8)) = m0
	*(*uint8)(unsafe.Add(a, uint32(dG+dH+dJ&524224))) = uint8(eW)
	if uint32(base.I32_wrap_i64(eW)) < uint32(dI) {
		goto ab
	}
	Fn3725(m, G)
	a = m.M
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 0
	eX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eX
	dK = 0
	m1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kZ == eX {
		goto b9
	}
	H = dK
ca:
	if H == 0 {
		ax = dK
		goto cb
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	ax = hd
cb:
	if ax == 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+ax<<2&28)+uint32(_consts[36])))
	if int32(uint32(bi)>>16) != ax {
		goto ac
	}
	he = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	dL = c + he
	dM = bi & 65535
	dN = dM << 3
	*(*int64)(unsafe.Add(a, uint32(dL+dN+bi&65528)+8)) = 0
	hf = 7
	*(*uint8)(unsafe.Add(a, uint32(dL+dM+dN&524224))) = uint8(hf)
	Fn3725(m, H)
	a = m.M
cc:
	eY = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eY
	eZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eZ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = h
	e0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	Fn1513(m, b+1840, b+512, b+496, b+480)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if hi == 0 {
		goto cd
	}
	dO = 0
	m2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k6 == 7 {
		goto ce
	}
	I = dO
cf:
	if I == 0 {
		ay = dO
		goto cg
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	ay = hj
cg:
	if ay == 0 {
		goto ad
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+ay<<2&28)+uint32(_consts[37])))
	if int32(uint32(bj)>>16) != ay {
		goto ad
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	hk = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	dP = c + hk
	dQ = bj & 65535
	dR = 3
	dS = dQ << (uint(dR) % 32)
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(dP+dS+bj&65528)+8)) = m3
	*(*uint8)(unsafe.Add(a, uint32(dP+dQ+dS&524224))) = uint8(e1)
	if uint32(base.I32_wrap_i64(e1)) < uint32(dR) {
		goto ae
	}
	Fn3725(m, I)
	a = m.M
ae:
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = br
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = br
	if base.I32_wrap_i64(br) == 0 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = int64(-9223372036854775807 - 1)
	dT = 0
	m4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lb == 7 {
		goto ci
	}
	az = dT
cj:
	if az == 0 {
		aA = dT
		goto ck
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(c+az)+6)))
	aA = hm
ck:
	if aA == 0 {
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+aA<<2&28)+uint32(_consts[38])))
	if int32(uint32(bk)>>16) != aA {
		goto af
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c+az)+12))
	dU = c + hn
	dV = bk & 65535
	dW = dV << 3
	*(*int64)(unsafe.Add(a, uint32(dU+dW+bk&65528)+8)) = int64(-9223372036854775807 - 1)
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(dU+dV+dW&524224))) = uint8(ho)
cl:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if hq == 0 {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = int64(-9223372036854775807 - 1)
	dX = 0
	m5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lg == 7 {
		goto cn
	}
	aB = dX
co:
	if aB == 0 {
		aC = dX
		goto cp
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB)+6)))
	aC = hr
cp:
	if aC == 0 {
		goto ag
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+aC<<2&28)+uint32(_consts[39])))
	if int32(uint32(bl)>>16) != aC {
		goto ag
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c+aB)+12))
	dY = c + hs
	dZ = bl & 65535
	d0 = dZ << 3
	*(*int64)(unsafe.Add(a, uint32(dY+d0+bl&65528)+8)) = int64(-9223372036854775807 - 1)
	ht = 1
	*(*uint8)(unsafe.Add(a, uint32(dY+dZ+d0&524224))) = uint8(ht)
cq:
	ll = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lm
	e3 = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e3
	e4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e4
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i
	e5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	Fn2096(m, b+3952, b+368, b+352, b+336)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lo
	hw = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if hw == 0 {
		goto cr
	}
	d1 = 0
	m6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lp == 7 {
		goto cs
	}
	J = d1
ct:
	if J == 0 {
		aD = d1
		goto cu
	}
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	aD = hx
cu:
	if aD == 0 {
		goto ah
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+aD<<2&28)+uint32(_consts[40])))
	if int32(uint32(bm)>>16) != aD {
		goto ah
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	hy = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	d2 = c + hy
	d3 = bm & 65535
	d4 = 3
	d5 = d3 << (uint(d4) % 32)
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(d2+d5+bm&65528)+8)) = m7
	*(*uint8)(unsafe.Add(a, uint32(d2+d3+d5&524224))) = uint8(e6)
	if uint32(base.I32_wrap_i64(e6)) < uint32(d4) {
		goto ai
	}
	Fn3725(m, J)
	a = m.M
ai:
	lu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lv
	d6 = 0
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(d7<<1)+uint32(_consts[42]))))
	bn = d7 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[43])))
	hA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[44])))
	if uint32(hA) <= uint32(aE) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[43]))) = aE + d8
	hB = *(*int32)(unsafe.Add(a, _consts[45]))
	hC = 72
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(aE)>>4)))) = uint8(hC)
	K = aE
cw:
	hE = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = d9 + K
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = hE
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 4
	ea = K + 16
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(aF))) = d6
	base.MemoryFill(m, d9+ea, int32(0), int32(32))
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(c+K))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(K)
	hF = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if hF == eb {
		goto cx
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lw == 7 {
		goto cy
	}
	L = 0
cz:
	if L == 0 {
		aG = d6
		goto cA
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	aG = hG
cA:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if aG == 0 {
		goto aj
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+aG<<2&28)+uint32(_consts[46])))
	if int32(uint32(bo)>>16) != aG {
		goto aj
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	ec = c + hH
	ed = bo & 65535
	ee = 3
	ef = ed << (uint(ee) % 32)
	*(*float64)(unsafe.Add(a, uint32(ec+ef+bo&65528)+8)) = fg
	*(*uint8)(unsafe.Add(a, uint32(ec+ed+ef&524224))) = uint8(bs)
	if uint32(base.I32_wrap_i64(bs)) < uint32(ee) {
		goto ak
	}
	Fn3725(m, L)
	a = m.M
ak:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bs
	*(*float64)(unsafe.Add(a, uint32(l4))) = fg
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
cB:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aM
	lB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lB
	if aM == 0 {
		goto al
	}
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	eh = base.I32_trunc_sat_f64_u(m9)
	if aM != 7 {
		goto cC
	}
	if eh == 0 {
		goto al
	}
cC:
	e7 = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e7
	e8 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = j
	e9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	Fn2096(m, b+3952, b+256, b+240, b+224)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lD
	if base.I32_wrap_i64(aM) != 72 {
		goto cD
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c+eh)+12))
	if hK == 0 {
		goto cE
	}
	lE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lF
	Fn3808(m, b+3952, b+144, 84400, 1460024)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	na = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = na
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fa
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lI = *(*int64)(unsafe.Add(a, uint32(l4)))
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lH
	Fn2465(m, b+3952, b+128, b+112, b+96)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
am:
	lY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	lZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lZ
	nb = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	fh = base.F64_add(nb, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l5))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lY
	if base.F64_lt(fh, float64(31)) != 0 {
		goto cB
	}
	ma = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mb
	fc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(fc+-1) {
		goto cF
	}
	fi = *(*float64)(unsafe.Add(a, uint32(l6)))
	fj = float64(0)
	if base.F64_gt(fi, fj)|base.F64_lt(fi, fj) != 1 {
		goto b
	}
	bu = float64(203408)
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bu
	hU = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if hU == 0 {
		goto cG
	}
	el = 0
	nc = *(*float64)(unsafe.Add(a, uint32(l3)))
	me = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if me == 7 {
		goto cH
	}
	O = el
cI:
	if O == 0 {
		aJ = el
		goto cJ
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	aJ = hV
cJ:
	if aJ == 0 {
		goto ao
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+aJ<<2&28)+uint32(_consts[48])))
	if int32(uint32(bq)>>16) != aJ {
		goto ao
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	hW = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	em = c + hW
	en = bq & 65535
	eo = 3
	ep = en << (uint(eo) % 32)
	nd = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(em+ep+bq&65528)+8)) = nd
	*(*uint8)(unsafe.Add(a, uint32(em+en+ep&524224))) = uint8(fd)
	if uint32(base.I32_wrap_i64(fd)) < uint32(eo) {
		goto ap
	}
	Fn3725(m, O)
	a = m.M
ap:
	hY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hY == 0 {
		goto cK
	}
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mk
cL:
	m.G0 = b + 3968
	return
a:
	return
cG:
	Fn3696(m, 42, 84208)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3696(m, 42, 88960)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn3696(m, 42, 84208)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn3696(m, 42, 84208)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn3696(m, 42, 84208)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	Fn3696(m, 42, 84208)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn3696(m, 42, 84208)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn3696(m, 42, 84208)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn3696(m, 42, 84208)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn3696(m, 42, 84208)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn3696(m, 42, 84208)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn3696(m, 42, 84208)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn3696(m, 42, 84208)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn3696(m, 42, 84208)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn3696(m, 42, 84208)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn3696(m, 42, 84208)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn3696(m, 42, 84208)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn3696(m, 42, 84208)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn3696(m, 42, 84208)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	P = base.I32_trunc_sat_f64_u(ml)
	goto as
d:
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = in
	Fn1560(m, b+3952, b+1552, 87488, b+1536, 1457360, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto au
av:
	l = base.I32_trunc_sat_f64_u(mm)
	goto aw
e:
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = is
	Fn1560(m, b+3952, b+1520, 95968, b+1504, 1457432, 1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto f
ay:
	n = base.I32_trunc_sat_f64_u(mo)
	goto az
g:
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ix
	Fn1560(m, b+3952, b+1488, 182560, b+1472, 1457504, 1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto aB
aD:
	o = base.I32_trunc_sat_f64_u(mp)
	goto aE
h:
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iC
	Fn1560(m, b+3952, b+1456, 92576, b+1440, 1457576, 1)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto aG
aI:
	p = base.I32_trunc_sat_f64_u(mq)
	goto aJ
i:
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iH
	Fn1560(m, b+3952, b+1424, 203336, b+1408, 1457648, 1)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto aL
aM:
	q = base.I32_trunc_sat_f64_u(mr)
	goto aN
j:
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iO
	Fn1560(m, b+3952, b+1392, 147480, b+1376, 1457720, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto k
aP:
	r = bX
	goto aQ
l:
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iT
	Fn1560(m, b+3952, b+1360, 147456, b+1344, 1457792, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto aS
aT:
	d = bX
	goto aU
m:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iY
	Fn1560(m, b+3952, b+1328, 86248, b+1312, 1457864, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto n
aW:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	Y = fS
	goto aX
o:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i2
	Fn1560(m, b+3952, b+1296, 199328, b+1280, 1457936, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto p
aZ:
	s = base.I32_trunc_sat_f64_u(ms)
	goto a0
q:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i9
	Fn1560(m, b+3952, b+1264, 5336, b+1248, 1458008, 1)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto r
a3:
	t = base.I32_trunc_sat_f64_u(mu)
	goto a4
s:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jg
	Fn1560(m, b+3952, b+1232, 147504, b+1216, 1458080, 1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto t
a6:
	ab = base.I32_trunc_sat_f64_u(mw)
	goto a7
u:
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jl
	Fn1560(m, b+3952, b+1200, 147520, b+1184, 1458152, 1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto a9
bb:
	u = base.I32_trunc_sat_f64_u(mx)
	goto bc
v:
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = js
	Fn1560(m, b+3952, b+1152, 147352, b+1136, 1458296, 1)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto w
be:
	ae = base.I32_trunc_sat_f64_u(mz)
	goto bf
x:
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jx
	Fn1560(m, b+3952, b+1120, 140600, b+1104, 1458368, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto bh
bj:
	v = base.I32_trunc_sat_f64_u(mA)
	goto bk
y:
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jE
	Fn1560(m, b+3952, b+1088, 147280, b+1072, 1458440, 1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto z
bm:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ah = gk
	goto bn
A:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jI
	Fn1560(m, b+3952, b+1056, 147304, b+1040, 1458512, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto B
bp:
	w = base.I32_trunc_sat_f64_u(mD)
	goto bq
C:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jN
	Fn1560(m, b+3952, b+1024, 147320, b+1008, 1458584, 1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto D
bs:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	aj = gs
	goto bt
E:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jR
	Fn1560(m, b+3952, b+992, 147440, b+976, 1458656, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto F
bu:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ak = gv
	goto bv
G:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jV
	Fn1560(m, b+3952, b+960, 154672, b+944, 1458728, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto H
bx:
	x = base.I32_trunc_sat_f64_u(mH)
	goto by
I:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j0
	Fn1560(m, b+3952, b+928, 183432, b+912, 1458800, 1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto J
bB:
	y = base.I32_trunc_sat_f64_u(mJ)
	goto bC
K:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j5
	Fn1560(m, b+3952, b+896, 158808, b+880, 1458872, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto L
bF:
	z = base.I32_trunc_sat_f64_u(mL)
	goto bG
M:
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kc
	Fn1560(m, b+3952, b+848, 158832, b+832, 1458944, 1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto N
bJ:
	A = base.I32_trunc_sat_f64_u(mN)
	goto bK
O:
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kj
	Fn1560(m, b+3952, b+800, 147256, b+784, 1459016, 1)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto P
bM:
	B = base.I32_trunc_sat_f64_u(mP)
	goto bN
Q:
	kl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ko
	Fn1560(m, b+3952, b+768, 173472, b+752, 1459088, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto R
bP:
	C = base.I32_trunc_sat_f64_u(mR)
	goto bQ
S:
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kt
	Fn1560(m, b+3952, b+736, 146128, b+720, 1459160, 1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto T
bS:
	D = base.I32_trunc_sat_f64_u(mT)
	goto bT
U:
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kA
	Fn1560(m, b+3952, b+704, 176832, b+688, 1459232, 1)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto V
bV:
	E = base.I32_trunc_sat_f64_u(mV)
	goto bW
W:
	kC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kF
	Fn1560(m, b+3952, b+672, 175872, b+656, 1459304, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto X
bY:
	F = base.I32_trunc_sat_f64_u(mX)
	goto bZ
Y:
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kM
	Fn1560(m, b+3952, b+640, 175192, b+624, 1459376, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b1
b2:
	au = base.I32_trunc_sat_f64_u(mY)
	goto b3
Z:
	kO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kR
	Fn1560(m, b+3952, b+608, 175168, b+592, 1459448, 1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto b5
b6:
	G = base.I32_trunc_sat_f64_u(mZ)
	goto b7
aa:
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kY
	Fn1560(m, b+3952, b+576, 188312, b+560, 1459520, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto ab
b9:
	H = base.I32_trunc_sat_f64_u(m1)
	goto ca
ac:
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k3
	Fn1560(m, b+3952, b+544, 140616, b+528, 1459592, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto cc
ce:
	I = base.I32_trunc_sat_f64_u(m2)
	goto cf
ad:
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = la
	Fn1560(m, b+3952, b+464, 203352, b+448, 1459664, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto ae
ci:
	az = base.I32_trunc_sat_f64_u(m4)
	goto cj
af:
	lc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lf
	Fn1560(m, b+3952, b+432, 171256, b+416, 1459736, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto cl
cn:
	aB = base.I32_trunc_sat_f64_u(m5)
	goto co
ag:
	lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lk
	Fn1560(m, b+3952, b+400, 176288, b+384, 1459808, 1)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto cq
cs:
	J = base.I32_trunc_sat_f64_u(m6)
	goto ct
ah:
	lq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lt
	Fn1560(m, b+3952, b+320, 171368, b+304, 1459880, 1)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto ai
cv:
	hD = Fn3698(m, d8, 72)
	a = m.M
	K = hD
	goto cw
cy:
	L = base.I32_trunc_sat_f64_u(m8)
	goto cz
aj:
	lx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lA
	Fn1560(m, b+3952, b+288, 159216, b+272, 1459952, 1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto ak
cD:
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lR
	Fn3808(m, b+1776, b+208, 84400, 1692944)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lV = *(*int64)(unsafe.Add(a, uint32(l4)))
	lW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lU
	Fn2465(m, b+3952, b+192, b+176, b+160)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto am
cE:
	ei = 72
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[42]))))
	bp = eg * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[43])))
	hN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[44])))
	if uint32(hN) <= uint32(aH) {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[43]))) = aH + ej
	hO = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(aH)>>4)))) = uint8(ei)
	N = aH
cN:
	aI = c + N
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = N + 16
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lM
	Fn3770(m, N, ek, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	fb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fb
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(N)
	lN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lO = *(*int64)(unsafe.Add(a, uint32(l4)))
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lN
	Fn1775(m, b+3952, b+64, b+48)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto am
cM:
	hP = Fn3698(m, ej, ei)
	a = m.M
	N = hP
	goto cN
b:
	bu = float64(203432)
	goto an
cF:
	if fc == 0 {
		goto b
	}
	mc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = md
	hT = Fn3682(m, b+32)
	a = m.M
	if hT == 0 {
		goto b
	}
	bu = float64(203408)
	goto an
cH:
	O = base.I32_trunc_sat_f64_u(nc)
	goto cI
ao:
	mf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mi
	Fn1560(m, b+3952, b+16, 203384, b, 1460096, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto ap
cK:
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(l0))) = fe
	goto cL
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, cs, b, aL, O, P, Q, R, S, K, T, am, ct, aM, cu, cv int32
	var cw, cx, v, aN, D, aO, A, x, y, B, cy, H, cz, cA, cB, cC int32
	var cD, cE, cF, aP, aQ, cG, cH, aR, an, ao, L, aS, cI, cJ, aT, cK int32
	var aU, cL, aV, aW, U, V, W, X, Y, Z, ap, cM, aq, ar, cN, aX int32
	var cO, cP, cQ, aY, as, at, N, aZ, cR, cS, a0, cT, a1, cU, a2, a3 int32
	var p, q, r, c, o, aa, ab, a4, a5, t, u, cV, cW, a6, cX, ac int32
	var cY, cZ, c0, a7, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, a8, dh, di, dj, dk, a9, dl, k, f, g, l, d int32
	var ba, E, h, bb, dm, dn, do, dp, C, dq, dr, ds, dt, du, dv, bc int32
	var bd, dw, dx, dy, dz, be, dA, dB, dC, dD, dE, z, dF, bf, dG, dH int32
	var bg, bh, dI, ad, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, bi, au int32
	var dT, dU, dV, bj, bk, av, bl, bm, dW, aw, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5 int32
	var bn, I, ae, w, d6, F, d7, af, ag, s, n, d8, bo, bp, bq, d9 float64
	var ea, br, bs, bt, bu, bv, bw, eb, ec, bx, by, ed, ee, ef, eg, eh float64
	var e, i, bz, bA, bB, ei, bC, bD, bE, ej, bF, bG, ek, bH, bI, bJ float64
	var bK, bL, el, em, en float64
	var j, bM, eo, ep, eq, er, es, bN, bO, et, eu, bP, bQ, ev, ew, ex int64
	var ey, bR, bS, bT, J, ez, eA, eB, eC, bU, eD, eE, eF, eG, eH, eI int64
	var ah, eJ, eK, eL, eM, eN, ax, eO, ai, eP, eQ, eR, eS, eT, eU, bV int64
	var eV, eW, eX, eY, bW, eZ, e0, ay, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, bX, fa, az, fb, fc, fd, bY, fe, ff, fg, fh, fi, fj, bZ, fk int64
	var fl, fm, fn, aj, fo, fp, fq, fr, b0, b1, b2, b3, ak, fs, ft, fu int64
	var fv, fw, fx, b4, b5, b6, fy, fz, fA, fB, b7, b8, aA, aB, b9, ca int64
	var fC, fD, fE, fF, fG, fH, fI, al, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, aC, fT, fU, fV, fW, fX, cb, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, cc, gh, gi, gj int64
	var gk, gl, gm, gn, aD, aE, aF, aG, cd, ce, gp, gq, gr, gs, gt, gu int64
	var gv, gw, aH, gx, gy, gz, gA, gB, cf, gC, gD, gE, cg, ch, gF, gG int64
	var ci, cj, gH, gI, gJ, gK, aI, gL, gM, gN, gO, gP, aJ, aK, ck, cl int64
	var cm, cn, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var co, cp, cq, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, cr int64
	_, _, _, _, _, _, _, _ = cF, cH, cI, cN, cQ, cR, df, dl
	G = 0
	bn = float64(0)
	cs = m.G0
	b = cs - 4368
	m.G0 = b
	aL = -1
	I = bn
	O = G
	P = G
	Q = G
	R = G
	S = G
	ae = bn
	K = G
	T = G
	am = G
y:
	switch aL + -1 {
	case 0:
		af = I
		U = O
		V = P
		W = Q
		X = R
		Y = S
		ag = ae
		Z = K
		ap = am
		goto i
	case 1:
		s = I
		p = O
		q = P
		r = Q
		c = R
		o = S
		n = ae
		aa = K
		ab = T
		a4 = am
		goto j
	default:
	}
	if 33030144 <= uint32(b+2256) {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ct-(b+2256)) < 131073 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ae
	aM = 1
	cu = K & aM
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(cu)
	cv = T & aM
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(cv)
	Fn1428(m, b+2256)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = j
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	v = cx + l1
	d6 = *(*float64)(unsafe.Add(a, uint32(v)+328))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(v)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = d6
	aN = 1
	D = T & aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	aO = K & aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = I
	A = b + 2216
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	x = v + 336
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	y = v + 328
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	B = b + 2232
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bM
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eo
	Fn3808(m, b+2192, b+1304, 86912, 1107656)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(aO)
	Fn1512(m, b+2224, 2)
	a = m.M
	er = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = es
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2248)))
	bO = 7
	H = base.B2i32(bN == bO)
	F = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if bN != bO {
		goto z
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto A
	}
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	et = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eu
	Fn3808(m, b+1936, b+1288, 90984, 1107728)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bP
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ey
	Fn1560(m, b+1920, b+1272, 90984, b+1256, 1054808, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bR
	bS = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bS
	bT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bT
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = J
	Fn2096(m, b+2208, b+1240, b+1224, b+1208)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eC
	Fn1560(m, b+1856, b+1192, 91136, b+1176, 1054880, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = w
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bU
	d7 = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = d7
	if bU != 0 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	Fn3696(m, 42, 84208)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 0 {
		goto E
	}
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = he
F:
	m.G0 = b + 4368
	return
a:
	dV = int32(m.ExcTag)
	hc = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dV == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
l:
	h = ba & 1
	if h != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 0
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aC
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fT
	if 1 < uint64(aC+-1) {
		goto J
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto n
	}
d:
	if h != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4607182418800017408
L:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	dA = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(dA)
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gw
	Fn3808(m, b+1472, b+296, 90984, 1055168)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	dC = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(base.B2i32(dC != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ej) != 0))
M:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aH
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gx
	if 1 < uint64(aH+-1) {
		goto N
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto o
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = i
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cq
	el = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = el
	if cq != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	dR = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(dR)
	Fn3696(m, 42, 84208)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto b
P:
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = aq + -1
	fN = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fN
	fO = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fO
	e = af
	k = U
	f = V
	g = W
	l = X
	d = Y
	i = ag
	ba = Z
	E = ar
	goto l
j:
	if a4 != 0 {
		goto Q
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	a5 = 1
	t = ab & a5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	u = aa & a5
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ah
	Fn2476(m, b+2144, b+1080, b+1064)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = n
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(p))) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	d8 = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = d8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eN
	Fn3808(m, b+1808, b+1048, 86920, 1107872)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ax
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eO
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if base.I32_wrap_i64(ax) == 7 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4607182418800017408
S:
	*(*int64)(unsafe.Add(a, uint32(p))) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = bo
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ai
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eU
	Fn2470(m, b+1776, b+1032, b+1016, b+1000, b+984)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
T:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	ac = base.I32_wrap_i64(bV)
	if ac != 33 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eW
	Fn1897(m, b+1760, b+968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eY
	cY = Fn3788(m, b+952, 26712, 6)
	a = m.M
	bq = base.F64_convert_i32_s(cY)
V:
	bW = bV & 4294967295
	*(*int64)(unsafe.Add(a, uint32(o))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bq
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e0
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_eq(d9, float64(0)) != 0 {
		goto W
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(p))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(base.B2i32(bW != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ea) != 0))
W:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ay
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e1
	if 1 < uint64(ay+-1) {
		goto X
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto p
	}
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = az
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fb
	if 1 < uint64(az+-1) {
		goto Y
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto q
	}
c:
	de = *(*int32)(unsafe.Add(a, _consts[58]))
	a9 = de + -1
Z:
	*(*int32)(unsafe.Add(a, _consts[58])) = a9 + -1
	e = s
	k = p
	f = q
	g = r
	l = c
	d = o
	i = n
	ba = aa
	E = ab
	goto l
i:
	cM = 0
	aq = *(*int32)(unsafe.Add(a, _consts[58]))
	ar = base.B2i32(ap == cM)
	if ap != 0 {
		goto P
	}
	cN = 0
	aX = aq + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = aX
	cO = *(*int32)(unsafe.Add(a, _consts[61]))
	if aq < cO {
		a1 = aX
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ag
	cP = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(cP)
	cQ = 0
	aY = *(*int32)(unsafe.Add(a, _consts[58]))
	as = *(*int32)(unsafe.Add(a, _consts[61]))
	if aY <= as {
		aZ = as
		goto aa
	}
	at = as
ab:
	if at != 0 {
		goto ac
	}
	N = 8
ad:
	if N < aY {
		at = N
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = N
	aZ = N
aa:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[62]))
	a0 = Fn1424(m, cS, aZ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = a0
	if a0 != 0 {
		goto ae
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 0
	goto B
C:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eG
	Fn1560(m, b+1840, b+1160, 86912, b+1144, 1107800, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = 0
	aP = *(*int32)(unsafe.Add(a, _consts[58]))
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = aQ
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eI
	cG = *(*int32)(unsafe.Add(a, _consts[61]))
	if aP < cG {
		aU = aQ
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(D)
	cH = 0
	aR = *(*int32)(unsafe.Add(a, _consts[58]))
	an = *(*int32)(unsafe.Add(a, _consts[61]))
	if aR <= an {
		aS = an
		goto af
	}
	ao = an
ag:
	if ao != 0 {
		goto ah
	}
	L = 8
ai:
	if L < aR {
		ao = L
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = L
	aS = L
af:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[62]))
	aT = Fn1424(m, cJ, aS*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = aT
	if aT != 0 {
		goto aj
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cL = *(*int32)(unsafe.Add(a, _consts[62]))
	aV = cL + aU*164 + -164
	aW = b + 1324
	if aW == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	af = F
	U = A
	V = x
	W = y
	X = v
	Y = B
	ag = w
	Z = H
	ap = 0
	goto i
aj:
	cK = *(*int32)(unsafe.Add(a, _consts[58]))
	aU = cK
	goto s
ah:
	L = ao << 1
	goto ai
ak:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cU = *(*int32)(unsafe.Add(a, _consts[62]))
	a2 = cU + a1*164 + -164
	a3 = b + 1324
	if a3 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	s = af
	p = U
	q = V
	r = W
	c = X
	o = Y
	n = ag
	aa = Z
	ab = ar
	a4 = 0
	goto j
ae:
	cT = *(*int32)(unsafe.Add(a, _consts[58]))
	a1 = cT
	goto r
ac:
	N = at << 1
	goto ad
al:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(o))) = 37
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fI
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = dg + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = n
	eh = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = eh
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	a8 = 1
	dh = ab & a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(dh)
	di = aa & a8
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(di)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = al
	fL = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fL
	fM = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fM
	Fn2465(m, b+1648, b+1128, b+1112, b+1096)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, _consts[58]))
	a9 = dk
	goto Z
R:
	*(*int64)(unsafe.Add(a, uint32(o))) = 2
	a6 = base.I32_trunc_sat_f64_u(bo)
	if a6 != 0 {
		goto am
	}
	bp = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bp
	if a6 == 0 {
		goto T
	}
	goto S
am:
	bp = float64(1)
	goto an
U:
	bq = base.F64_convert_i32_u(base.B2i32(2 < uint32(ac&-5)) & base.B2i32(ac&-129 != 67))
	goto V
p:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e5
	Fn3808(m, b+2128, b+920, 47120, 1107944)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if a7 != 33 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e7
	Fn1897(m, b+1744, b+904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e9
	c1 = Fn3788(m, b+888, 26696, 8)
	a = m.M
	bu = base.F64_convert_i32_s(c1)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = bu
	bX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bX
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fa
	goto f
X:
	if ay == 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e3
	cZ = Fn3682(m, b+936)
	a = m.M
	if cZ == 0 {
		goto f
	}
	goto p
ao:
	if a7 == 6 {
		goto aq
	}
	bt = float64(0)
ar:
	bu = bt
	goto ap
aq:
	bt = float64(1)
	goto ar
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = n
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bY
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	eb = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fe
	Fn3808(m, b+2080, b+856, 86944, 1108016)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if c4 != 1 {
		goto as
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fg
at:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_add(ec, float64(1))
	if base.I32_wrap_i64(bZ) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	Fn3696(m, 42, 84208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
Y:
	if az == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fd
	c2 = Fn3682(m, b+872)
	a = m.M
	if c2 == 0 {
		goto c
	}
	goto q
as:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fi
	Fn1515(m, b+1728, b+840)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto at
au:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fn
	Fn1560(m, b+2032, b+824, 86944, b+808, 1108088, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if ac != 32 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aj
	bx = *(*float64)(unsafe.Add(a, uint32(c)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bx
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aj
	Fn1900(m, b+2064, b+712, b+696, b+680)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
aw:
	if bW != 32 {
		goto ax
	}
	b4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b5
	ed = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = ed
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b6
	ee = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = ee
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b5
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	Fn1900(m, b+2048, b+584, b+568, b+552)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
av:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	Fn3808(m, b+2000, b+792, 47120, 1670768)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	by = *(*float64)(unsafe.Add(a, uint32(c)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b3
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	Fn2470(m, b+1712, b+776, b+760, b+744, b+728)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fx
	goto aw
ax:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b8
	Fn3808(m, b+1696, b+664, 47120, 1670840)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aA
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b9
	ef = *(*float64)(unsafe.Add(a, uint32(c)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ef
	eg = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = eg
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ca
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	Fn2470(m, b+1680, b+648, b+632, b+616, b+600)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fH
	goto c
I:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	bb = base.I32_trunc_sat_f64_u(e)
	if bb != 0 {
		goto ay
	}
	bz = float64(1)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bz
	if bb != 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	dm = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fQ
	Fn3808(m, b+1632, b+536, 91136, 1054952)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fS
	goto m
ay:
	bz = float64(0)
	goto az
n:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	C = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fX
	Fn3808(m, b+1616, b+504, 91136, 1055024)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cb
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fY
	switch base.I32_wrap_i64(cb) + -11 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f8
	Fn3808(m, b+1568, b+456, 91160, 1108304)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ga
t:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l4))) = gc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ge
	Fn3808(m, b+2112, b+440, 91136, 1055096)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gg
	Fn2489(m, b+1552, b+424)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 4621819117588971520
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = cc
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if gh != cc {
		goto aC
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	bc = base.F64_gt(ei, float64(10))
	if bc != 0 {
		goto aD
	}
	bC = float64(0)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = bC
	if bc != 0 {
		goto u
	}
v:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gu
	goto d
J:
	if aC == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	do = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(do)
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fV
	dp = Fn3682(m, b+520)
	a = m.M
	if dp == 0 {
		goto d
	}
	goto n
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	Fn2206(m, b+1584, b+488)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f6
	goto t
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f0
	Fn2130(m, b+1600, b+472)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f2
	goto t
u:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gm = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gm
	gn = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gn
	Fn3808(m, b+1536, b+376, 84800, 1108376)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	Fn3808(m, b+1520, b+360, 86744, 1108448)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aF
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cd
	ce = 4681001430465642496
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	Fn2465(m, b+1504, b+344, b+328, b+312)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gs
	goto v
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(C)
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gl
	bd = Fn3802(m, b+408, b+392)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	if bd == -1 {
		goto aF
	}
	bD = float64(0)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = bD
	if bd != -1 {
		goto v
	}
	goto u
aD:
	bC = float64(1)
	goto aE
aF:
	bD = float64(1)
	goto aG
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	be = base.I32_trunc_sat_f64_u(e)
	if be != 0 {
		goto aH
	}
	bE = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = bE
	if be == 0 {
		goto M
	}
	goto L
aH:
	bE = float64(1)
	goto aI
o:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	z = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gB
	Fn3808(m, b+1456, b+264, 90984, 1108520)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cf
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gC
	if base.I32_wrap_i64(cf) == 7 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4607182418800017408
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gE
	Fn3808(m, b+1440, b+248, 90984, 1108592)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gG
	Fn3808(m, b+1424, b+232, 90984, 1055240)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if cj != 1 {
		goto aL
	}
	ad = base.B2i32(ci != 1) | base.F64_ne(bI, bJ)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(ad)
aM:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aI
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gL
	if 1 < uint64(aI+-1) {
		goto aN
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto w
	}
h:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gX
	Fn3808(m, b+1360, b+88, 90984, 1055312)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gZ
	dO = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if dO != 0 {
		goto aO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	Fn3696(m, 42, 84208)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
N:
	if aH == 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	dD = E & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(dD)
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gz
	dE = Fn3682(m, b+280)
	a = m.M
	if dE == 0 {
		goto e
	}
	goto o
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	ek = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bf = base.I32_trunc_sat_f64_u(ek)
	if bf != 0 {
		goto aP
	}
	bH = float64(0)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = bH
	if bf == 0 {
		goto aM
	}
	goto aK
aP:
	bH = float64(1)
	goto aQ
aL:
	bg = base.I32_wrap_i64(ci)
	bh = base.I32_wrap_i64(cj)
	if bh&-129 != 67 {
		goto aR
	}
	if bg&-129 == 67 {
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
		gH = *(*int64)(unsafe.Add(a, uint32(b)+2072))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = gI
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = gJ
		gK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
		dI = Fn3789(m, b+216, b+200)
		a = m.M
		ad = base.B2i32(dI == 0)
		goto g
	}
aR:
	if bh != bg {
		ad = 1
		goto g
	}
	ad = base.B2i32(base.I32_trunc_sat_f64_u(bI) != base.I32_trunc_sat_f64_u(bJ))
	goto g
w:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	gO = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	gP = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gP
	Fn3808(m, b+1408, b+168, 84800, 1108664)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn3808(m, b+2016, b+152, 84816, 1108736)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cm
	cn = 4681015174360989696
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	Fn2465(m, b+1392, b+136, b+120, b+104)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gT
	goto h
aN:
	if aI == 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gN
	dJ = Fn3682(m, b+184)
	a = m.M
	if dJ == 0 {
		goto h
	}
	goto w
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g3
	Fn1560(m, b+1344, b+72, 90984, b+56, 1108808, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = co
	goto e
O:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	bi = 1
	au = E & bi
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g7
	Fn1560(m, b+1328, b+40, 86912, b+24, 1108880, bi)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = g9
	if au != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(au)
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hb
	Fn3694(m, b+8)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto b
G:
	bj = int32(hc)
	m.G0 = b
	bk = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = b + 1324
	bm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bm == 0 {
		goto x
	}
	if bl == 0 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if dW == bl {
		goto aS
	}
	aw = 0
aT:
	if aw != 0 {
		em = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		dX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		dY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
		d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
		en = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
		d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))))
		aL = aw
		I = en
		O = d1
		P = d0
		Q = dZ
		R = dY
		S = dX
		ae = em
		K = d2
		T = d3
		am = bk
		goto y
	}
	Fn21(m, av, bk)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aw = bm
	goto aT
E:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto F
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dH, b, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, aB, aC, aD, dY, aE, dZ, d0, d1, d2, d3, d4, R, d5, d6 int32
	var d7, o, d, d8, d9, aF, aG, aH, B, ea, aI, aJ, eb, ec, aK, aL int32
	var aM, aN, ed, aO, aP, aQ, aR, ee, ef, eg, eh, aS, ei, ej, ek, S int32
	var h, el, em, aT, en, eo, ep, eq, D, aU, er, E, es, aV, aW, et int32
	var eu, aX, aY, ev, F, aZ, ew, ex, ey, ez, eA, G, f, eB, a0, eC int32
	var eD, eE, eF, eG, T, eH, eI, a1, a2, a3, eJ, a4, a5, eK, eL, a6 int32
	var a7, eM, a8, a9, eN, eO, U, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, V, g, ba, e2, e3, e4, e5, e6, e7, e8, bb, bc int32
	var bd, be, bf, bg, e9, fa, bh, bi, bj, bk, fb, fc, fd, bl, bm, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, bn, bo, W, H, fC, fD, fE, fF, x int32
	var bp, fG, I, fH, fI, fJ int32
	var c, fK, fL, X, fM, j, bq, br, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, fW, bs, bt, fX, fY, Y, bu, bv, fZ, f0, bw, bx, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, Z, gh, by int64
	var gi, gj, gk, gl, gm, gn, aa, ab, bz, bA, bB, bC, gp, gq, gr, gs int64
	var bD, gt, gu, gv, gw, gx, gy, gz, bE, bF, gA, gB, gC, gD, gE, gF int64
	var bG, bH, bI, gG, gH, gI, gJ, gK, gL, ac, ad, ae, af, gM, gN, ag int64
	var bJ, gO, gP, bK, gQ, gR, gS, ah, gT, bL, gU, gV, gW, gX, bM, gY int64
	var gZ, bN, g0, g1, bO, g2, g3, g4, g5, g6, n, g7, g8, g9, ha, hb int64
	var hc, hd, he, hf, hg, hh, J, bP, hi, hj, hk, hl, hm, hn, ho, bQ int64
	var hp, bR, hq, hr, hs, ht, bS, hu, hv, hw, hx, hy, hz, bT, bU, bV int64
	var hA, hB, hC, hD, hE, hF, bW, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var bX, hP, ai, bY, hQ, hR, hS, hT, hU, bZ, b0, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, b1, b2, h4, h5, b3, h6, h7, h8, h9, ia, b4, ib int64
	var ic, id, b5, ie, ig, ih, ii, ij, ik, b6, b7, il, im, K, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, aj, ix, iy, iz, iA, iB, b8, b9 int64
	var iC, iD, L, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int64
	var iR, ca, cb, iS, iT, iU, iV, iW, iX, iY, iZ, cc, i0, i1, cd, i2 int64
	var i3, ce, i4, i5, i6, i7, i8, cf, cg, i9, ja, jb, jc, jd, je, jf int64
	var jg, ch, ci, jh, ji, cj, jj, jk, jl, ck, jm, jn, jo, jp, jq, cl int64
	var jr, js, jt, ju, cm, cn, co, cp, jv, jw, jx, jy, jz, jA, jB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, cq, cr, N, jK, jL, jM, jN, cs, jO int64
	var jP, ct, cu, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, j5, j6, j7, j8, j9, cv, ka, kb, kc, kd, ke, kf, kg, kh int64
	var cw, cx, cy, ki, kj, kk, kl, km, kn, cz, cA, ko, kp, cB, cC int64
	var kq, kr, ks, O, P, cD, cE, kt, k, i, y, cF, ak, cG, e, cH float64
	var cI, cJ, ku, p, cK, al, cL, cM, am, cN, cO, cP, kv, q, cQ, an float64
	var cR, cS, ao, cT, cU, cV, cW, C, kw, cX, kx, ky, kz, kA, kB, ap float64
	var cY, cZ, kC, r, c0, aq, c1, kD, s, c2, ar, c3, as, c4, c5, c6 float64
	var c7, kE, kF, kG, kH, kI, kJ, kK, kL, z, c8, at, c9, kM, t, da float64
	var au, db, dc, kN, u, dd, av, de, kO, v, df, aw, dg, dh, Q, kP float64
	var di, dj, dk, dl, kQ, kR, dm, dn, kS, kT, kU, kV, kW, A, do, ax float64
	var dp, dq, ay, dr, ds, kX, w, dt, az, du, dv, aA, dw, dx, l, kY float64
	var dy, dz, kZ, k0, dA, dB, dC, dD, dE, dF, dG float64
	_, _, _ = dY, eg, et
	dH = m.G0
	b = dH - 4768
	m.G0 = b
	if 33030144 <= uint32(b+2704) {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dI-(b+2704)) < 131073 {
		goto m
	}
	Fn1428(m, b+2704)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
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
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fL
	Fn3808(m, b+2672, b+2000, 157256, 1407536)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = X
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fM
	switch base.I32_wrap_i64(X) {
	case 0:
		goto z
	default:
	case 7:
		goto A
	}
B:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fS
	Fn1560(m, b+4752, b+1904, 157120, b+1888, 1407608, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fW
	Fn3808(m, b+4752, b+1872, 157240, 1407680)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bs
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fY
	Fn3808(m, b+4752, b+1856, 89776, 1407752)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Y
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bu
	bv = Y & 4294967295
	if bv != 7 {
		goto C
	}
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.I32_trunc_sat_f64_u(kr) == 0 {
		goto D
	}
C:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if dR != 7 {
		goto E
	}
	ks = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.I32_trunc_sat_f64_u(ks) == 0 {
		goto F
	}
E:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f0
	Fn3808(m, b+4752, b+1840, 5336, 1407824)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bx
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = f4
	Fn3808(m, b+2608, b+1824, 5336, 1407896)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	if dU == 0 {
		goto G
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f8
	Fn1560(m, b+2592, b+1808, 5336, b+1792, 1407968, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if bv == 0 {
		goto H
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gc
	Fn1560(m, b+4752, b+1776, 5336, b+1760, 1408040, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ge
F:
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gg
	Fn3808(m, b+4752, b+1744, 157240, 1408112)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Z
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gh
	by = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	O = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	P = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if Z != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	aB = base.B2i32(by != 1) | base.F64_ne(P, O)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(aB)
	if aB != 0 {
		goto c
	}
g:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gs
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bD
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gt
	if base.I32_wrap_i64(bD) == 0 {
		goto J
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gx
	Fn1560(m, b+4752, b+1616, 157240, b+1600, 1408328, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gz
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bE
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bF
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gB
	Fn1560(m, b+4752, b+1584, 89776, b+1568, 1408400, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gD
D:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gF
	Fn3808(m, b+4752, b+1552, 157224, 1408472)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bG
	kt = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	R = base.I32_trunc_sat_f64_u(kt)
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2664)))
	if bI != 7 {
		goto n
	}
	if R != 0 {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 0 {
		goto K
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gJ
	Fn1560(m, b+4752, b+112, 148144, b+96, 1408544, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cw = X & 4294967295
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	if R != 0 {
		goto M
	}
	dG = float64(1)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = dG
	if R != 0 {
		goto o
	}
	if base.I32_wrap_i64(cw) == 0 {
		goto O
	}
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cy
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	Fn1560(m, b+4752, b+80, 147208, b+64, 1410920, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kl
o:
	fB = 2
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[42]))))
	W = bn * 12
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	fC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	if uint32(fC) <= uint32(H) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43]))) = H + bo
	fD = *(*int32)(unsafe.Add(a, _consts[45]))
	fE = 72
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(H)>>4)))) = uint8(fE)
	x = H
Q:
	bp = 0
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	I = fG + x
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	km = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kn
	Fn3808(m, b+4752, b+48, 148144, 1410992)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	Fn3773(m, x, 0, b+32)
	a = m.M
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kp
	Fn3808(m, b+4752, b+16, 157104, 1411064)
	a = m.M
	fI = m.ExcPending
	if fI == 0 {
		cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
		*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cB
		cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
		*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cC
		*(*int64)(unsafe.Add(a, uint32(b))) = cC
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB
		Fn3773(m, x, 1, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
		m.G0 = b + 4768
		return
	}
a:
	return
z:
	Fn3696(m, 42, 84208)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if base.I32_trunc_sat_f64_u(kq) != 0 {
		goto B
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j
	bq = 4685828286511579136
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = j
	Fn1510(m, b+2320, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fO
	Fn3694(m, b+1920)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3696(m, 42, 84208)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kh
	Fn3694(m, b+256)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3696(m, 42, 84208)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn3696(m, 42, 84208)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn3696(m, 42, 84208)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gm = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gm
	gn = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gn
	Fn3808(m, b+4752, b+1696, 84800, 1408184)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aa
	Fn3808(m, b+2560, b+1680, 84816, 1408256)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bz = 4685832959435997184
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bB
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gq
	Fn2465(m, b+4752, b+1664, b+1648, b+1632)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto g
I:
	aC = base.I32_wrap_i64(by)
	aD = base.I32_wrap_i64(Z)
	if aD&-129 != 67 {
		goto R
	}
	if aC&-129 == 67 {
		goto S
	}
R:
	if aD == aC {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	goto c
S:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gl
	aE = Fn3789(m, b+1728, b+1712)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	if aE != 0 {
		goto U
	}
	cE = float64(1)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cE
	if aE != 0 {
		goto g
	}
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	dY = base.B2i32(base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(O))
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(O) {
		goto W
	}
	cD = float64(0)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cD
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(O) {
		goto c
	}
	goto g
W:
	cD = float64(1)
	goto X
U:
	cE = float64(0)
	goto V
K:
	Fn3696(m, 42, 84208)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gL
	Fn3808(m, b+4752, b+1536, 5336, 1408616)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ae
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ad
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	k = base.F64_convert_i32_u(l1)
	i = float64(0)
b:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gN
	Fn3808(m, b+4752, b+1520, 146008, 1408688)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ag
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ag
	if ag == 1 {
		aF = b + 2608
		goto Y
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gP
	Fn1524(m, b+4752, b+1504)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aF = b + 4752
Y:
	y = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
aa:
	B = aH & -536870913
	e = base.F64_convert_i32_s(B)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = e
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bK
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gS
	Fn3808(m, b+4752, b+1488, 146008, 1408760)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ah
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gT
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if bL != 1 {
		goto ab
	}
	if ah != 1 {
		goto d
	}
	if base.F64_eq(cH, cI) != 0 {
		goto h
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = k
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bM
	cJ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = cJ
	if bM == 1 {
		p = cJ
		goto ac
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gZ
	Fn1524(m, b+4752, b+1424)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ku = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	p = ku
ac:
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ae:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		aN = B
		goto af
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aM = 0
		goto ag
	}
	cM = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), cM)), e)
	if base.F64_lt(am, float64(0)) != 0 {
		goto ah
	}
	cN = am
ai:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cN))
ag:
	aN = aM
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if base.F64_eq(e, base.F64_convert_i32_s(aN&aL)) != 0 {
		goto aj
	}
	cO = float64(0)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cO
al:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(bO+-1) {
		goto am
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto q
	}
r:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iR
	Fn3808(m, b+4752, b+688, 187360, 1409912)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ca
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iT
	Fn3808(m, b+4752, b+672, 187376, 1409984)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iV
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	Fn3808(m, b+4752, b+656, 100320, 1410056)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iY
	kR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	Fn3808(m, b+4752, b+640, 187392, 1410128)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cc
	dm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = dm
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i1
	Fn3808(m, b+4752, b+624, 187416, 1410200)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cd
	dn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = dn
	V = 7
	Fn1512(m, b+2416, V)
	a = m.M
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	g = o + base.I32_trunc_sat_f64_u(kS)
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = kT
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(i2)
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = kU
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(i3)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(iZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = kQ
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = kR
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = dm
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = dn
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(V)
	ba = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	if ba != 0 {
		goto an
	}
	e2 = Fn3776(m, 192120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(e2)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ce
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i6
	Fn2021(m, b+4752, b+608, 1074104, b+592)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
ao:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = i8
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	switch e4 {
	case 0:
		goto ap
	default:
	case 7:
		goto aq
	}
ar:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = je
	Fn1560(m, b+2400, b+576, 5336, b+560, 1410272, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jg
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = k
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ch
	kW = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = kW
	if ch == 0 {
		goto at
	}
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ci
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ji
	cj = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ci
	Fn1778(m, b+2352, b+544, b+528, -1595575382)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if jj == 1 {
		bb = b + 2352
		goto au
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jl
	Fn1524(m, b+2192, b+512)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bb = b + 2192
au:
	A = *(*float64)(unsafe.Add(a, uint32(bb)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
aw:
	be = base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18))
	if be != 0 {
		bg = B
		goto ax
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bf = 0
		goto ay
	}
	dq = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), dq)), e)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto az
	}
	dr = ay
aA:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dr))
ay:
	bg = bf
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_s(bg | bd)
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ck
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jo
	Fn1560(m, b+4752, b+496, 147208, b+480, 1410344, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = k
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cl
	ds = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = ds
	if cl == 1 {
		w = ds
		goto aB
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = js
	Fn1524(m, b+4752, b+464)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	kX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	w = kX
aB:
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto aC
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
aD:
	if be != 0 {
		bk = B
		goto aE
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		bj = 0
		goto aF
	}
	dv = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), dv)), e)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto aG
	}
	dw = aA
aH:
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dw))
aF:
	bk = bj
aE:
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = uint8(fb)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = base.F64_convert_i32_s(bk | bi)
	dx = i
aI:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ju
	Fn3808(m, b+4752, b+448, 5336, 1410416)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cm
	l = dx
e:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if fd != 7 {
		goto aJ
	}
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.I32_trunc_sat_f64_u(kY) == 0 {
		goto i
	}
aJ:
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dy = *(*float64)(unsafe.Add(a, uint32(l3)))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if cp != 1 {
		goto aK
	}
	if co != 1 {
		i = l
		goto b
	}
	if base.F64_ne(dz, dy) != 0 {
		i = l
		goto b
	}
i:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	switch ff {
	case 0:
		goto aL
	default:
	case 7:
		goto aM
	}
aN:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jE
	Fn1560(m, b+4752, b+400, 5336, b+384, 1410488, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jG
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jH
	k0 = *(*float64)(unsafe.Add(a, uint32(d)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = k0
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jJ
	Fn3808(m, b+4752, b+368, 148144, 1410560)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cr
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	Fn2470(m, b+2048, b+352, b+336, b+320, b+304)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(cs+-1) {
		goto aP
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		goto j
	}
f:
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fn == 0 {
		goto aQ
	}
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jV
	Fn1560(m, b+4752, b+240, 148144, b+224, 1410632, 1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j1
	Fn1560(m, b+4752, b+208, 157224, b+192, 1410704, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j7
	Fn1560(m, b+4752, b+176, 157240, b+160, 1410776, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = j9
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2696)))
	if cv == 0 {
		goto aR
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kd
	Fn1560(m, b+4752, b+144, 157144, b+128, 1410848, 1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kf
	if bI == 7 {
		cw = cv
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	goto o
aR:
	Fn3696(m, 42, 84208)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn3696(m, 42, 84208)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn3696(m, 42, 84208)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		aG = 0
		goto aS
	}
	cF = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), cF)), y)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto aT
	}
	cG = ak
aU:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
aS:
	aH = aG
	goto aa
aT:
	cG = base.F64_add(ak, cF)
	goto aU
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = k
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bN
	cP = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = cP
	if bN == 1 {
		q = cP
		goto aV
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g1
	Fn1524(m, b+4752, b+1440)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	q = kv
aV:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aX:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		aR = B
		goto aY
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aQ = 0
		goto aZ
	}
	cS = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), cS)), e)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto a0
	}
	cT = ao
a1:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cT))
aZ:
	aR = aQ
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if base.F64_eq(e, base.F64_convert_i32_s(aR&aP)) != 0 {
		goto a2
	}
	cU = float64(0)
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cU
	goto al
ab:
	aI = base.I32_wrap_i64(ah)
	aJ = base.I32_wrap_i64(bL)
	if aJ&-129 != 67 {
		goto a4
	}
	if aI&-129 == 67 {
		goto a5
	}
a4:
	if aJ != aI {
		goto d
	}
	if base.I32_trunc_sat_f64_u(cH) != base.I32_trunc_sat_f64_u(cI) {
		goto d
	}
	goto h
a5:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gX
	eb = Fn3789(m, b+1472, b+1456)
	a = m.M
	if eb != 0 {
		goto h
	}
	goto d
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aK = 0
		goto a6
	}
	cK = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cK)), p)
	if base.F64_lt(al, float64(0)) != 0 {
		goto a7
	}
	cL = al
a8:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
a6:
	aL = aK
	goto ae
a7:
	cL = base.F64_add(al, cK)
	goto a8
ah:
	cN = base.F64_add(am, cM)
	goto ai
aj:
	cO = float64(1)
	goto ak
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aO = 0
		goto a9
	}
	cQ = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cQ)), q)
	if base.F64_lt(an, float64(0)) != 0 {
		goto ba
	}
	cR = an
bb:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
a9:
	aP = aO
	goto aX
ba:
	cR = base.F64_add(an, cQ)
	goto bb
a0:
	cT = base.F64_add(ao, cS)
	goto a1
a2:
	cU = float64(1)
	goto a3
q:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g5
	Fn3808(m, b+2576, b+1392, 187360, 1408832)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g6
	n = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = n
	C = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	eg = base.B2i32(n != 1)
	if n != 1 {
		goto s
	}
	if base.F64_ne(C, float64(0)) != 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if eh == 7 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4607182418800017408
bd:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ha
	Fn3808(m, b+2544, b+1376, 100320, 1408904)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hc
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	Fn3808(m, b+4752, b+1360, 187392, 1408976)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hf
	ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	Fn3808(m, b+4752, b+1344, 187416, 1409048)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	kz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	S = 7
	Fn1512(m, b+2448, S)
	a = m.M
	kA = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	h = o + base.I32_trunc_sat_f64_u(kA)
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(hh)
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(el)
	em = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(em)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(hg)
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(S)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = kx
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ky
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = kz
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = J
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	if aT != 0 {
		goto be
	}
	en = Fn3776(m, 191976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(en)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bP
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hk
	Fn2021(m, b+4752, b+1328, 1073960, b+1312)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if ep == 0 {
		goto bg
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ho
	Fn1560(m, b+4752, b+1296, 5336, b+1280, 1409120, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	kB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = kB
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bQ
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hp
bh:
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	ap = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ap
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if bR != 1 {
		goto bi
	}
	E = base.B2i32(D == 1) & base.F64_eq(cY, ap)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(E)
	if E == 0 {
		Q = i
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4607182418800017408
	Q = float64(1)
k:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ik
	Fn3808(m, b+4752, b+896, 100320, 1409696)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b6
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))))
	kP = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(U) & 255
	if 1 < uint32((U+-1)&255) {
		goto bj
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto u
	}
l:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iw
	Fn3808(m, b+4752, b+800, 187392, 1409768)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aj
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ix
	if 1 < uint64(aj+-1) {
		goto bk
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto v
	}
w:
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iD
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = L
	iE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iJ
	Fn2470(m, b+4752, b+752, b+736, b+720, b+704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iL
bl:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iN
	dx = Q
	goto aI
am:
	if bO == 0 {
		goto r
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g3
	ee = Fn3682(m, b+1408)
	a = m.M
	if ee == 0 {
		goto r
	}
	goto q
bm:
	Fn3696(m, 42, 84208)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn3696(m, 42, 84208)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = k
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bS
	cZ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = cZ
	if bS == 1 {
		r = cZ
		goto bn
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hv
	Fn1524(m, b+4752, b+1232)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	kC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	r = kC
bn:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bo
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bp:
	et = base.B2i32(n == 1)
	if n == 1 {
		s = C
		goto bq
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hx
	Fn1524(m, b+2192, b+1216)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	s = kD
bq:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto br
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bs:
	if n != 1 {
		goto x
	}
	if base.F64_ne(C, base.F64_convert_i32_s(aY&aW)) != 0 {
		goto x
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hz
	Fn3808(m, b+4752, b+1200, 5336, 1409192)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bU
	as = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = as
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if bV != 1 {
		goto bt
	}
	if base.B2i32(F != 1)|base.F64_ne(c4, as) != 0 {
		goto bu
	}
	c5 = float64(1)
bv:
	l = c5
	goto e
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	kw = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	aS = base.I32_trunc_sat_f64_u(kw)
	if aS != 0 {
		goto bw
	}
	cX = float64(0)
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = cX
	if aS == 0 {
		goto bh
	}
	goto bd
bw:
	cX = float64(1)
	goto bx
be:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aT)
	goto bf
bi:
	aU = base.I32_wrap_i64(bR)
	if aU&-129 != 67 {
		goto by
	}
	if D&127 == 67 {
		hq = *(*int64)(unsafe.Add(a, uint32(b)+2488))
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(b)+2480))
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hr
		hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
		*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
		*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ht
		er = Fn3789(m, b+1264, b+1248)
		a = m.M
		E = er
		goto t
	}
by:
	if aU != D {
		*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 0
		Q = i
		goto k
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(cY) == base.I32_trunc_sat_f64_u(ap))
	goto t
bo:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aV = 0
		goto bz
	}
	c0 = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), c0)), r)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto bA
	}
	c1 = aq
bB:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c1))
bz:
	aW = aV
	goto bp
bA:
	c1 = base.F64_add(aq, c0)
	goto bB
br:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aX = 0
		goto bC
	}
	c2 = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), c2)), s)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto bD
	}
	c3 = ar
bE:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
bC:
	aY = aX
	goto bs
bD:
	c3 = base.F64_add(ar, c2)
	goto bE
x:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hF
	Fn3808(m, b+4752, b+1152, 187360, 1409264)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bW
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hI
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	Fn3808(m, b+4752, b+1136, 100320, 1409336)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hK
	kF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	Fn3808(m, b+4752, b+1120, 187392, 1409408)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hN
	kG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	Fn3808(m, b+4752, b+1104, 187416, 1409480)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bX
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hP
	kH = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	G = 7
	Fn1512(m, b+2432, G)
	a = m.M
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	f = o + base.I32_trunc_sat_f64_u(kI)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(bX)
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(hL)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(hO)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = kE
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = kF
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = kG
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = kH
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = ai
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(G)
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	if a0 != 0 {
		goto bF
	}
	eC = Fn3776(m, 192048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(eC)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bY
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hS
	Fn2021(m, b+4752, b+1088, 1074032, b+1072)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
bG:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hU
	eE = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	switch eE {
	case 0:
		goto bH
	default:
	case 7:
		goto bI
	}
bJ:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h0
	Fn1560(m, b+4752, b+1056, 5336, b+1040, 1409552, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = h1
	kK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = kK
	T = b + 2512
bK:
	h2 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	kL = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b1
	if b1 == 0 {
		goto bm
	}
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b2
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h5
	b3 = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b2
	Fn1778(m, b+2368, b+1024, b+1008, -1595575382)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if h6 == 1 {
		a1 = b + 2368
		goto bL
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h8
	Fn1524(m, b+4752, b+992)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	a1 = b + 4752
bL:
	z = *(*float64)(unsafe.Add(a, uint32(a1)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto bM
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
bN:
	if n == 1 {
		t = C
		goto bO
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ia
	Fn1524(m, b+2192, b+976)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	t = kM
bO:
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(a5 | a3)
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b4
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b4
	id = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = id
	Fn1560(m, b+2384, b+960, 147208, b+944, 1409624, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = k
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = b5
	dc = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = dc
	if b5 == 1 {
		u = dc
		goto bR
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ig
	Fn1524(m, b+4752, b+928)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	u = kN
bR:
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bS
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bT:
	if n == 1 {
		v = C
		goto bU
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ii
	Fn1524(m, b+2192, b+912)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	v = kO
bU:
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bV
	}
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	dh = base.F64_convert_i32_s(a9 | a7)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = dh
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = uint8(eN)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = dh
	Q = i
	goto k
bt:
	aZ = base.I32_wrap_i64(bV)
	if aZ&-129 != 67 {
		goto y
	}
	if F&127 != 67 {
		goto y
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hD
	ew = Fn3789(m, b+1184, b+1168)
	a = m.M
	if ew == 0 {
		goto bX
	}
	c6 = float64(1)
bY:
	l = c6
	goto e
bu:
	c5 = i
	goto bv
y:
	if aZ != F {
		l = i
		goto e
	}
	if base.I32_trunc_sat_f64_u(c4) != base.I32_trunc_sat_f64_u(as) {
		goto bZ
	}
	c7 = float64(1)
b0:
	l = c7
	goto e
bX:
	c6 = i
	goto bY
bZ:
	c7 = i
	goto b0
bF:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(a0)
	goto bG
bH:
	Fn3696(m, 42, 84208)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.I32_trunc_sat_f64_u(kJ) != 0 {
		goto bJ
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bZ
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hW
	T = b + 2640
	goto bK
bM:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		a2 = 0
		goto b1
	}
	c8 = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), c8)), z)
	if base.F64_lt(at, float64(0)) != 0 {
		goto b2
	}
	c9 = at
b3:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c9))
b1:
	a3 = a2
	goto bN
b2:
	c9 = base.F64_add(at, c8)
	goto b3
bP:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		a4 = 0
		goto b4
	}
	da = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), da)), t)
	if base.F64_lt(au, float64(0)) != 0 {
		goto b5
	}
	db = au
b6:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
b4:
	a5 = a4
	goto bQ
b5:
	db = base.F64_add(au, da)
	goto b6
bS:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a6 = 0
		goto b7
	}
	dd = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dd)), u)
	if base.F64_lt(av, float64(0)) != 0 {
		goto b8
	}
	de = av
b9:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(de))
b7:
	a7 = a6
	goto bT
b8:
	de = base.F64_add(av, dd)
	goto b9
bV:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a8 = 0
		goto ca
	}
	df = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), df)), v)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto cb
	}
	dg = aw
cc:
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
ca:
	a9 = a8
	goto bW
cb:
	dg = base.F64_add(aw, df)
	goto cc
u:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = K
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iu
	Fn2470(m, b+4752, b+864, b+848, b+832, b+816)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto l
bj:
	if U&255 == 0 {
		goto l
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = im
	eP = Fn3682(m, b+880)
	a = m.M
	if eP == 0 {
		goto l
	}
	goto u
v:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iB
	Fn3808(m, b+4752, b+768, 187416, 1409840)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b8
	goto bl
bk:
	if aj == 0 {
		goto w
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iz
	eS = Fn3682(m, b+784)
	a = m.M
	if eS == 0 {
		goto w
	}
	goto v
an:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ba)
	goto ao
ap:
	Fn3696(m, 42, 84208)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.I32_trunc_sat_f64_u(kV) != 0 {
		goto ar
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cf
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ja
	goto as
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		bc = 0
		goto cd
	}
	do = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), do)), A)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto ce
	}
	dp = ax
cf:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
cd:
	bd = bc
	goto aw
ce:
	dp = base.F64_add(ax, do)
	goto cf
az:
	dr = base.F64_add(ay, dq)
	goto aA
aC:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bh = 0
		goto cg
	}
	dt = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), dt)), w)
	if base.F64_lt(az, float64(0)) != 0 {
		goto ch
	}
	du = az
ci:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(du))
cg:
	bi = bh
	goto aD
ch:
	du = base.F64_add(az, dt)
	goto ci
aG:
	dw = base.F64_add(aA, dv)
	goto aH
aK:
	bl = base.I32_wrap_i64(co)
	bm = base.I32_wrap_i64(cp)
	if bm&-129 != 67 {
		goto cj
	}
	if bl&-129 == 67 {
		goto ck
	}
cj:
	if bm != bl {
		i = l
		goto b
	}
	if base.I32_trunc_sat_f64_u(dz) != base.I32_trunc_sat_f64_u(dy) {
		i = l
		goto b
	}
	goto i
ck:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jy
	fe = Fn3789(m, b+432, b+416)
	a = m.M
	if fe == 0 {
		i = l
		goto b
	}
	goto i
aL:
	Fn3696(m, 42, 84208)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.I32_trunc_sat_f64_u(kZ) != 0 {
		goto aN
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jA
	goto aO
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = k
	fl = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = uint8(fl)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = l
	dC = float64(0)
	if base.F64_gt(l, dC)|base.F64_lt(l, dC) != 1 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = k
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ct
	dD = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(l4))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.B2i32(ct != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dD) != 0))
cl:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(cu+-1) {
		goto cm
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) != 1 {
		goto f
	}
	goto p
aP:
	if cs == 0 {
		goto j
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jP
	fk = Fn3682(m, b+288)
	a = m.M
	if fk != 0 {
		goto f
	}
	goto j
cm:
	if cu == 0 {
		goto f
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jR
	fm = Fn3682(m, b+272)
	a = m.M
	if fm != 0 {
		goto p
	}
	goto f
M:
	dG = float64(0)
	goto N
P:
	fF = Fn3698(m, bo, 72)
	a = m.M
	x = fF
	goto Q
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ci, b, cj, ck, d, aq, ar, P, H, cl, cm, cn, co, i, cp, as int32
	var cq, at, cr, e, cs, I, Q, au, C, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, av, aw, q, ax, R, cC, cD, cE, cF, cG, cH, cI, ay, cJ int32
	var az, cK, aA, cL, cM, cN, aB, r, aC, S, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, aD, cW, aE, cX, cY, aF, aG, T, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, U, F, da, db, aH, aI, dc, dd, de, aJ, aK int32
	var aL, V, df, dg, dh, di, dj, aM, J, dk, dl, dm, dn, do, aN, s int32
	var aO, W, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aP, dz, dA, dB int32
	var aQ, aR, t, aS, X, dC, dD, dE, dF, dG, dH, dI, dJ, aT, dK, aU int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, aV, K, dT, dU, dV, dW, dX, aW int32
	var u, aX, Y, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aY, d8, d9 int32
	var ea, aZ, a0, v, a1, Z, eb, ec, ed, ee, ef, eg, eh, ei, a2, ej int32
	var a3, ek, el, em, a4, aa, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, a5, a6, ab, ey, ez, eA, a7, eB, a8, eC, a9, ba, bb, ac, eD int32
	var bc, eE, eF, eG, bd, be, bf, ad, eH, bg, eI, eJ int32
	var c, bh, L, D, eK, eL, eM, ae, af, bi, eN, bj, E, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, bk, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, w, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, bl, bm, ft, bn, fu, fv, fw, N int64
	var j, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, x int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, bo, bp, f3, bq, f4, f5, f6, f7, f8, k, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, ag, gq, gr, gs int64
	var gt, gu, gv, br, ah, gw, gx, gy, gz, gA, gB, gC, bs, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, ai, G, gY, gZ, g0, g1, bt, bu, g2, g3, g4, g5, g6, g7 int64
	var g8, g9, bv, ha, hb, bw, hc, hd, he, aj, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, ho, hp, hq, y, hr, hs, ht, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, hD, hE, hF, hG, bx, by, hH, bz, hI, hJ, hK, l, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, z, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, bA, bB, ib, bC, ic, id int64
	var ie, n, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, bD, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, bE, bF, bG, iF int64
	var iG, iH, iI, ak, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bH, iT int64
	var iU, A, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int64
	var i9, ja, jb, jc, bI, bJ, jd, bK, je, jf, jg, o, jh, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, B, jv, al, bL, jw, jx int64
	var am, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int64
	var jN, jO, jP, p, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int64
	var j2, j3, j4, j5, bM, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int64
	var bN, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, bO, bP int64
	var bQ, ku, kv, bR, bS, kw, kx, ky, bT, kz, kA, bU, kB, kC, kD, bV int64
	var kE, kF, bW, kG, kH, kI int64
	var kJ, kK, an, f, bX, kL, kM, kN, kO, kP, O, kQ, kR, kS, bY, bZ float64
	var b0, b1, kT, b2, b3, kU, kV, b4, b5, kW, b6, b7, kX, h, kY, kZ float64
	var k0, k1, k2, b8, k3, k4, g, k5, k6, k7, k8, k9, b9, la, lb, ca float64
	var lc, ao, ap, cb, ld, le, lf, lg, cc, cd, lh, li, ce, cf, lj, cg float64
	var ch float64
	_, _, _ = ct, dk, dT
	ci = m.G0
	b = ci - 4976
	m.G0 = b
	if 33030144 <= uint32(b+2912) {
		goto A
	}
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cj-(b+2912)) < 131073 {
		goto A
	}
	Fn1428(m, b+2912)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
A:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[42]))))
	P = aq * 12
	H = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	if uint32(cl) <= uint32(H) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43]))) = H + ar
	cm = *(*int32)(unsafe.Add(a, _consts[45]))
	cn = 37
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(H)>>4)))) = uint8(cn)
	i = H
ak:
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cp+i))) = l1
	as = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	at = cq + i + as
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(as)
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cr+i)+4)) = 1
	e = d + i
	kJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = kJ
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bh)
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto al
	}
	Fn3725(m, i)
	a = m.M
al:
	L = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = D
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eL
	cs = 0
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	Q = I + 534
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	kK = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ae = D
	af = eM
	an = kK
	au = cs
	f = float64(0)
am:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2872)))
	if bi == 7 {
		goto an
	}
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	E = eN
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = f
	C = base.I32_wrap_i64(E)
	ct = base.B2i32(C != 72)
	if C != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	kL = *(*float64)(unsafe.Add(a, uint32(l4)))
	cu = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(kL))))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(cu)
aq:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if eQ != 1 {
		goto B
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if eR != 1 {
		goto B
	}
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	kN = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_lt(kM, kN) != 0 {
		goto C
	}
	ai = E
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = an
	G = ai
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = f
	F = base.I32_wrap_i64(G)
	if F != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	kV = *(*float64)(unsafe.Add(a, uint32(l4)))
	da = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(kV))))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(da)
as:
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if bu != 1 {
		goto at
	}
	if bt != 1 {
		goto c
	}
	if base.F64_ne(b4, b5) != 0 {
		goto c
	}
F:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g9
	Fn1375(m, b+4960, dd, b+1472, b+1456)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bv = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bv
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(aK)
	aL = d + aK
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+3600)))
	kW = *(*float64)(unsafe.Add(a, uint32(aL)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = base.I64_extend_i32_u(V) & 255
	if 1 < uint32((V+-1)&255) {
		goto au
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto G
	}
b:
	m.G0 = b + 4976
	return
a:
	return
aj:
	co = Fn3698(m, ar, 37)
	a = m.M
	i = co
	goto ak
an:
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if base.I32_trunc_sat_f64_u(bX) == 0 {
		ai = bj
		goto D
	}
	E = bj
	goto ao
ap:
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eP
	Fn2466(m, b+2816, b+2256)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aq
C:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eX
	Fn3808(m, b+2832, b+2208, 46744, 1370816)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = f
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bk
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if eY != bk {
		goto av
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_gt(kO, f) != 0 {
		goto H
	}
aw:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e6
	Fn3808(m, b+2800, b+2160, 148128, 1370888)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e8
	av = base.B2i32(bi != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0)
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fa
	if C != 72 {
		goto ay
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto I
	}
	q = base.I32_trunc_sat_f64_u(f)
az:
	if 2147483646 < uint32(q) {
		goto J
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto J
	}
	kP = *(*float64)(unsafe.Add(a, uint32(l4)))
	ax = base.I32_trunc_sat_f64_u(kP)
	R = d + ax
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cC) <= uint32(q) {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cD) <= uint32(q) {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+cE+q<<3)))
	if w == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(w) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = w
g:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bm
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ft
	if base.I32_wrap_i64(bm) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(ax)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bn
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fu
	Fn2158(m, b+2768, b+2048, q)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
aB:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fw
h:
	ay = au & 1
	if ay != 0 {
		N = af
		O = an
		goto aC
	}
	cJ = 0
	az = Fn3676(m, cJ, 6)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = az + cK
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aA))) = I + 532
	N = 6
	O = base.F64_convert_i32_u(az)
aC:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = j
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fG
	Fn1380(m, b+2784, b+2032, cL, b+2016, b+2000, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if cN != 7 {
		goto K
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.I32_trunc_sat_f64_u(kQ) != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = O
	if av != 0 {
		G = E
		goto E
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fI
	G = E
	goto E
B:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eV
	cw = Fn3802(m, b+2240, b+2224)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != -1 {
		ai = E
		goto D
	}
	goto C
H:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 0
	av = 0
	goto ax
av:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e2
	cz = Fn3802(m, b+2192, b+2176)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 1 {
		goto aw
	}
	goto H
f:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bl
	goto g
ay:
	if C&-129 != 67 {
		goto aD
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fk
	Fn1680(m, b+4960, b+2112, b+2096)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fm
	goto h
I:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aE
	}
	aw = 0
aF:
	q = aw
	goto az
aE:
	aw = -1
	goto aF
J:
	fb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fe
	Fn2472(m, b+4960, b+2080, b+2064)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fg
	goto h
aA:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto g
aD:
	fn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fq
	Fn2472(m, b+4960, b+2144, b+2128)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fs
	goto h
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fK
	if C != 72 {
		goto aG
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto L
	}
	r = base.I32_trunc_sat_f64_u(f)
aH:
	if 2147483646 < uint32(r) {
		goto M
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto M
	}
	kR = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = base.I32_trunc_sat_f64_u(kR)
	S = d + aC
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cO) <= uint32(r) {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cP) <= uint32(r) {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+cQ+r<<3)))
	if x == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(x) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = x
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bp
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f3
	if base.I32_wrap_i64(bp) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(aC)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bq
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f4
	Fn2158(m, b+4960, b+1824, r)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f6
aJ:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = f8
k:
	if ay != 0 {
		goto aK
	}
	cV = 0
	aD = Fn3676(m, cV, 6)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = aD + cW
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(aD)
aK:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = k
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gi
	Fn1288(m, b+4960, b+1808, cX, b+1792, b+1776, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(aF)
	aG = d + aF
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	kS = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(T) & 255
	if 1 < uint32((T+-1)&255) {
		goto aL
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto N
	}
l:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ag
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gq
	if 1 < uint64(ag+-1) {
		goto aM
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto O
	}
m:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ah
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gw
	if 1 < uint64(ah+-1) {
		goto aN
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) == 1 {
		goto P
	}
n:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = f
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gF
	Fn400(m, b+4960, c5, b+1600, b+1584, b+1568)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gJ
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	switch c7 {
	case 0:
		goto aO
	default:
	case 7:
		goto aP
	}
aQ:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gP
	Fn1560(m, b+4960, b+1552, 148128, b+1536, 1380392, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gR
	U = b + 2816
aR:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gX
	ae = 6
	af = N
	an = O
	au = 1
	f = base.F64_add(f, float64(1))
	goto am
i:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bo
	goto j
aG:
	if C&-129 != 67 {
		goto aS
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fU
	Fn1680(m, b+4960, b+1888, b+1872)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fW
	goto k
L:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aT
	}
	aB = 0
aU:
	r = aB
	goto aH
aT:
	aB = -1
	goto aU
M:
	fL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fO
	Fn2472(m, b+4960, b+1856, b+1840)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fQ
	goto k
aI:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto j
aS:
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f0
	Fn2472(m, b+4960, b+1920, b+1904)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = f2
	goto k
N:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gp
	goto l
aL:
	if T&255 == 0 {
		goto l
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gm
	cZ = Fn3682(m, b+1696)
	a = m.M
	if cZ == 0 {
		goto l
	}
	goto N
O:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gu
	Fn3808(m, b+4960, b+1664, 146928, 1379888)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gv
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 2
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(br) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(kT) == 0))
	goto m
aM:
	if ag == 0 {
		goto m
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gs
	c0 = Fn3682(m, b+1680)
	a = m.M
	if c0 == 0 {
		goto m
	}
	goto O
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gC
	Fn398(m, b+4960, c3, b+1632, b+1616)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto n
aN:
	if ah == 0 {
		goto n
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gy
	c2 = Fn3682(m, b+1648)
	a = m.M
	if c2 == 0 {
		goto n
	}
	goto P
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = O
	Fn3696(m, 42, 84208)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.I32_trunc_sat_f64_u(kU) != 0 {
		goto aQ
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
	U = b + 2784
	goto aR
ar:
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gZ
	Fn2466(m, b+4960, b+1520)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g1
	goto as
c:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if dj != 7 {
		goto Q
	}
	kX = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.I32_trunc_sat_f64_u(kX) != 0 {
		goto Q
	}
	aj = ae
	h = f
	aM = 0
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = h
	J = base.I32_wrap_i64(G)
	dk = base.B2i32(J != 72)
	if J != 72 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	kY = *(*float64)(unsafe.Add(a, uint32(l4)))
	dl = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(kY))))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(dl)
aX:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if hj != 1 {
		goto R
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if hk != 1 {
		goto R
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_lt(kZ, k0) != 0 {
		goto S
	}
aY:
	bV = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bV
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(bd)
	be = *(*int32)(unsafe.Add(a, uint32(d+bd)))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(be)
	bf = d + be
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+3600)))
	lj = *(*float64)(unsafe.Add(a, uint32(bf)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(ad) & 255
	if 1 < uint32((ad+-1)&255) {
		goto aZ
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto o
	}
	goto b
at:
	aH = base.I32_wrap_i64(bt)
	aI = base.I32_wrap_i64(bu)
	if aI&-129 != 67 {
		goto a0
	}
	if aH&-129 == 67 {
		goto a1
	}
a0:
	if aI != aH {
		goto c
	}
	if base.I32_trunc_sat_f64_u(b4) == base.I32_trunc_sat_f64_u(b5) {
		goto F
	}
	goto c
a1:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g5
	dc = Fn3789(m, b+1504, b+1488)
	a = m.M
	if dc == 0 {
		goto c
	}
	goto F
G:
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = *(*int32)(unsafe.Add(a, uint32(d+dg)))
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	he = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hc
	Fn385(m, b+2720, dh, b+1424, b+1408)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
au:
	if V&255 == 0 {
		goto b
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hb
	df = Fn3682(m, b+1440)
	a = m.M
	if df == 0 {
		goto b
	}
	goto G
Q:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iG
	Fn399(m, b+4960, b+1392)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iI
	ak = ae
	g = f
	aV = 0
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = g
	K = base.I32_wrap_i64(G)
	dT = base.B2i32(K != 72)
	if K != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	k5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	dU = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(k5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(dU)
a4:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if iN != 1 {
		goto T
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if iO != 1 {
		goto T
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_lt(k6, k7) != 0 {
		goto U
	}
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(a5)
	a6 = d + a5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	lg = *(*float64)(unsafe.Add(a, uint32(a6)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(ab) & 255
	if 1 < uint32((ab+-1)&255) {
		goto a6
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto V
	}
p:
	bT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bT
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(d+a9)))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(ba)
	bb = d + ba
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+3600)))
	li = *(*float64)(unsafe.Add(a, uint32(bb)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(ac) & 255
	if 1 < uint32((ac+-1)&255) {
		goto a7
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto W
	}
	goto b
aW:
	hf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hg
	Fn2466(m, b+4960, b+592)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hi
	goto aX
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = h
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hq
	if J != 72 {
		goto a8
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto X
	}
	s = base.I32_trunc_sat_f64_u(h)
a9:
	if 2147483646 < uint32(s) {
		goto Y
	}
	if base.F64_ne(h, base.F64_convert_i32_u(s)) != 0 {
		goto Y
	}
	k1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aO = base.I32_trunc_sat_f64_u(k1)
	W = d + aO
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(dp) <= uint32(s) {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dq) <= uint32(s) {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+dr+s<<3)))
	if y == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(y) {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = y
r:
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = by
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hH
	if base.I32_wrap_i64(by) != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(aO)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hI
	Fn2158(m, b+2704, b+400, s)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
bb:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hK
s:
	if aM&1 == 0 {
		dw = 0
		dx = Fn3676(m, dw, 6)
		a = m.M
		dy = *(*int32)(unsafe.Add(a, _consts[1]))
		aP = dx + dy
		*(*int32)(unsafe.Add(a, uint32(aP)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(aP))) = I + 531
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = l
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hS
	Fn1379(m, b+2864, b+384, dz, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if dB == 7 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = 4607182418800017408
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = h
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hU
	if F != 72 {
		goto be
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	t = base.I32_trunc_sat_f64_u(h)
bf:
	if 2147483646 < uint32(t) {
		goto aa
	}
	if base.F64_ne(h, base.F64_convert_i32_u(t)) != 0 {
		goto aa
	}
	k3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aS = base.I32_trunc_sat_f64_u(k3)
	X = d + aS
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(dC) <= uint32(t) {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dD) <= uint32(t) {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+dE+t<<3)))
	if z == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(z) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = z
u:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bB
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ib
	if base.I32_wrap_i64(bB) != 0 {
		goto bh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(aS)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ic
	Fn2158(m, b+2624, b+192, t)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
bh:
	id = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ie
v:
	if aj == 6 {
		goto bi
	}
	dJ = 0
	aT = Fn3676(m, dJ, 6)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = aT + dK
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(aT)
bi:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ip
	Fn1288(m, b+4960, b+176, dL, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ir
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = h
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bD
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	is = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iu
	Fn400(m, b+4960, dN, b+64, b+48, b+32)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = iy
	dP = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	switch dP {
	case 0:
		goto bj
	default:
	case 7:
		goto bk
	}
bl:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iE
	Fn1560(m, b+4960, b+16, 148128, b, 1382408, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
bm:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bE
	bG = 6
bn:
	aj = bG
	h = base.F64_add(h, float64(1))
	aM = 1
	goto aV
R:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ho
	dn = Fn3802(m, b+576, b+560)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != -1 {
		goto aY
	}
	goto S
q:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bx
	goto r
a8:
	if J&-129 != 67 {
		goto bo
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hy
	Fn1680(m, b+4960, b+464, b+448)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hA
	goto s
X:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bp
	}
	aN = 0
bq:
	s = aN
	goto a9
bp:
	aN = -1
	goto bq
Y:
	hr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hu
	Fn2472(m, b+2720, b+432, b+416)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto s
ba:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto r
bo:
	hB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hE
	Fn2472(m, b+4960, b+496, b+480)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hG
	goto s
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 2
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	aQ = base.I32_trunc_sat_f64_u(k2)
	if aQ != 0 {
		goto br
	}
	b8 = float64(0)
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = b8
	if aQ == 0 {
		bG = aj
		goto bn
	}
	goto bd
br:
	b8 = float64(1)
	goto bs
t:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bA
	goto u
be:
	if F&-129 != 67 {
		goto bt
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h2
	Fn1680(m, b+4960, b+256, b+240)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h4
	goto v
Z:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bu
	}
	aR = 0
bv:
	t = aR
	goto bf
bu:
	aR = -1
	goto bv
aa:
	hV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hY
	Fn2472(m, b+2640, b+224, b+208)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto v
bg:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto u
bt:
	h5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h8
	Fn2472(m, b+4960, b+288, b+272)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ia
	goto v
bj:
	Fn3696(m, 42, 84208)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.I32_trunc_sat_f64_u(k4) != 0 {
		goto bl
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iA
	goto bm
a3:
	iJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iK
	Fn2466(m, b+4960, b+1376)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iM
	goto a4
U:
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = g
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iU
	if K != 72 {
		goto bw
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	u = base.I32_trunc_sat_f64_u(g)
bx:
	if 2147483646 < uint32(u) {
		goto ac
	}
	if base.F64_ne(g, base.F64_convert_i32_u(u)) != 0 {
		goto ac
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aX = base.I32_trunc_sat_f64_u(k8)
	Y = d + aX
	dY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(dY) <= uint32(u) {
		goto w
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dZ) <= uint32(u) {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+d0+u<<3)))
	if A == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(A) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
x:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bJ
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jd
	if base.I32_wrap_i64(bJ) != 0 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(aX)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bK
	je = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = je
	Fn2158(m, b+2688, b+1136, u)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
bz:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jg
y:
	if aV&1 == 0 {
		d5 = 0
		d6 = Fn3676(m, d5, 6)
		a = m.M
		d7 = *(*int32)(unsafe.Add(a, _consts[1]))
		aY = d6 + d7
		*(*int32)(unsafe.Add(a, uint32(aY)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(aY))) = I + 533
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = o
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = o
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = js
	Fn1381(m, b+2848, b+1120, d8, b+1104, b+1088, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if ea == 7 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4607182418800017408
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ju
	if F != 72 {
		goto bC
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	v = base.I32_trunc_sat_f64_u(g)
bD:
	if 2147483646 < uint32(v) {
		goto ae
	}
	if base.F64_ne(g, base.F64_convert_i32_u(v)) != 0 {
		goto ae
	}
	la = *(*float64)(unsafe.Add(a, uint32(l4)))
	a1 = base.I32_trunc_sat_f64_u(la)
	Z = d + a1
	eb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(eb) <= uint32(v) {
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ec) <= uint32(v) {
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+ed+v<<3)))
	if B == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(B) {
		goto bE
	}
	ao = base.F64_reinterpret_i64(B)
	am = 1
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = ao
z:
	if ak == 6 {
		goto bF
	}
	ei = 0
	a2 = Fn3676(m, ei, 6)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = a2 + ej
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(a3))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(a2)
bF:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = p
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jZ
	Fn1288(m, b+4960, b+880, ek, b+864, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = j1
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = d + em
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	ap = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = base.I64_extend_i32_u(aa) & 255
	if 1 < uint32((aa+-1)&255) {
		goto bG
	}
	cb = float64(0)
	if base.F64_gt(ap, cb)|base.F64_lt(ap, cb) == 1 {
		goto ag
	}
e:
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = g
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kk = *(*int64)(unsafe.Add(a, uint32(l3)))
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kj
	Fn400(m, b+4960, et, b+672, b+656, b+640)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = kn
	ev = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	switch ev {
	case 0:
		goto bH
	default:
	case 7:
		goto bI
	}
bJ:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kt
	Fn1560(m, b+4960, b+624, 148128, b+608, 1383776, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
bK:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bO
	bQ = 6
bL:
	ak = bQ
	g = base.F64_add(g, float64(1))
	aV = 1
	goto a2
T:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iS
	dW = Fn3802(m, b+1360, b+1344)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != -1 {
		goto a5
	}
	goto U
w:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bI
	goto x
bw:
	if K&-129 != 67 {
		goto bM
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i4
	Fn1680(m, b+4960, b+1200, b+1184)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	goto y
ab:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bN
	}
	aW = 0
bO:
	u = aW
	goto bx
bN:
	aW = -1
	goto bO
ac:
	iV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iY
	Fn2472(m, b+4960, b+1168, b+1152)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i0
	goto y
by:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto x
bM:
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ja
	Fn2472(m, b+4960, b+1232, b+1216)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jc
	goto y
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 2
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	aZ = base.I32_trunc_sat_f64_u(k9)
	if aZ != 0 {
		goto bP
	}
	b9 = float64(0)
bQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = b9
	if aZ == 0 {
		bQ = ak
		goto bL
	}
	goto bB
bP:
	b9 = float64(1)
	goto bQ
bC:
	if F&-129 != 67 {
		goto bR
	}
	jE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jH
	Fn1680(m, b+4960, b+960, b+944)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jJ
	goto z
ad:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bS
	}
	a0 = 0
bT:
	v = a0
	goto bD
bS:
	a0 = -1
	goto bT
ae:
	jy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jB
	Fn2472(m, b+4960, b+928, b+912)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jD
	goto z
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(a1)
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bL
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jw
	Fn2158(m, b+4960, b+896, v)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	lc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	ao = lc
	am = jx
	goto af
bE:
	if B&4398046511104 == 0 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	lb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	ca = lb
	al = jv
bV:
	if base.I32_wrap_i64(al) != 0 {
		ao = ca
		am = al
		goto af
	}
	goto d
bU:
	ca = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	al = int64(uint64(B)>>43) & 255
	goto bV
bR:
	jK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jN
	Fn2472(m, b+4960, b+992, b+976)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jP
	goto z
ag:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j5
	Fn3808(m, b+2592, b+752, 146928, 1383560)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bM
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = j6
	if base.I32_wrap_i64(bM) != 7 {
		goto bW
	}
	ld = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.I32_trunc_sat_f64_u(ld) == 0 {
		goto e
	}
bW:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j8
	Fn3808(m, b+4960, b+736, 88760, 1383632)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	if eq != 7 {
		goto ah
	}
	le = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if base.I32_trunc_sat_f64_u(le) != 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = g
bX:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kg
	Fn2499(m, b+4960, b+704, b+688)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto e
bG:
	if aa&255 == 0 {
		goto e
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j3
	en = Fn3682(m, b+768)
	a = m.M
	if en == 0 {
		goto e
	}
	goto ag
ah:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ka
	Fn3808(m, b+2560, b+720, 88760, 1383704)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kc
	goto bX
bH:
	Fn3696(m, 42, 84208)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	lf = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.I32_trunc_sat_f64_u(lf) != 0 {
		goto bJ
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kp
	goto bK
ai:
	Fn3696(m, 42, 88960)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if bR == 0 {
		goto ai
	}
	if bR != 7 {
		goto bY
	}
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.I32_trunc_sat_f64_u(lh) == 0 {
		goto ai
	}
bY:
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[89]))
	a7 = Fn3676(m, ez, 6)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = a7 + eB
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(a8))) = eA + 537
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(a7)
	bS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bS
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ky
	Fn2492(m, b+4960, b+1312, b+1296)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto p
a6:
	if ab&255 == 0 {
		goto p
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kv
	ey = Fn3682(m, b+1328)
	a = m.M
	if ey == 0 {
		goto p
	}
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = g
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bU
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(bc)
	eE = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bU
	Fn385(m, b+4960, eE, b+1264, b+1248)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
a7:
	if ac&255 == 0 {
		goto b
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kA
	eD = Fn3682(m, b+1280)
	a = m.M
	if eD == 0 {
		goto b
	}
	goto W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = h
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bW
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(bg)
	eI = *(*int32)(unsafe.Add(a, uint32(d+bg)))
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	Fn385(m, b+4960, eI, b+528, b+512)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto b
aZ:
	if ad&255 == 0 {
		goto b
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kF
	eH = Fn3682(m, b+544)
	a = m.M
	if eH == 0 {
		goto b
	}
	goto o
	goto o
}
func Fn2024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
