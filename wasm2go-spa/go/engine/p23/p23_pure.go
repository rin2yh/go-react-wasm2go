package p23

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p22"
	"math"
	"unsafe"
)

func Fn63(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, dg, dh, aG, an, di, dj, aH, aI, dk, dl, dm, dn, do, ao, dp int64
	var dq, aJ, aK, dr, ds, dt, du, dv, ap, dw, dx, aL, aM, dy, dz, dA int64
	var dB, dC, aq, dD, dE, aN, aO, dF, dG, dH, dI, dJ, ar, dK, dL, aP int64
	var aQ, dM, dN, dO, dP, dQ, as, dR, dS, aR, aS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aT, aU, eW, eX int64
	var aV, eY, eZ, e0, e1, e2, aW, aX, e3, e4, e5, e6, e7, aY, e8, e9 int64
	var fa, fb, fc, fd, fe, aZ, a0, a1, a2, a3, ff, fg, fh, fi, fj, fk int64
	var fl, a4, a5, a6, a7, a8, fm, fn, fo, fp, fq, fr, fs, a9, ba, ft int64
	var fu, fv, fw, fx, bb, fy, fz, fA, bc, bd, fB, fC, fD, fE, fF, fG int64
	var fH, fI, be, bf, fJ, fK, bg, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, bh int64
	var bi, f9, ga, bj, gb, gc, gd, ge, gf, gg, gh, bk, bl, gi, gj, gk int64
	var gl, bm, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var gR, gS, gT, gU, gV, gW, gX, gY, bn, gZ, bo, bp, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, bq, hg, hh, hi int64
	var hj, hk, hl, hm, hn, br, bs, ho, hp, hq, hr, hs, ht, hu, hv, hw int64
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, bt, bu, hI, hJ, hK int64
	var hL, hM, bv, hN, hO, hP, hQ, hR, hS, hT, at, au, bw, bx, by, hU int64
	var hV, hW, hX, hY, bz, bA, hZ, h0, h1, h2, bB, bC, h3, h4, h5, h6 int64
	var bD, bE, h7, h8, h9, ia, bF, ib, bG, bH, ic, id, bI, ie, ig, ih int64
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw int64
	var ix, b, iy, ab, q, iz, iA, O, r, iB, d, bJ, bK, iC, ac, P int32
	var s, iD, e, bL, bM, iE, ad, Q, t, iF, f, bN, bO, iG, ae, R int32
	var u, iH, g, bP, bQ, iI, af, S, v, iJ, h, bR, bS, iK, ag, T int32
	var w, iL, i, bT, bU, iM, ah, iN, bV, iO, iP, iQ, iR, iS, iT, iU int32
	var j, iV, iW, iX, iY, iZ, bW, i0, bX, bY, i1, i2, i3, i4, bZ, i5 int32
	var b0, b1, i6, i7, i8, i9, ja, jb, jc, jd, je, U, x, jf, k, b2 int32
	var b3, jg, ai, jh, ji, jj, b4, b5, b6, jk, jl, jm, V, y, jn, l int32
	var b7, b8, jo, aj, jp, W, z, jq, n, b9, ca, jr, ak, js, jt, ju int32
	var jv, cb, cc, cd, jw, jx, jy, jz, jA, jB, ce, cf, cg, jC, ch, ci int32
	var cj, jD, jE, jF, X, A, jG, o, ck, cl, jH, al, jI, jJ, jK, jL int32
	var jM, cm, cn, co, jN, jO, jP, jQ, jR, cp, cq, cr, cs, jS, jT, ct int32
	var cu, cv, jU, cw, cx, cy, jV, jW, jX, cz, cA, cB, jY, cC, cD, cE int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, cF, cG, cH, ka, kb int32
	var Y, B, kc, p, cI, cJ, kd, Z, ke, kf, kg, kh, ki, cK, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr int32
	var aa, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG float64
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, C float64
	var cL, av, cM, kW, kX, kY, kZ, k0, k1, k2, k3, D, cN, aw, cO, cP float64
	var cQ, E, cR, ax, cS, F, cT, ay, cU, k4, k5, k6, k7, G, cV, az float64
	var cW, H, cX, aA, cY, I, cZ, aB, c0, J, c1, aC, c2, am, c3, K float64
	var c4, aD, c5, L, c6, aE, c7, c8, c9, da, N, db, aF, dc, k8, k9 float64
	var la, lb, dd, lc, de, df float64
	_, _ = iz, iA
	c = 0
	ix = m.G0
	b = ix - 2624
	m.G0 = b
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
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dh
	Fn2612(m, b+2608, b+2064, 87784, 1405376)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if aG != 1 {
		goto z
	}
	if base.F64_eq(aa, float64(3)) != 0 {
		goto t
	}
	if base.F64_eq(aa, float64(27)) != 0 {
		goto d
	}
	if base.F64_eq(aa, float64(5)) != 0 {
		goto d
	}
	if base.F64_ne(aa, float64(4)) != 0 {
		goto e
	}
A:
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ik
	Fn2612(m, b+2576, b+256, 87856, 1406600)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = im
	Fn2612(m, b+2560, b+240, 72688, 1406672)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iq
	Fn97(m, b+2368, l1, b+224, b+208)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
b:
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iw
	Fn124(m, l0, l1, b+32, b+16, b)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
c:
	m.G0 = b + 2624
	return
a:
	return
B:
	Fn2501(m, 42, 67560)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2501(m, 42, 67560)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hT
	Fn2612(m, b+2368, b+720, 87936, 1421576)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = au
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bw
	bx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	Y = b + 704
	B = b + 688
	kc = m.G0
	p = kc - 32
	m.G0 = p
	by = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if by != 1 {
		goto D
	}
	hU = *(*int64)(unsafe.Add(a, uint32(B)+8))
	k8 = *(*float64)(unsafe.Add(a, uint32(Y)))
	k9 = *(*float64)(unsafe.Add(a, uint32(B)))
	Z = base.B2i32(hU == 1) & base.F64_eq(k8, k9)
f:
	m.G0 = p + 32
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	if Z != 0 {
		goto E
	}
	dd = float64(1)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = dd
	if Z != 0 {
		goto G
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if ke == 0 {
		goto B
	}
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bz
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bA
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	Fn1531(m, b+2368, b+672, 109416, b+656, 1421648, 1)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = h2
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bB
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h4
	Fn1531(m, b+2368, b+640, 109432, b+624, 1421720, 1)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h6
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bD
	bE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h8
	Fn1531(m, b+2544, b+608, 88976, b+592, 1421792, 1)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ia
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(l1)
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = ki + l1
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(cK)+2672)))
	lc = *(*float64)(unsafe.Add(a, uint32(cK)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ib
	Fn2612(m, b+2368, b+576, 69792, 1421864)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bH
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	Fn56(m, b+2368, l1, b+560, b+544)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(bI+-1) {
		goto H
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	if bm == 0 {
		goto C
	}
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bt
	bu = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bu
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	Fn1139(m, b+2480, b+800, b+784, -1554927784)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if hK == 1 {
		cF = b + 2480
		goto I
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hM
	Fn1001(m, b+2224, b+768)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	cF = b + 2224
I:
	N = *(*float64)(unsafe.Add(a, uint32(cF)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	cH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
K:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_s(cH | 128)
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	Fn1531(m, b+2368, b+752, 32800, b+736, 1421504, 1)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hR
	goto u
L:
	Fn2501(m, 42, 67560)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2501(m, 42, 67560)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 67560)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	j1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j1 == 0 {
		goto L
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bs
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ho
	Fn1531(m, b+2368, b+480, 88040, b+464, 1421936, 1)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hz
	Fn2612(m, b+2528, b+448, 87904, 1424096)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l4)))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hF
	Fn125(m, l0, l1, b+432, b+416, b+400, b+384)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto c
P:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bm != 9 {
		goto Q
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gn
	Fn1099(m, b+2368, b+1152)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gq
R:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if gv == 1 {
		cm = b + 2592
		goto S
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gx
	Fn1001(m, b+2368, b+1136)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cm = b + 2368
S:
	G = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
U:
	if co&128 == 0 {
		goto V
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gD
	Fn61(m, l0, l1, b+1120, b+1104, b+1088)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto c
W:
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fe
	Fn2612(m, b+2592, b+1712, 87936, 1407176)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aZ
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a1
	V = b + 1696
	y = b + 1680
	jn = m.G0
	l = jn - 32
	m.G0 = l
	a3 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if a3 != 1 {
		goto X
	}
	ff = *(*int64)(unsafe.Add(a, uint32(y)+8))
	kW = *(*float64)(unsafe.Add(a, uint32(V)))
	kX = *(*float64)(unsafe.Add(a, uint32(y)))
	aj = base.B2i32(ff == 1) & base.F64_eq(kW, kX)
i:
	m.G0 = l + 32
	if aj != 0 {
		goto Y
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fl
	Fn2612(m, b+2368, b+1648, 94056, 1407248)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = a6
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a4
	W = b + 1632
	z = b + 1616
	jq = m.G0
	n = jq - 32
	m.G0 = n
	a8 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if a8 != 1 {
		goto Z
	}
	fm = *(*int64)(unsafe.Add(a, uint32(z)+8))
	k0 = *(*float64)(unsafe.Add(a, uint32(W)))
	k1 = *(*float64)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(fm == 1) & base.F64_eq(k0, k1)
j:
	m.G0 = n + 32
	if ak != 0 {
		goto aa
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fs
	Fn111(m, b+2368, l1, b+1296)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jt == 0 {
		goto M
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a9
	ba = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ba
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a9
	Fn1139(m, b+2480, b+1280, b+1264, -1554927784)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if fv == 1 {
		cb = b + 2480
		goto ab
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fx
	Fn1001(m, b+2368, b+1248)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	cb = b + 2368
ab:
	D = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
ad:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_s(cd | 128)
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bb
	Fn1531(m, b+2576, b+1232, 32800, b+1216, 1407608, 1)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ae:
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eV
	Fn2612(m, b+2592, b+1888, 87936, 1406960)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aT
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eX
	U = b + 1872
	x = b + 1856
	jf = m.G0
	k = jf - 32
	m.G0 = k
	aV = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aV != 1 {
		goto af
	}
	eY = *(*int64)(unsafe.Add(a, uint32(x)+8))
	kS = *(*float64)(unsafe.Add(a, uint32(U)))
	kT = *(*float64)(unsafe.Add(a, uint32(x)))
	ai = base.B2i32(eY == 1) & base.F64_eq(kS, kT)
k:
	m.G0 = k + 32
	if ai != 0 {
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jh == 0 {
		goto N
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aW
	aX = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aX
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aW
	Fn1139(m, b+2480, b+1840, b+1824, -1554927784)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if e5 == 1 {
		b4 = b + 2480
		goto ag
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e7
	Fn1001(m, b+2368, b+1808)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	b4 = b + 2368
ag:
	C = *(*float64)(unsafe.Add(a, uint32(b4)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
ai:
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_s(b6 | 128)
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aY
	Fn1531(m, b+2576, b+1792, 32800, b+1776, 1407032, 1)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fc
	Fn112(m, b+2368, l1, b+1760)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aj:
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eH
	Fn2612(m, b+2576, b+2016, 68448, 1406744)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eL
	Fn2612(m, b+2544, b+2000, 87976, 1406816)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eN
	Fn2612(m, b+2528, b+1984, 4392, 1406888)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eT
	Fn52(m, b+2368, l1, b+1968, b+1952, b+1936)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto b
d:
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eD
	Fn98(m, b+2368, l1, b+192)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto b
t:
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	Fn2612(m, b+2576, b+176, 87856, 1405808)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eg
	Fn2612(m, b+2560, b+160, 72688, 1405880)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ek
	Fn97(m, b+2368, l1, b+144, b+128)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(l1)
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = em
	iU = *(*int32)(unsafe.Add(a, _consts[0]))
	j = iU + l1
	en = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2416)))
	kR = *(*float64)(unsafe.Add(a, uint32(j)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ep
	Fn2612(m, b+2544, b+112, 87936, 1406096)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = er
	Fn2612(m, b+2528, b+96, 69344, 1406168)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ex
	Fn52(m, b+2368, l1, b+80, b+64, b+48)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+2016)) = uint8(iY)
	*(*int64)(unsafe.Add(a, uint32(j)+2008)) = 0
	iZ = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	if bW == iZ {
		goto v
	}
	if uint32(l1) < uint32(bW) {
		goto ak
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = int32(uint32(l1) >> 5)
	bY = i0 + bX&134217472 + bX&224
	ey = *(*int64)(unsafe.Add(a, uint32(bY)))
	ez = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	if ey&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ez^-1) == 0 {
		goto v
	}
ak:
	i1 = *(*int32)(unsafe.Add(a, _consts[3]))
	i2 = 1
	*(*uint8)(unsafe.Add(a, uint32(i1+int32(uint32(l1)>>9)))) = uint8(i2)
v:
	i3 = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+2064)) = uint8(i3)
	*(*int64)(unsafe.Add(a, uint32(j)+2056)) = 0
	i4 = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if bZ == i4 {
		goto w
	}
	if uint32(l1) < uint32(bZ) {
		goto al
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = int32(uint32(l1) >> 5)
	b1 = i5 + b0&134217472 + b0&224
	eA = *(*int64)(unsafe.Add(a, uint32(b1)))
	eB = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	if eA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eB^-1) == 0 {
		goto w
	}
al:
	i6 = *(*int32)(unsafe.Add(a, _consts[3]))
	i7 = 1
	*(*uint8)(unsafe.Add(a, uint32(i6+int32(uint32(l1)>>9)))) = uint8(i7)
w:
	i8 = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+2048)) = uint8(i8)
	*(*int64)(unsafe.Add(a, uint32(j)+2040)) = 0
	goto b
e:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = an
	di = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dj
	aH = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = an
	O = b + 2048
	r = b + 2032
	iB = m.G0
	d = iB - 32
	m.G0 = d
	aI = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if aI != an {
		goto am
	}
	dk = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ks = *(*float64)(unsafe.Add(a, uint32(O)))
	kt = *(*float64)(unsafe.Add(a, uint32(r)))
	ac = base.B2i32(dk == 1) & base.F64_eq(ks, kt)
l:
	m.G0 = d + 32
	if ac != 0 {
		goto aj
	}
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ao
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dq
	aJ = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ao
	P = b + 1920
	s = b + 1904
	iD = m.G0
	e = iD - 32
	m.G0 = e
	aK = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if aK != ao {
		goto an
	}
	dr = *(*int64)(unsafe.Add(a, uint32(s)+8))
	kw = *(*float64)(unsafe.Add(a, uint32(P)))
	kx = *(*float64)(unsafe.Add(a, uint32(s)))
	ad = base.B2i32(dr == 1) & base.F64_eq(kw, kx)
m:
	m.G0 = e + 32
	if ad != 0 {
		goto ae
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ap
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dx
	aL = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ap
	Q = b + 1744
	t = b + 1728
	iF = m.G0
	f = iF - 32
	m.G0 = f
	aM = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if aM != ap {
		goto ao
	}
	dy = *(*int64)(unsafe.Add(a, uint32(t)+8))
	kA = *(*float64)(unsafe.Add(a, uint32(Q)))
	kB = *(*float64)(unsafe.Add(a, uint32(t)))
	ae = base.B2i32(dy == 1) & base.F64_eq(kA, kB)
n:
	m.G0 = f + 32
	if ae != 0 {
		goto W
	}
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aq
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dE
	aN = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aq
	R = b + 1200
	u = b + 1184
	iH = m.G0
	g = iH - 32
	m.G0 = g
	aO = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if aO != aq {
		goto ap
	}
	dF = *(*int64)(unsafe.Add(a, uint32(u)+8))
	kE = *(*float64)(unsafe.Add(a, uint32(R)))
	kF = *(*float64)(unsafe.Add(a, uint32(u)))
	af = base.B2i32(dF == 1) & base.F64_eq(kE, kF)
o:
	m.G0 = g + 32
	if af != 0 {
		goto P
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ar
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	aP = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	S = b + 512
	v = b + 496
	iJ = m.G0
	h = iJ - 32
	m.G0 = h
	aQ = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if aQ != ar {
		goto aq
	}
	dM = *(*int64)(unsafe.Add(a, uint32(v)+8))
	kI = *(*float64)(unsafe.Add(a, uint32(S)))
	kJ = *(*float64)(unsafe.Add(a, uint32(v)))
	ag = base.B2i32(dM == 1) & base.F64_eq(kI, kJ)
p:
	m.G0 = h + 32
	if ag != 0 {
		goto O
	}
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = as
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dS
	aR = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	T = b + 368
	w = b + 352
	iL = m.G0
	i = iL - 32
	m.G0 = i
	aS = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if aS != as {
		goto ar
	}
	dT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	kM = *(*float64)(unsafe.Add(a, uint32(T)))
	kN = *(*float64)(unsafe.Add(a, uint32(w)))
	ah = base.B2i32(dT == 1) & base.F64_eq(kM, kN)
q:
	m.G0 = i + 32
	if ah == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dZ
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(l1)
	iN = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = iN + l1
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(bV)+2416)))
	kQ = *(*float64)(unsafe.Add(a, uint32(bV)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d2
	Fn2612(m, b+2544, b+336, 87936, 1424168)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d4
	Fn2612(m, b+2528, b+320, 69344, 1424240)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ea
	Fn52(m, b+2368, l1, b+304, b+288, b+272)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto b
z:
	ab = base.I32_trunc_sat_f64_u(aa)
	q = base.I32_wrap_i64(aG)
	iz = base.B2i32(q != 1)
	if q != 1 {
		goto as
	}
	if ab == 3 {
		goto t
	}
as:
	if q != 1 {
		goto at
	}
	if ab == 27 {
		goto d
	}
at:
	iA = base.B2i32(q != 1)
	if q != 1 {
		goto au
	}
	if ab == 5 {
		goto d
	}
au:
	if q != 1 {
		goto e
	}
	if ab == 4 {
		goto A
	}
	goto e
am:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bK = base.I32_wrap_i64(aI)
	if bK&-129 != 67 {
		goto av
	}
	if bJ&-129 == 67 {
		dl = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(d))) = dn
		do = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = do
		iC = Fn2594(m, d+16, d)
		a = m.M
		ac = iC
		goto l
	}
av:
	if bK != bJ {
		ac = 0
		goto l
	}
	ku = *(*float64)(unsafe.Add(a, uint32(O)))
	kv = *(*float64)(unsafe.Add(a, uint32(r)))
	ac = base.B2i32(base.I32_trunc_sat_f64_u(ku) == base.I32_trunc_sat_f64_u(kv))
	goto l
an:
	bL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bM = base.I32_wrap_i64(aK)
	if bM&-129 != 67 {
		goto aw
	}
	if bL&-129 == 67 {
		ds = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(e))) = du
		dv = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = dv
		iE = Fn2594(m, e+16, e)
		a = m.M
		ad = iE
		goto m
	}
aw:
	if bM != bL {
		ad = 0
		goto m
	}
	ky = *(*float64)(unsafe.Add(a, uint32(P)))
	kz = *(*float64)(unsafe.Add(a, uint32(s)))
	ad = base.B2i32(base.I32_trunc_sat_f64_u(ky) == base.I32_trunc_sat_f64_u(kz))
	goto m
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = base.I32_wrap_i64(aM)
	if bO&-129 != 67 {
		goto ax
	}
	if bN&-129 == 67 {
		dz = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(f))) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dC
		iG = Fn2594(m, f+16, f)
		a = m.M
		ae = iG
		goto n
	}
ax:
	if bO != bN {
		ae = 0
		goto n
	}
	kC = *(*float64)(unsafe.Add(a, uint32(Q)))
	kD = *(*float64)(unsafe.Add(a, uint32(t)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(kC) == base.I32_trunc_sat_f64_u(kD))
	goto n
ap:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = base.I32_wrap_i64(aO)
	if bQ&-129 != 67 {
		goto ay
	}
	if bP&-129 == 67 {
		dG = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dG
		dH = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dH
		dI = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(g))) = dI
		dJ = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dJ
		iI = Fn2594(m, g+16, g)
		a = m.M
		af = iI
		goto o
	}
ay:
	if bQ != bP {
		af = 0
		goto o
	}
	kG = *(*float64)(unsafe.Add(a, uint32(R)))
	kH = *(*float64)(unsafe.Add(a, uint32(u)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(kG) == base.I32_trunc_sat_f64_u(kH))
	goto o
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = base.I32_wrap_i64(aQ)
	if bS&-129 != 67 {
		goto az
	}
	if bR&-129 == 67 {
		dN = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = dN
		dO = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(h))) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = dQ
		iK = Fn2594(m, h+16, h)
		a = m.M
		ag = iK
		goto p
	}
az:
	if bS != bR {
		ag = 0
		goto p
	}
	kK = *(*float64)(unsafe.Add(a, uint32(S)))
	kL = *(*float64)(unsafe.Add(a, uint32(v)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(kK) == base.I32_trunc_sat_f64_u(kL))
	goto p
ar:
	bT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bU = base.I32_wrap_i64(aS)
	if bU&-129 != 67 {
		goto aA
	}
	if bT&-129 == 67 {
		dU = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(i))) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = dX
		iM = Fn2594(m, i+16, i)
		a = m.M
		ah = iM
		goto q
	}
aA:
	if bU != bT {
		ah = 0
		goto q
	}
	kO = *(*float64)(unsafe.Add(a, uint32(T)))
	kP = *(*float64)(unsafe.Add(a, uint32(w)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(kO) == base.I32_trunc_sat_f64_u(kP))
	goto q
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = base.I32_wrap_i64(aV)
	if b3&-129 != 67 {
		goto aB
	}
	if b2&-129 == 67 {
		eZ = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = eZ
		e0 = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(k))) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = e2
		jg = Fn2594(m, k+16, k)
		a = m.M
		ai = jg
		goto k
	}
aB:
	if b3 != b2 {
		ai = 0
		goto k
	}
	kU = *(*float64)(unsafe.Add(a, uint32(U)))
	kV = *(*float64)(unsafe.Add(a, uint32(x)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(kU) == base.I32_trunc_sat_f64_u(kV))
	goto k
ah:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		b5 = 0
		goto aC
	}
	cL = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), cL)), C)
	if base.F64_lt(av, float64(0)) != 0 {
		goto aD
	}
	cM = av
aE:
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cM))
aC:
	b6 = b5
	goto ai
aD:
	cM = base.F64_add(av, cL)
	goto aE
Y:
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gl
	Fn111(m, b+2368, l1, b+1664)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto b
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b8 = base.I32_wrap_i64(a3)
	if b8&-129 != 67 {
		goto aF
	}
	if b7&-129 == 67 {
		fg = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l))) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = fj
		jo = Fn2594(m, l+16, l)
		a = m.M
		aj = jo
		goto i
	}
aF:
	if b8 != b7 {
		aj = 0
		goto i
	}
	kY = *(*float64)(unsafe.Add(a, uint32(V)))
	kZ = *(*float64)(unsafe.Add(a, uint32(y)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(kY) == base.I32_trunc_sat_f64_u(kZ))
	goto i
aa:
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bd
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bd
	Fn101(m, b+2512, l1, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fI
	Fn2612(m, b+2368, b+1536, 87840, 1407680)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = be
	Fn2612(m, b+2576, b+1520, 88024, 1407752)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fK
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(bg+-1) {
		goto aG
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		goto r
	}
x:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fY
	Fn37(m, l0, l1, b+1456, b+1440, b+1424)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto c
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ca = base.I32_wrap_i64(a8)
	if ca&-129 != 67 {
		goto aH
	}
	if b9&-129 == 67 {
		fn = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = fn
		fo = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = fo
		fp = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(n))) = fp
		fq = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = fq
		jr = Fn2594(m, n+16, n)
		a = m.M
		ak = jr
		goto j
	}
aH:
	if ca != b9 {
		ak = 0
		goto j
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(W)))
	k3 = *(*float64)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(base.I32_trunc_sat_f64_u(k2) == base.I32_trunc_sat_f64_u(k3))
	goto j
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		cc = 0
		goto aI
	}
	cN = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), cN)), D)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto aJ
	}
	cO = aw
aK:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
aI:
	cd = cc
	goto ad
aJ:
	cO = base.F64_add(aw, cN)
	goto aK
aL:
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f0
	Fn111(m, b+2368, l1, b+1408)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f6
	Fn124(m, b+2368, l1, b+1392, b+1376, b+1360)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f8
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bh
	bi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bh
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ga
	X = b + 1344
	A = b + 1328
	jG = m.G0
	o = jG - 32
	m.G0 = o
	bj = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if bj != 1 {
		goto aM
	}
	gb = *(*int64)(unsafe.Add(a, uint32(A)+8))
	k4 = *(*float64)(unsafe.Add(a, uint32(X)))
	k5 = *(*float64)(unsafe.Add(a, uint32(A)))
	al = base.B2i32(gb == 1) & base.F64_eq(k4, k5)
s:
	m.G0 = o + 32
	if al != 0 {
		goto aN
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gh
	Fn2612(m, b+2368, b+1312, 87808, 1416608)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bk
aO:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto c
r:
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if fN == 1 {
		ce = l4
		goto aP
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fP
	Fn1001(m, b+2368, b+1488)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	ce = b + 2368
aP:
	E = *(*float64)(unsafe.Add(a, uint32(ce)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
aR:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if fQ == 1 {
		ch = b + 2496
		goto aS
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fS
	Fn1001(m, b+2224, b+1472)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	ch = b + 2224
aS:
	F = *(*float64)(unsafe.Add(a, uint32(ch)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
aU:
	if cj&cg == 0 {
		goto aL
	}
	goto x
aG:
	if bg == 0 {
		goto r
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fM
	jA = Fn2487(m, b+1504)
	a = m.M
	if jA != 0 {
		goto x
	}
	goto r
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		cf = 0
		goto aV
	}
	cR = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), cR)), E)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto aW
	}
	cS = ax
aX:
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cS))
aV:
	cg = cf
	goto aR
aW:
	cS = base.F64_add(ax, cR)
	goto aX
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		ci = 0
		goto aY
	}
	cT = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), cT)), F)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto aZ
	}
	cU = ay
a0:
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
aY:
	cj = ci
	goto aU
aZ:
	cU = base.F64_add(ay, cT)
	goto a0
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	goto aO
aM:
	ck = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cl = base.I32_wrap_i64(bj)
	if cl&-129 != 67 {
		goto a1
	}
	if ck&-129 == 67 {
		gc = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = gc
		gd = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = gd
		ge = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(o))) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = gf
		jH = Fn2594(m, o+16, o)
		a = m.M
		al = jH
		goto s
	}
a1:
	if cl != ck {
		al = 0
		goto s
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(X)))
	k7 = *(*float64)(unsafe.Add(a, uint32(A)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(k6) == base.I32_trunc_sat_f64_u(k7))
	goto s
Q:
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gs
	Fn2612(m, b+2368, b+1168, 32800, 1416680)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gu
	goto R
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		cn = 0
		goto a2
	}
	cV = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), cV)), G)
	if base.F64_lt(az, float64(0)) != 0 {
		goto a3
	}
	cW = az
a4:
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cW))
a2:
	co = cn
	goto U
a3:
	cW = base.F64_add(az, cV)
	goto a4
V:
	jO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jO != 9 {
		goto a5
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gF
	Fn1099(m, b+2368, b+1056)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gH
a6:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if gM == 1 {
		cp = b + 2592
		goto a7
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gO
	Fn1001(m, b+2368, b+1040)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	cp = b + 2368
a7:
	H = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	cs = int32(uint32(cr)>>7) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(cs)
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gS
	Fn2612(m, b+2576, b+1024, 88024, 1421360)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if gT == 1 {
		ct = b + 2592
		goto ba
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gV
	Fn1001(m, b+2368, b+1008)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	ct = b + 2368
ba:
	I = *(*float64)(unsafe.Add(a, uint32(ct)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	cv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
bc:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if gW == 1 {
		cw = b + 2576
		goto bd
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gY
	Fn1001(m, b+2224, b+992)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	cw = b + 2224
bd:
	J = *(*float64)(unsafe.Add(a, uint32(cw)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto be
	}
	cy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
bf:
	bn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bn
	if cy&cv != 0 {
		goto bg
	}
	am = float64(0)
bh:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = am
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gZ
	c3 = float64(0)
	if base.F64_gt(am, c3)|base.F64_lt(am, c3) != 0 {
		goto bi
	}
	bo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bo
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bp
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bp
	Fn101(m, b+2368, l1, b+976, b+960, b+944, b+928)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g9
	Fn2612(m, b+2560, b+912, 88024, 1421432)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if ha == 1 {
		cz = b + 2576
		goto bj
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hc
	Fn1001(m, b+2368, b+896)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	cz = b + 2368
bj:
	K = *(*float64)(unsafe.Add(a, uint32(cz)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	cB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
bl:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if hd == 1 {
		cC = b + 2560
		goto bm
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hf
	Fn1001(m, b+2224, b+880)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	cC = b + 2224
bm:
	L = *(*float64)(unsafe.Add(a, uint32(cC)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	cE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	if cE&cB != 0 {
		goto bp
	}
	c8 = float64(0)
bq:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = c8
bi:
	if cs == 0 {
		goto u
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(bq+-1) {
		goto br
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto y
	}
	goto h
a5:
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gJ
	Fn2612(m, b+2368, b+1072, 32800, 1421288)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gL
	goto a6
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		cq = 0
		goto bs
	}
	cX = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), cX)), H)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto bt
	}
	cY = aA
bu:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cY))
bs:
	cr = cq
	goto a9
bt:
	cY = base.F64_add(aA, cX)
	goto bu
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		cu = 0
		goto bv
	}
	cZ = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), cZ)), I)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bw
	}
	c0 = aB
bx:
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
bv:
	cv = cu
	goto bc
bw:
	c0 = base.F64_add(aB, cZ)
	goto bx
be:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		cx = 0
		goto by
	}
	c1 = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), c1)), J)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bz
	}
	c2 = aC
bA:
	cx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c2))
by:
	cy = cx
	goto bf
bz:
	c2 = base.F64_add(aC, c1)
	goto bA
bg:
	am = float64(1)
	goto bh
bk:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		cA = 0
		goto bB
	}
	c4 = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), c4)), K)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto bC
	}
	c5 = aD
bD:
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c5))
bB:
	cB = cA
	goto bl
bC:
	c5 = base.F64_add(aD, c4)
	goto bD
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		cD = 0
		goto bE
	}
	c6 = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), c6)), L)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bF
	}
	c7 = aE
bG:
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c7))
bE:
	cE = cD
	goto bo
bF:
	c7 = base.F64_add(aE, c6)
	goto bG
bp:
	c8 = float64(1)
	goto bq
y:
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hn
	Fn61(m, l0, l1, b+848, b+832, b+816)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	goto c
br:
	if bq == 0 {
		goto h
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hh
	jZ = Fn2487(m, b+864)
	a = m.M
	if jZ == 0 {
		goto h
	}
	goto y
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		cG = 0
		goto bH
	}
	db = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), db)), N)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto bI
	}
	dc = aF
bJ:
	cG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
bH:
	cH = cG
	goto K
bI:
	dc = base.F64_add(aF, db)
	goto bJ
D:
	cI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cJ = base.I32_wrap_i64(by)
	if cJ&-129 != 67 {
		goto bK
	}
	if cI&-129 == 67 {
		hV = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = hV
		hW = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = hW
		hX = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(p))) = hX
		hY = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = hY
		kd = Fn2594(m, p+16, p)
		a = m.M
		Z = kd
		goto f
	}
bK:
	if cJ != cI {
		Z = 0
		goto f
	}
	la = *(*float64)(unsafe.Add(a, uint32(Y)))
	lb = *(*float64)(unsafe.Add(a, uint32(B)))
	Z = base.B2i32(base.I32_trunc_sat_f64_u(la) == base.I32_trunc_sat_f64_u(lb))
	goto f
E:
	dd = float64(0)
	goto F
H:
	if bI == 0 {
		goto g
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ig
	kl = Fn2487(m, b+528)
	a = m.M
	if kl != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, bD, bE, bF, bG, bH, bI, u, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, K, bT, bU, ah, bV, bW, bX, ai, bY, aj, bZ, b0, ak, b1 int64
	var b2, al, am, b3, b4, b5, b6, an, b7, ao, b8, b9, ca, cb, cc, cd int64
	var h, ap, aq, ce, cf, cg, ch, ci, cj, ar, ck, cl, cm, cn, as, co int64
	var cp, at, cq, cr, au, av, aw, cs, ct, cu, cv, cw, cx, cy, ax, ay int64
	var az, cz, cA, cB, cC, cD, cE, cF, aA, aB, cG, cH, cI, cJ, L, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, N, i, cY int64
	var O, aC, cZ, c0, P, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, aD, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, g, aE, dJ, dK, dL, aF, j, dM, dN, dO, dP, dQ, dR, aG int64
	var aH, dS, aI, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, aJ, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, en, aK, aL, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, aM, aN, eA, eB, eC, eD, aO, aP, eE, eF, aQ, eG, eH, aR, eI int64
	var eJ, aS, eK, eL, aT, d, eM, eN, eO, eP int64
	var eQ, b, v, e, w, aU, eR, aV, aW, Q, x, eS, eT, eU, eV, y int32
	var eW, eX, z, aX, aY, aZ, eY, eZ, e0, R, e1, a0, e2, S, e3, e4 int32
	var a1, p, a2, A, e5, e6, e7, e8, e9, fa, B, fb, fc, fd, fe, ff int32
	var fg, fh, a3, a4, T, U, fi, V, a5, q, C, W, X, fj, fk, fl int32
	var a6, a7, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, a8, a9 int32
	var fy, fz, fA, ba, fB, fC, bb, k, fD, fE, fF, bc, fG, fH, fI, fJ int32
	var bd, fK, be, D, fL, fM, fN, fO, bf, bg, E, fP, fQ, fR, fS, F int32
	var fT, G, bh, fU, fV, bi, l, fW, fX, fY, bj, fZ, f0, bk, f1, bl int32
	var H, f2, f3, f4, f5, f6, f7, f8, f9, Y, Z, aa, ga, gb, gc, gd int32
	var ge, ab, gf, gg, gh, gi int32
	var ac, gj, gk, gl, bm, gm, gn, gp, gq, bn, bo, gr, bp, bq, gs, gt float64
	var ad, br, bs, bt, n, bu, bv, I, bw, r, bx, gu, by, ae, af, bz float64
	var s, t, gv, bA, gw, ag, gx, gy, J, f, o, gz, gA, gB, bB, bC float64
	var gC, gD float64
	_, _ = e7, fe
	c = 0
	eQ = m.G0
	b = eQ - 2000
	m.G0 = b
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
	ac = *(*float64)(unsafe.Add(a, uint32(l4)))
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	v = base.I32_wrap_i64(bD)
	switch v {
	case 0:
		goto I
	default:
	case 7:
		goto J
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	w = e + l1
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(w)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bE
	gj = *(*float64)(unsafe.Add(a, uint32(w)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = gj
	aU = b + 1936
	eR = 2
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[5]))))
	Q = aV * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(eS) <= uint32(x) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = x + aW
	eT = *(*int32)(unsafe.Add(a, _consts[8]))
	eU = 7
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(x)>>4)))) = uint8(eU)
	y = x
L:
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_convert_i32_u(y)
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[0]))
	z = eX + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(eR)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eW)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	aX = y + 16
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto M
	}
	aZ = aY
N:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aZ
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bI
	Fn2612(m, b+1888, b+1248, 67544, 1081664)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = u
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bO
	Fn1689(m, b+1904, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bQ
	Fn2612(m, b+1968, b+1168, 68296, 1081736)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bS
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if K == 0 {
		goto e
	}
	gk = *(*float64)(unsafe.Add(a, uint32(l5)))
	R = base.I32_trunc_sat_f64_u(gk)
	if K != 7 {
		goto O
	}
	if R == 0 {
		goto e
	}
O:
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bU
	Fn2612(m, b+1984, b+1152, 68296, 1081808)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bV
	if base.I32_wrap_i64(ah) == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4607182418800017408
Q:
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bX
	Fn2612(m, b+1984, b+1136, 68296, 1081880)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ai
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bY
	S = base.I32_wrap_i64(ai)
	if S < 6 {
		goto f
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gm) == 0) != 0 {
		goto f
	}
	if S|128 == 195 {
		goto f
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b0
	ak = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	Fn1127(m, b+1920, b+1120, b+1104)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
R:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b4
	Fn1168(m, b+1872, b+1088, b+1072)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b6
S:
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = an
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b7
	a1 = 0
	ao = an & 4294967295
	if ao != 7 {
		B = a1
		goto g
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	p = base.I32_trunc_sat_f64_u(gn)
	a2 = e + p
	A = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+6)))
	if A == 0 {
		B = p
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b9
	e5 = Fn1158(m, b+1056)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		B = p
		goto g
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = *(*int32)(unsafe.Add(a, _consts[9]))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e8+e9+A*24)+22)))
	if fa == 0 {
		goto T
	}
	B = p
g:
	ca = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cb
	Fn1005(m, b+1984, b+1040)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cd
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	fc = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(gp))))
	a3 = B
	a4 = a1
	T = fc
	U = 65536
U:
	fi = *(*int32)(unsafe.Add(a, _consts[10]))
	if T == 0 {
		goto e
	}
	V = e + R
	a5 = base.I32_wrap_i64(K)
	q = a4 + e + 4
	C = 0
	W = e
V:
	if U != 65536 {
		goto W
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	X = e + base.I32_trunc_sat_f64_u(gq)
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(fj) <= uint32(C) {
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(fk) <= uint32(C) {
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h = *(*int64)(unsafe.Add(a, uint32(W+fl)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = h
i:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cf
Y:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(e+a3)+6)))
	if U == fo {
		goto c
	}
	if ao != 7 {
		goto Z
	}
	fp = *(*int32)(unsafe.Add(a, _consts[10]))
	if fp == fi {
		goto c
	}
Z:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cj
	Fn1523(m, b+1568, b+1024, b+1008)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(ar+-1) {
		goto aa
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto c
	}
b:
	bf = C + 1
	if T != bf {
		q = q + 12
		C = bf
		W = W + 8
		goto V
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	gy = *(*float64)(unsafe.Add(a, uint32(l7)))
	bg = base.I32_trunc_sat_f64_u(gy)
	E = e + bg
	fP = *(*int32)(unsafe.Add(a, uint32(E)))
	J = base.F64_add(base.F64_convert_i32_u(fP), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = J
	if base.F64_ne(J, float64(1)) != 0 {
		goto ab
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if fQ == 0 {
		goto ac
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dE
	Fn1531(m, b+1984, b+112, 69488, b+96, 1082096, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dG
r:
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = en
	Fn2612(m, b+1984, b+80, 68448, 1082240)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = er
	Fn341(m, b+1952, l1, b+64, b+48, b+32)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f9 == 0 {
		goto ad
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	Y = b + 16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z < 6 {
		goto s
	}
	if Z&2147483519 == 67 {
		goto s
	}
	gC = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(Z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gC) != 0) != 0 {
		aa = Y
		goto ae
	}
s:
	aa = b
ae:
	ew = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ex
af:
	m.G0 = b + 2000
	return
t:
	if v < 6 {
		goto j
	}
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ac) == 0) != 0 {
		goto j
	}
	if v|128 == 195 {
		goto j
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aM
	aN = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aN
	eA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aM
	Fn1127(m, b+1968, b+1456, b+1440)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
ag:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aO
	aP = 4679504995140239360
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aO
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eF
	Fn1168(m, b+1952, b+1424, b+1408)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if ab < 6 {
		goto k
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gD) == 0) != 0 {
		goto k
	}
	if ab|128 == 195 {
		goto k
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aQ
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eH
	aR = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aQ
	Fn1127(m, b+1936, b+1392, b+1376)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
ah:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aS
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eL
	aT = 4679429128837922816
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aS
	Fn1168(m, b+1920, b+1360, b+1344)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eN
	Fn984(m, b+1680, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eP
	Fn2499(m, b+1264)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto t
	}
	goto q
I:
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto q
	}
	goto t
K:
	eV = Fn2503(m, aW, 7)
	a = m.M
	y = eV
	goto L
M:
	aZ = aX
	goto N
a:
	return
ai:
	Fn2501(m, 42, 67560)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	a0 = base.I32_trunc_sat_f64_u(gl)
	if a0 != 0 {
		goto aj
	}
	bm = float64(0)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bm
	if a0 == 0 {
		goto S
	}
	goto Q
aj:
	bm = float64(1)
	goto ak
f:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b2
	goto R
T:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[0]))
	fg = *(*int32)(unsafe.Add(a, _consts[9]))
	fh = *(*int32)(unsafe.Add(a, uint32(ff+fg+A*24)+8))
	a3 = p
	a4 = fh + 8
	T = fd
	U = A
	goto U
h:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aq
	goto i
W:
	a7 = 4
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(q+a7))))
	if fm&a7 == 0 {
		goto b
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	if ap == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ap
	fn = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(fn)
	goto Y
X:
	if h&4398046511104 != 0 {
		a6 = b + 1984
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
c:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cn
	as = int64(*(*uint8)(unsafe.Add(a, uint32(w)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = as
	gr = *(*float64)(unsafe.Add(a, uint32(w)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = gr
	if as != 6 {
		goto al
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cp
	Fn1507(m, b+1552, b+896)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(at+-1) {
		goto am
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto u
	}
v:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cG
	Fn1682(m, b+1984, b+784, b+768, b+752)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
w:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = L
	if 1 < uint64(L+-1) {
		goto an
	}
	br = float64(0)
	a8 = base.F64_gt(ad, br) | base.F64_lt(ad, br)
	if a8 != 0 {
		goto x
	}
	if a8 != 0 {
		goto ao
	}
	bs = float64(1)
ap:
	n = bs
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = n
	bu = float64(0)
	if base.F64_gt(n, bu)|base.F64_lt(n, bu) != 0 {
		I = n
		goto aq
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cP
	fz = Fn2593(m, b+704, 69456, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	bv = base.F64_convert_i32_s(fz)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bv
	I = bv
aq:
	bw = float64(0)
	if base.F64_gt(I, bw)|base.F64_lt(I, bw) != 0 {
		r = I
		goto ar
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cR
	fA = Fn2593(m, b+688, 69472, 8)
	a = m.M
	r = base.F64_convert_i32_s(fA)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = r
	bx = float64(0)
	if base.F64_gt(r, bx)|base.F64_lt(r, bx) != 0 {
		af = r
		goto as
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cT
	ba = Fn2593(m, b+672, 68440, 3)
	a = m.M
	if ba != 0 {
		goto at
	}
	ae = base.F64_convert_i32_u(ba)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = ae
	af = ae
as:
	bz = float64(0)
	if base.F64_gt(af, bz)|base.F64_lt(af, bz) != 0 {
		goto b
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cX
	N = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	s = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if a5 != 72 {
		goto av
	}
	if N != 1 {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto y
	}
	k = base.I32_trunc_sat_f64_u(t)
aw:
	if 2147483646 < uint32(k) {
		goto z
	}
	if base.F64_ne(t, base.F64_convert_i32_u(k)) != 0 {
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(fD) <= uint32(k) {
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(fE) <= uint32(k) {
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+fF+k<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto ax
	}
	P = 1
	ag = base.F64_reinterpret_i64(i)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = ag
n:
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1800)))
	if base.I32_wrap_i64(N) != 1 {
		goto ay
	}
	bd = base.I32_wrap_i64(aD)
	if bd == 72 {
		goto az
	}
	if bd != 0 {
		goto aA
	}
	Fn2501(m, 42, 67560)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if ar == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cl
	fr = Fn2487(m, b+992)
	a = m.M
	if fr == 0 {
		goto b
	}
	goto c
al:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ax
	Fn2612(m, b+1984, b+976, 67040, 1467368)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = gt
	az = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cF
	Fn1689(m, b+1984, b+960, b+944, b+928, b+912)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto w
u:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	Fn2612(m, b+1984, b+864, 67040, 1081952)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = gs
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aw
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cy
	Fn1689(m, b+1984, b+848, b+832, b+816, b+800)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto w
am:
	if at == 0 {
		goto v
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cr
	fs = Fn2487(m, b+880)
	a = m.M
	if fs == 0 {
		goto v
	}
	goto u
x:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cN
	fy = Fn2593(m, b+720, 68296, 3)
	a = m.M
	n = base.F64_convert_i32_s(fy)
	goto l
an:
	if L != 0 {
		goto aB
	}
	n = float64(1)
	goto l
ao:
	bs = float64(0)
	goto ap
aB:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cL
	a9 = Fn2487(m, b+736)
	a = m.M
	if a9 != 0 {
		goto x
	}
	if a9 != 0 {
		goto aC
	}
	bt = float64(1)
aD:
	n = bt
	goto l
aC:
	bt = float64(0)
	goto aD
at:
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cV
	Fn2612(m, b+1792, b+656, 68440, 1082024)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if fC|base.I32_trunc_sat_f64_u(gu) != 0 {
		goto aE
	}
	by = float64(1)
aF:
	ae = by
	goto au
aE:
	by = float64(0)
	goto aF
m:
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = de
	Fn1683(m, b+1984, b+608, b+592)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dg
	goto n
av:
	if a5&-129 != 67 {
		goto m
	}
	if N != 1 {
		goto m
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c8
	Fn1086(m, b+1984, b+640, b+624)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = da
	goto n
y:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aG
	}
	bb = 0
aH:
	k = bb
	goto aw
aG:
	bb = -1
	goto aH
z:
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	Fn1683(m, b+1776, b+576, b+560)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto n
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(R)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cZ
	Fn1583(m, b+1984, b+544, k)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	P = c0
	ag = gw
	goto A
ax:
	if i&4398046511104 == 0 {
		goto aI
	}
	bc = b + 1984
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	O = cY
	bA = gv
aJ:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		ag = bA
		goto A
	}
	goto d
aI:
	O = int64(uint64(i)>>43) & 255
	bA = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto aJ
ay:
	if aD == 0 {
		goto ai
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dA
	Fn1126(m, b+1984, b+528, b+512, b+496)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto b
aA:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = du
	Fn1126(m, b+1984, b+416, b+400, b+384)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto b
az:
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto B
	}
	D = base.I32_trunc_sat_f64_u(s)
aK:
	if 2147483646 < uint32(D) {
		goto C
	}
	if base.F64_ne(s, base.F64_convert_i32_u(D)) != 0 {
		goto C
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = di
	Fn2578(m, base.I32_trunc_sat_f64_u(gx), D, b+432)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto b
B:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aL
	}
	be = 0
aM:
	D = be
	goto aK
aL:
	be = -1
	goto aM
C:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	Fn1126(m, b+1984, b+480, b+464, b+448)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto b
ac:
	Fn2501(m, 42, 67560)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn2501(m, 42, 67560)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if base.F64_gt(J, float64(1)) == 0 {
		goto r
	}
	fS = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	F = Fn2481(m, fS, 72)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	G = e + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dI
	Fn2575(m, F, bh, b+368)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dJ
	Fn1361(m, b+1760, b+352, b+336, b+320)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	f = float64(0)
aO:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dL
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = f
	o = base.F64_add(f, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	if base.F64_gt(o, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto D
	}
	l = base.I32_trunc_sat_f64_u(o)
aP:
	if 2147483646 < uint32(l) {
		goto E
	}
	if base.F64_ne(o, base.F64_convert_i32_u(l)) != 0 {
		goto E
	}
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(fW) <= uint32(l) {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(fX) <= uint32(l) {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+fY+l<<3)))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aH
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dS
	if base.I32_wrap_i64(aH) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(bg)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dT
	Fn1583(m, b+1984, b+272, l)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dV
aR:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dX
aS:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if bk == 72 {
		goto aT
	}
	if bk != 0 {
		goto aU
	}
	Fn2501(m, 42, 67560)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if f5 == 0 {
		goto aN
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ej
	Fn1531(m, b+1984, b+144, 69488, b+128, 1082168, 1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = el
	goto r
D:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aW
	}
	bi = 0
aX:
	l = bi
	goto aP
aW:
	bi = -1
	goto aX
o:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aG
	goto p
E:
	dM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dP
	Fn1121(m, b+1984, b+304, b+288)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dR
	goto aS
aQ:
	if j&4398046511104 != 0 {
		bj = b + 1984
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto p
F:
	bC = base.F64_add(f, float64(1))
	if base.F64_lt(bC, J) != 0 {
		f = bC
		goto aO
	}
	goto aV
aU:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ed
	Fn1126(m, b+1984, b+192, b+176, b+160)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ef
	goto F
aT:
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto G
	}
	H = base.I32_trunc_sat_f64_u(f)
aY:
	if 2147483646 < uint32(H) {
		goto H
	}
	if base.F64_ne(f, base.F64_convert_i32_u(H)) != 0 {
		goto H
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dZ
	Fn2578(m, base.I32_trunc_sat_f64_u(gz), H, b+208)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aJ = d0
	bB = gA
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bB
	goto F
G:
	if base.F64_gt(f, float64(0)) != 0 {
		goto a0
	}
	bl = 0
a1:
	H = bl
	goto aY
a0:
	bl = -1
	goto a1
H:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	Fn1126(m, b+1984, b+256, b+240, b+224)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	aJ = d7
	bB = gB
	goto aZ
ad:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ez
	goto af
j:
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eD
	goto ag
k:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eJ
	goto ah
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aP, e, eK, eL, eM, eN, eO, eP, aQ, eQ, eR, eS, eT, eU, eV, aR int64
	var eW, eX, eY, eZ, e0, e1, e2, aS, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, aT, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, ad, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, aU int64
	var aV, ae, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, af, f5, f6 int64
	var f7, f8, f9, ga, gb, aW, gc, gd, ge, gf, gg, gh, aX, gi, gj, gk int64
	var gl, gm, gn, aY, gp, gq, gr, gs, gt, gu, aZ, gv, gw, gx, gy, gz int64
	var gA, a0, gB, gC, gD, gE, gF, gG, a1, gH, gI, gJ, gK, gL, gM, a2 int64
	var a3, ag, gN, gO, gP, gQ, gR, gS, a4, a5, ah, gT, gU, gV, gW, gX int64
	var gY, gZ, a6, g0, g1, g2, g3, g4, g5, g6, a7, g7, g8, g9, ha, hb int64
	var hc, hd, a8, he, hf, hg, hh, hi, hj, hk, a9, hl, hm, hn, ho, hp int64
	var hq, ba, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, bb int64
	var hE, hF, hG, hH, hI, hJ, bc, hK, hL, hM, hN, hO, hP, hQ, bd, be int64
	var r, bf, ai, hR, hS, hT, hU, hV, hW, hX, hY, bg int64
	var hZ, b, bh, c, s, h0, t, aj, h1, bi, bj, bk, h2, h3, bl, g int32
	var h4, u, ak, h5, bm, bn, bo, bp, h6, bq, h7, br, bs, h8, h9, ia int32
	var bt, bu, h, ib, v, al, ic, bv, bw, bx, id, ie, by, ig, bz, bA int32
	var ih, ii, ij, bB, d, ik, w, am, il, bC, bD, bE, im, in, bF, io int32
	var bG, bH, ip, iq, ir, is, x, an, it, bI, bJ, bK, iu, iv, bL, iw int32
	var bM, bN, ix, iy, iz, iA, y, ao, iB, bO, bP, bQ, iC, iD, bR, i int32
	var iE, z, ap, iF, bS, bT, bU, iG, iH, bV, iI, bW, bX, iJ, iK, iL int32
	var iM, A, aq, iN, bY, bZ, b0, iO, iP, b1, iQ, b2, b3, iR, iS, iT int32
	var iU, B, ar, iV, b4, b5, b6, iW, iX, b7, iY, b8, b9, iZ, i0, i1 int32
	var i2, C, as, i3, ca, cb, cc, i4, i5, cd, i6, ce, cf, i7, i8, i9 int32
	var ja, D, at, jb, cg, ch, ci, cj, jc, ck, jd, cl, cm, je, jf, jg int32
	var cn, E, jh, F, au, ji, co, cp, cq, jj, jk, jl, jm, G, av, jn int32
	var cr, cs, ct, cu, jo, cv, jp, cw, cx, jq, jr, js, cy, H, jt, I int32
	var aw, ju, cz, cA, cB, jv, jw, jx, J, ax, jy, cC, cD, cE, cF, jz int32
	var cG, jA, cH, cI, jB, jC, jD, jE, K, ay, jF, cJ, cK, cL, cM, jG int32
	var cN, jH, cO, cP, jI, jJ, jK, jL, L, az, jM, cQ, cR, cS, cT, jN int32
	var cU, jO, cV, cW, jP, jQ, jR, jS, N, aA, jT, cX, cY, cZ, c0, jU int32
	var c1, jV, c2, c3, jW, jX, jY, jZ, O, aB, j0, c4, c5, c6, c7, j1 int32
	var c8, j2, c9, da, j3, j4, j5, j6, P, aC, j7, db, dc, dd, de, j8 int32
	var df, j9, dg, dh, ka, kb, kc, kd, Q, aD, ke, di, dj, dk, dl, kf int32
	var dm, kg, dn, do, kh, ki, kj, kk, kl, R, aE, km, dp, dq, dr, ds int32
	var kn, dt, ko, du, dv, kp, kq, kr, ks, kt, S, aF, ku, dw, dx, dy int32
	var dz, kv, dA, kw, dB, dC, kx, ky, kz, dD, j, kA, T, aG, kB, dE int32
	var dF, dG, dH, kC, dI, kD, dJ, dK, kE, kF, kG, dL, k, kH, U, aH int32
	var kI, dM, dN, dO, dP, kJ, dQ, kK, dR, dS, kL, kM, kN, dT, l, kO int32
	var V, aI, kP, dU, dV, dW, dX, kQ, dY, kR, dZ, d0, kS, kT, kU, d1 int32
	var n, kV, W, aJ, kW, d2, d3, d4, d5, kX, d6, kY, d7, d8, kZ, k0 int32
	var k1, d9, o, k2, X, aK, k3, ea, eb, ec, k4, k5, ed, k6, ee, ef int32
	var k7, k8, k9, eg, Y, la, Z, aL, lb, eh, ei, ej, lc, ld, ek, p int32
	var le, aa, aM, lf, el, em, en, eo, lg, ep, lh, eq, er, li, lj, lk int32
	var es, q, ll, ab, aN, lm, et, eu, ev, ln, lo, ew, lp, ex, ey, lq int32
	var lr, ls, lt, lu, ac, aO, lv, ez, eA, eB, eC, lw, eD, lx, eE, eF int32
	var ly, lz, lA, lB, lC int32
	var lD, lE, lF, f, lG, lH, lI, eG, lJ, lK, lL, lM, lN, lO, lP, lQ float64
	var eH, eI, lR, lS, lT, lU, lV, lW, lX, lY, lZ, ma, mb, mc, md, eJ float64
	aP = 0
	hZ = m.G0
	b = hZ - 1280
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aP
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 4607182418800017408
	bh = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	lD = *(*float64)(unsafe.Add(a, uint32(l3)))
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eK == 7 {
		goto aj
	}
	s = bh
ak:
	if s == 0 {
		t = bh
		goto al
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = h0
al:
	if t == 0 {
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[12])))
	if int32(uint32(aj)>>16) != t {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bi = c + h1
	bj = aj & 65535
	bk = bj << 3
	*(*int64)(unsafe.Add(a, uint32(bi+bk+aj&65528)+8)) = 4607182418800017408
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))) = uint8(h2)
am:
	bl = 0
	lE = *(*float64)(unsafe.Add(a, uint32(l3)))
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eP == 7 {
		goto an
	}
	g = bl
ao:
	if g == 0 {
		u = bl
		goto ap
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	u = h4
ap:
	if u == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[13])))
	if int32(uint32(ak)>>16) != u {
		goto D
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	bm = c + h5
	bn = ak & 65535
	bo = 3
	bp = bn << (uint(bo) % 32)
	lF = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(bm+bp+ak&65528)+8)) = lF
	*(*uint8)(unsafe.Add(a, uint32(bm+bn+bp&524224))) = uint8(aQ)
	if uint32(base.I32_wrap_i64(aQ)) < uint32(bo) {
		goto b
	}
	h6 = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	if bq == h6 {
		goto b
	}
	if uint32(g) < uint32(bq) {
		goto aq
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[2]))
	br = int32(uint32(g) >> 5)
	bs = h7 + br&134217472 + br&224
	eQ = *(*int64)(unsafe.Add(a, uint32(bs)))
	eR = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	if eQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(eR^-1) == 0 {
		goto b
	}
aq:
	h8 = *(*int32)(unsafe.Add(a, _consts[3]))
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(h8+int32(uint32(g)>>9)))) = uint8(h9)
b:
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aR
	bt = 0
	bu = base.I32_trunc_sat_f64_u(f)
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eW == aR {
		goto ar
	}
	h = bt
as:
	if h == 0 {
		v = bt
		goto at
	}
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	v = ib
at:
	if v == 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[14])))
	if int32(uint32(al)>>16) != v {
		goto E
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	bv = c + ic
	bw = al & 65535
	bx = bw << 3
	*(*int64)(unsafe.Add(a, uint32(bv+bx+al&65528)+8)) = 0
	id = 7
	*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))) = uint8(id)
	ie = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	if by == ie {
		goto t
	}
	if uint32(h) < uint32(by) {
		goto au
	}
	ig = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = int32(uint32(h) >> 5)
	bA = ig + bz&134217472 + bz&224
	eX = *(*int64)(unsafe.Add(a, uint32(bA)))
	eY = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	if eX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(eY^-1) == 0 {
		goto t
	}
au:
	ih = *(*int32)(unsafe.Add(a, _consts[3]))
	ii = 1
	*(*uint8)(unsafe.Add(a, uint32(ih+int32(uint32(h)>>9)))) = uint8(ii)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	bB = 0
	if e == aS {
		goto av
	}
	d = bB
aw:
	if d == 0 {
		w = bB
		goto ax
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = ik
ax:
	if w == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[15])))
	if int32(uint32(am)>>16) != w {
		goto F
	}
	il = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bC = c + il
	bD = am & 65535
	bE = bD << 3
	*(*int64)(unsafe.Add(a, uint32(bC+bE+am&65528)+8)) = 0
	im = 7
	*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))) = uint8(im)
	in = 0
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if bF == in {
		goto u
	}
	if uint32(d) < uint32(bF) {
		goto ay
	}
	io = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = int32(uint32(d) >> 5)
	bH = io + bG&134217472 + bG&224
	e3 = *(*int64)(unsafe.Add(a, uint32(bH)))
	e4 = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	if e3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(e4^-1) == 0 {
		goto u
	}
ay:
	ip = *(*int32)(unsafe.Add(a, _consts[3]))
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(ip+int32(uint32(d)>>9)))) = uint8(iq)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	if d != 0 {
		goto az
	}
	x = 0
aA:
	if x == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[16])))
	if int32(uint32(an)>>16) != x {
		goto G
	}
	it = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bI = c + it
	bJ = an & 65535
	bK = bJ << 3
	*(*int64)(unsafe.Add(a, uint32(bI+bK+an&65528)+8)) = 0
	iu = 7
	*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))) = uint8(iu)
	iv = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	if bL == iv {
		goto v
	}
	if uint32(d) < uint32(bL) {
		goto aB
	}
	iw = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = int32(uint32(d) >> 5)
	bN = iw + bM&134217472 + bM&224
	e9 = *(*int64)(unsafe.Add(a, uint32(bN)))
	fa = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	if e9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(fa^-1) == 0 {
		goto v
	}
aB:
	ix = *(*int32)(unsafe.Add(a, _consts[3]))
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(d)>>9)))) = uint8(iy)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = -4616189618054758400
	if d != 0 {
		goto aC
	}
	y = 0
aD:
	if y == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[17])))
	if int32(uint32(ao)>>16) != y {
		goto H
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bO = c + iB
	bP = ao & 65535
	bQ = bP << 3
	*(*int64)(unsafe.Add(a, uint32(bO+bQ+ao&65528)+8)) = -4616189618054758400
	iC = 1
	*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))) = uint8(iC)
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aT
	bR = 0
	lG = *(*float64)(unsafe.Add(a, uint32(l3)))
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fj == aT {
		goto aF
	}
	i = bR
aG:
	if i == 0 {
		z = bR
		goto aH
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	z = iE
aH:
	if z == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[18])))
	if int32(uint32(ap)>>16) != z {
		goto I
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bS = c + iF
	bT = ap & 65535
	bU = bT << 3
	*(*int64)(unsafe.Add(a, uint32(bS+bU+ap&65528)+8)) = 0
	iG = 7
	*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))) = uint8(iG)
	iH = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	if bV == iH {
		goto w
	}
	if uint32(i) < uint32(bV) {
		goto aI
	}
	iI = *(*int32)(unsafe.Add(a, _consts[2]))
	bW = int32(uint32(i) >> 5)
	bX = iI + bW&134217472 + bW&224
	fk = *(*int64)(unsafe.Add(a, uint32(bX)))
	fl = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	if fk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(fl^-1) == 0 {
		goto w
	}
aI:
	iJ = *(*int32)(unsafe.Add(a, _consts[3]))
	iK = 1
	*(*uint8)(unsafe.Add(a, uint32(iJ+int32(uint32(i)>>9)))) = uint8(iK)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	if d != 0 {
		goto aJ
	}
	A = 0
aK:
	if A == 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[19])))
	if int32(uint32(aq)>>16) != A {
		goto J
	}
	iN = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bY = c + iN
	bZ = aq & 65535
	b0 = bZ << 3
	*(*int64)(unsafe.Add(a, uint32(bY+b0+aq&65528)+8)) = 0
	iO = 7
	*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))) = uint8(iO)
	iP = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b1 == iP {
		goto x
	}
	if uint32(d) < uint32(b1) {
		goto aL
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[2]))
	b2 = int32(uint32(d) >> 5)
	b3 = iQ + b2&134217472 + b2&224
	fq = *(*int64)(unsafe.Add(a, uint32(b3)))
	fr = *(*int64)(unsafe.Add(a, uint32(b3)+16))
	if fq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(fr^-1) == 0 {
		goto x
	}
aL:
	iR = *(*int32)(unsafe.Add(a, _consts[3]))
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(iR+int32(uint32(d)>>9)))) = uint8(iS)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	if d != 0 {
		goto aM
	}
	B = 0
aN:
	if B == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[20])))
	if int32(uint32(ar)>>16) != B {
		goto K
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b4 = c + iV
	b5 = ar & 65535
	b6 = b5 << 3
	*(*int64)(unsafe.Add(a, uint32(b4+b6+ar&65528)+8)) = 0
	iW = 7
	*(*uint8)(unsafe.Add(a, uint32(b4+b5+b6&524224))) = uint8(iW)
	iX = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b7 == iX {
		goto y
	}
	if uint32(d) < uint32(b7) {
		goto aO
	}
	iY = *(*int32)(unsafe.Add(a, _consts[2]))
	b8 = int32(uint32(d) >> 5)
	b9 = iY + b8&134217472 + b8&224
	fw = *(*int64)(unsafe.Add(a, uint32(b9)))
	fx = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if fw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(fx^-1) == 0 {
		goto y
	}
aO:
	iZ = *(*int32)(unsafe.Add(a, _consts[3]))
	i0 = 1
	*(*uint8)(unsafe.Add(a, uint32(iZ+int32(uint32(d)>>9)))) = uint8(i0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	if d != 0 {
		goto aP
	}
	C = 0
aQ:
	if C == 0 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[21])))
	if int32(uint32(as)>>16) != C {
		goto L
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ca = c + i3
	cb = as & 65535
	cc = cb << 3
	*(*int64)(unsafe.Add(a, uint32(ca+cc+as&65528)+8)) = 0
	i4 = 7
	*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))) = uint8(i4)
	i5 = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	if cd == i5 {
		goto z
	}
	if uint32(d) < uint32(cd) {
		goto aR
	}
	i6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ce = int32(uint32(d) >> 5)
	cf = i6 + ce&134217472 + ce&224
	fC = *(*int64)(unsafe.Add(a, uint32(cf)))
	fD = *(*int64)(unsafe.Add(a, uint32(cf)+16))
	if fC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(fD^-1) == 0 {
		goto z
	}
aR:
	i7 = *(*int32)(unsafe.Add(a, _consts[3]))
	i8 = 1
	*(*uint8)(unsafe.Add(a, uint32(i7+int32(uint32(d)>>9)))) = uint8(i8)
z:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ad
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto aS
	}
	D = 0
aT:
	if D == 0 {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[22])))
	if int32(uint32(at)>>16) != D {
		goto M
	}
	jb = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cg = c + jb
	ch = at & 65535
	ci = 3
	cj = ch << (uint(ci) % 32)
	lH = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cg+cj+at&65528)+8)) = lH
	*(*uint8)(unsafe.Add(a, uint32(cg+ch+cj&524224))) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < uint32(ci) {
		goto c
	}
	jc = 0
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	if ck == jc {
		goto c
	}
	if uint32(d) < uint32(ck) {
		goto aU
	}
	jd = *(*int32)(unsafe.Add(a, _consts[2]))
	cl = int32(uint32(d) >> 5)
	cm = jd + cl&134217472 + cl&224
	fJ = *(*int64)(unsafe.Add(a, uint32(cm)))
	fK = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	if fJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(fK^-1) == 0 {
		goto c
	}
aU:
	je = *(*int32)(unsafe.Add(a, _consts[3]))
	jf = 1
	*(*uint8)(unsafe.Add(a, uint32(je+int32(uint32(d)>>9)))) = uint8(jf)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	cn = 0
	lI = *(*float64)(unsafe.Add(a, uint32(l3)))
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fP == 7 {
		goto aV
	}
	E = cn
aW:
	if E == 0 {
		F = cn
		goto aX
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = jh
aX:
	if F == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[23])))
	if int32(uint32(au)>>16) != F {
		goto N
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	co = c + ji
	cp = au & 65535
	cq = cp << 3
	*(*int64)(unsafe.Add(a, uint32(co+cq+au&65528)+8)) = 0
	jj = 1
	*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))) = uint8(jj)
aY:
	aU = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aV
	Fn446(m, b+1264, b+720)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eG
	if d != 0 {
		goto aZ
	}
	G = 0
a0:
	if G == 0 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[24])))
	if int32(uint32(av)>>16) != G {
		goto O
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cr = c + jn
	cs = av & 65535
	ct = 3
	cu = cs << (uint(ct) % 32)
	*(*float64)(unsafe.Add(a, uint32(cr+cu+av&65528)+8)) = eG
	*(*uint8)(unsafe.Add(a, uint32(cr+cs+cu&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(ct) {
		goto d
	}
	jo = 0
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	if cv == jo {
		goto d
	}
	if uint32(d) < uint32(cv) {
		goto a1
	}
	jp = *(*int32)(unsafe.Add(a, _consts[2]))
	cw = int32(uint32(d) >> 5)
	cx = jp + cw&134217472 + cw&224
	fU = *(*int64)(unsafe.Add(a, uint32(cx)))
	fV = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if fU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(fV^-1) == 0 {
		goto d
	}
a1:
	jq = *(*int32)(unsafe.Add(a, _consts[3]))
	jr = 1
	*(*uint8)(unsafe.Add(a, uint32(jq+int32(uint32(d)>>9)))) = uint8(jr)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	cy = 0
	lJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f0 == 7 {
		goto a2
	}
	H = cy
a3:
	if H == 0 {
		I = cy
		goto a4
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = jt
a4:
	if I == 0 {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[25])))
	if int32(uint32(aw)>>16) != I {
		goto P
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	cz = c + ju
	cA = aw & 65535
	cB = cA << 3
	*(*int64)(unsafe.Add(a, uint32(cz+cB+aw&65528)+8)) = 0
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(cz+cA+cB&524224))) = uint8(jv)
a5:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = af
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto a6
	}
	J = 0
a7:
	if J == 0 {
		goto Q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[26])))
	if int32(uint32(ax)>>16) != J {
		goto Q
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cC = c + jy
	cD = ax & 65535
	cE = 3
	cF = cD << (uint(cE) % 32)
	lK = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cC+cF+ax&65528)+8)) = lK
	*(*uint8)(unsafe.Add(a, uint32(cC+cD+cF&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(cE) {
		goto e
	}
	jz = 0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	if cG == jz {
		goto e
	}
	if uint32(d) < uint32(cG) {
		goto a8
	}
	jA = *(*int32)(unsafe.Add(a, _consts[2]))
	cH = int32(uint32(d) >> 5)
	cI = jA + cH&134217472 + cH&224
	f6 = *(*int64)(unsafe.Add(a, uint32(cI)))
	f7 = *(*int64)(unsafe.Add(a, uint32(cI)+16))
	if f6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(f7^-1) == 0 {
		goto e
	}
a8:
	jB = *(*int32)(unsafe.Add(a, _consts[3]))
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(jB+int32(uint32(d)>>9)))) = uint8(jC)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto a9
	}
	K = 0
ba:
	if K == 0 {
		goto R
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[27])))
	if int32(uint32(ay)>>16) != K {
		goto R
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	jF = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cJ = c + jF
	cK = ay & 65535
	cL = 3
	cM = cK << (uint(cL) % 32)
	lL = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cJ+cM+ay&65528)+8)) = lL
	*(*uint8)(unsafe.Add(a, uint32(cJ+cK+cM&524224))) = uint8(aW)
	if uint32(base.I32_wrap_i64(aW)) < uint32(cL) {
		goto f
	}
	jG = 0
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	if cN == jG {
		goto f
	}
	if uint32(d) < uint32(cN) {
		goto bb
	}
	jH = *(*int32)(unsafe.Add(a, _consts[2]))
	cO = int32(uint32(d) >> 5)
	cP = jH + cO&134217472 + cO&224
	gc = *(*int64)(unsafe.Add(a, uint32(cP)))
	gd = *(*int64)(unsafe.Add(a, uint32(cP)+16))
	if gc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gd^-1) == 0 {
		goto f
	}
bb:
	jI = *(*int32)(unsafe.Add(a, _consts[3]))
	jJ = 1
	*(*uint8)(unsafe.Add(a, uint32(jI+int32(uint32(d)>>9)))) = uint8(jJ)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto bc
	}
	L = 0
bd:
	if L == 0 {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[28])))
	if int32(uint32(az)>>16) != L {
		goto S
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	jM = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cQ = c + jM
	cR = az & 65535
	cS = 3
	cT = cR << (uint(cS) % 32)
	lM = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cQ+cT+az&65528)+8)) = lM
	*(*uint8)(unsafe.Add(a, uint32(cQ+cR+cT&524224))) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < uint32(cS) {
		goto g
	}
	jN = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	if cU == jN {
		goto g
	}
	if uint32(d) < uint32(cU) {
		goto be
	}
	jO = *(*int32)(unsafe.Add(a, _consts[2]))
	cV = int32(uint32(d) >> 5)
	cW = jO + cV&134217472 + cV&224
	gi = *(*int64)(unsafe.Add(a, uint32(cW)))
	gj = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if gi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gj^-1) == 0 {
		goto g
	}
be:
	jP = *(*int32)(unsafe.Add(a, _consts[3]))
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(jP+int32(uint32(d)>>9)))) = uint8(jQ)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto bf
	}
	N = 0
bg:
	if N == 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[29])))
	if int32(uint32(aA)>>16) != N {
		goto T
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	jT = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cX = c + jT
	cY = aA & 65535
	cZ = 3
	c0 = cY << (uint(cZ) % 32)
	lN = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(cX+c0+aA&65528)+8)) = lN
	*(*uint8)(unsafe.Add(a, uint32(cX+cY+c0&524224))) = uint8(aY)
	if uint32(base.I32_wrap_i64(aY)) < uint32(cZ) {
		goto h
	}
	jU = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c1 == jU {
		goto h
	}
	if uint32(d) < uint32(c1) {
		goto bh
	}
	jV = *(*int32)(unsafe.Add(a, _consts[2]))
	c2 = int32(uint32(d) >> 5)
	c3 = jV + c2&134217472 + c2&224
	gp = *(*int64)(unsafe.Add(a, uint32(c3)))
	gq = *(*int64)(unsafe.Add(a, uint32(c3)+16))
	if gp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gq^-1) == 0 {
		goto h
	}
bh:
	jW = *(*int32)(unsafe.Add(a, _consts[3]))
	jX = 1
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(d)>>9)))) = uint8(jX)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto bi
	}
	O = 0
bj:
	if O == 0 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[30])))
	if int32(uint32(aB)>>16) != O {
		goto U
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	j0 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	c4 = c + j0
	c5 = aB & 65535
	c6 = 3
	c7 = c5 << (uint(c6) % 32)
	lO = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(c4+c7+aB&65528)+8)) = lO
	*(*uint8)(unsafe.Add(a, uint32(c4+c5+c7&524224))) = uint8(aZ)
	if uint32(base.I32_wrap_i64(aZ)) < uint32(c6) {
		goto i
	}
	j1 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c8 == j1 {
		goto i
	}
	if uint32(d) < uint32(c8) {
		goto bk
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = int32(uint32(d) >> 5)
	da = j2 + c9&134217472 + c9&224
	gv = *(*int64)(unsafe.Add(a, uint32(da)))
	gw = *(*int64)(unsafe.Add(a, uint32(da)+16))
	if gv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gw^-1) == 0 {
		goto i
	}
bk:
	j3 = *(*int32)(unsafe.Add(a, _consts[3]))
	j4 = 1
	*(*uint8)(unsafe.Add(a, uint32(j3+int32(uint32(d)>>9)))) = uint8(j4)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto bl
	}
	P = 0
bm:
	if P == 0 {
		goto V
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[31])))
	if int32(uint32(aC)>>16) != P {
		goto V
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	j7 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	db = c + j7
	dc = aC & 65535
	dd = 3
	de = dc << (uint(dd) % 32)
	lP = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(db+de+aC&65528)+8)) = lP
	*(*uint8)(unsafe.Add(a, uint32(db+dc+de&524224))) = uint8(a0)
	if uint32(base.I32_wrap_i64(a0)) < uint32(dd) {
		goto j
	}
	j8 = 0
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	if df == j8 {
		goto j
	}
	if uint32(d) < uint32(df) {
		goto bn
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = int32(uint32(d) >> 5)
	dh = j9 + dg&134217472 + dg&224
	gB = *(*int64)(unsafe.Add(a, uint32(dh)))
	gC = *(*int64)(unsafe.Add(a, uint32(dh)+16))
	if gB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gC^-1) == 0 {
		goto j
	}
bn:
	ka = *(*int32)(unsafe.Add(a, _consts[3]))
	kb = 1
	*(*uint8)(unsafe.Add(a, uint32(ka+int32(uint32(d)>>9)))) = uint8(kb)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = f
	if d != 0 {
		goto bo
	}
	Q = 0
bp:
	if Q == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[32])))
	if int32(uint32(aD)>>16) != Q {
		goto W
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	ke = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	di = c + ke
	dj = aD & 65535
	dk = 3
	dl = dj << (uint(dk) % 32)
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(di+dl+aD&65528)+8)) = lQ
	*(*uint8)(unsafe.Add(a, uint32(di+dj+dl&524224))) = uint8(a1)
	if uint32(base.I32_wrap_i64(a1)) < uint32(dk) {
		goto k
	}
	kf = 0
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	if dm == kf {
		goto k
	}
	if uint32(d) < uint32(dm) {
		goto bq
	}
	kg = *(*int32)(unsafe.Add(a, _consts[2]))
	dn = int32(uint32(d) >> 5)
	do = kg + dn&134217472 + dn&224
	gH = *(*int64)(unsafe.Add(a, uint32(do)))
	gI = *(*int64)(unsafe.Add(a, uint32(do)+16))
	if gH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gI^-1) == 0 {
		goto k
	}
bq:
	kh = *(*int32)(unsafe.Add(a, _consts[3]))
	ki = 1
	*(*uint8)(unsafe.Add(a, uint32(kh+int32(uint32(d)>>9)))) = uint8(ki)
k:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	Fn446(m, b+1264, b+416)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eH
	if d != 0 {
		goto br
	}
	R = 0
bs:
	if R == 0 {
		goto X
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[33])))
	if int32(uint32(aE)>>16) != R {
		goto X
	}
	km = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	dp = c + km
	dq = aE & 65535
	dr = 3
	ds = dq << (uint(dr) % 32)
	*(*float64)(unsafe.Add(a, uint32(dp+ds+aE&65528)+8)) = eH
	*(*uint8)(unsafe.Add(a, uint32(dp+dq+ds&524224))) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < uint32(dr) {
		goto l
	}
	kn = 0
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	if dt == kn {
		goto l
	}
	if uint32(d) < uint32(dt) {
		goto bt
	}
	ko = *(*int32)(unsafe.Add(a, _consts[2]))
	du = int32(uint32(d) >> 5)
	dv = ko + du&134217472 + du&224
	gN = *(*int64)(unsafe.Add(a, uint32(dv)))
	gO = *(*int64)(unsafe.Add(a, uint32(dv)+16))
	if gN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gO^-1) == 0 {
		goto l
	}
bt:
	kp = *(*int32)(unsafe.Add(a, _consts[3]))
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(kp+int32(uint32(d)>>9)))) = uint8(kq)
l:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a4
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	Fn446(m, b+1264, b+368)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eI
	if d != 0 {
		goto bu
	}
	S = 0
bv:
	if S == 0 {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[34])))
	if int32(uint32(aF)>>16) != S {
		goto Y
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	dw = c + ku
	dx = aF & 65535
	dy = 3
	dz = dx << (uint(dy) % 32)
	*(*float64)(unsafe.Add(a, uint32(dw+dz+aF&65528)+8)) = eI
	*(*uint8)(unsafe.Add(a, uint32(dw+dx+dz&524224))) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < uint32(dy) {
		goto m
	}
	kv = 0
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	if dA == kv {
		goto m
	}
	if uint32(d) < uint32(dA) {
		goto bw
	}
	kw = *(*int32)(unsafe.Add(a, _consts[2]))
	dB = int32(uint32(d) >> 5)
	dC = kw + dB&134217472 + dB&224
	gT = *(*int64)(unsafe.Add(a, uint32(dC)))
	gU = *(*int64)(unsafe.Add(a, uint32(dC)+16))
	if gT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(gU^-1) == 0 {
		goto m
	}
bw:
	kx = *(*int32)(unsafe.Add(a, _consts[3]))
	ky = 1
	*(*uint8)(unsafe.Add(a, uint32(kx+int32(uint32(d)>>9)))) = uint8(ky)
m:
	dD = 0
	lR = *(*float64)(unsafe.Add(a, uint32(l3)))
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gZ == 7 {
		goto bx
	}
	j = dD
by:
	if j == 0 {
		T = dD
		goto bz
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	T = kA
bz:
	if T == 0 {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[35])))
	if int32(uint32(aG)>>16) != T {
		goto Z
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	dE = c + kB
	dF = aG & 65535
	dG = 3
	dH = dF << (uint(dG) % 32)
	lS = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(dE+dH+aG&65528)+8)) = lS
	*(*uint8)(unsafe.Add(a, uint32(dE+dF+dH&524224))) = uint8(a6)
	if uint32(base.I32_wrap_i64(a6)) < uint32(dG) {
		goto n
	}
	kC = 0
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	if dI == kC {
		goto n
	}
	if uint32(j) < uint32(dI) {
		goto bA
	}
	kD = *(*int32)(unsafe.Add(a, _consts[2]))
	dJ = int32(uint32(j) >> 5)
	dK = kD + dJ&134217472 + dJ&224
	g0 = *(*int64)(unsafe.Add(a, uint32(dK)))
	g1 = *(*int64)(unsafe.Add(a, uint32(dK)+16))
	if g0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(g1^-1) == 0 {
		goto n
	}
bA:
	kE = *(*int32)(unsafe.Add(a, _consts[3]))
	kF = 1
	*(*uint8)(unsafe.Add(a, uint32(kE+int32(uint32(j)>>9)))) = uint8(kF)
n:
	dL = 0
	lT = *(*float64)(unsafe.Add(a, uint32(l3)))
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g6 == 7 {
		goto bB
	}
	k = dL
bC:
	if k == 0 {
		U = dL
		goto bD
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	U = kH
bD:
	if U == 0 {
		goto aa
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[36])))
	if int32(uint32(aH)>>16) != U {
		goto aa
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	dM = c + kI
	dN = aH & 65535
	dO = 3
	dP = dN << (uint(dO) % 32)
	lU = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(dM+dP+aH&65528)+8)) = lU
	*(*uint8)(unsafe.Add(a, uint32(dM+dN+dP&524224))) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < uint32(dO) {
		goto o
	}
	kJ = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if dQ == kJ {
		goto o
	}
	if uint32(k) < uint32(dQ) {
		goto bE
	}
	kK = *(*int32)(unsafe.Add(a, _consts[2]))
	dR = int32(uint32(k) >> 5)
	dS = kK + dR&134217472 + dR&224
	g7 = *(*int64)(unsafe.Add(a, uint32(dS)))
	g8 = *(*int64)(unsafe.Add(a, uint32(dS)+16))
	if g7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(g8^-1) == 0 {
		goto o
	}
bE:
	kL = *(*int32)(unsafe.Add(a, _consts[3]))
	kM = 1
	*(*uint8)(unsafe.Add(a, uint32(kL+int32(uint32(k)>>9)))) = uint8(kM)
o:
	dT = 0
	lV = *(*float64)(unsafe.Add(a, uint32(l3)))
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hd == 7 {
		goto bF
	}
	l = dT
bG:
	if l == 0 {
		V = dT
		goto bH
	}
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	V = kO
bH:
	if V == 0 {
		goto ab
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[37])))
	if int32(uint32(aI)>>16) != V {
		goto ab
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	dU = c + kP
	dV = aI & 65535
	dW = 3
	dX = dV << (uint(dW) % 32)
	lW = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(dU+dX+aI&65528)+8)) = lW
	*(*uint8)(unsafe.Add(a, uint32(dU+dV+dX&524224))) = uint8(a8)
	if uint32(base.I32_wrap_i64(a8)) < uint32(dW) {
		goto p
	}
	kQ = 0
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	if dY == kQ {
		goto p
	}
	if uint32(l) < uint32(dY) {
		goto bI
	}
	kR = *(*int32)(unsafe.Add(a, _consts[2]))
	dZ = int32(uint32(l) >> 5)
	d0 = kR + dZ&134217472 + dZ&224
	he = *(*int64)(unsafe.Add(a, uint32(d0)))
	hf = *(*int64)(unsafe.Add(a, uint32(d0)+16))
	if he&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(hf^-1) == 0 {
		goto p
	}
bI:
	kS = *(*int32)(unsafe.Add(a, _consts[3]))
	kT = 1
	*(*uint8)(unsafe.Add(a, uint32(kS+int32(uint32(l)>>9)))) = uint8(kT)
p:
	d1 = 0
	lX = *(*float64)(unsafe.Add(a, uint32(l3)))
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hk == 7 {
		goto bJ
	}
	n = d1
bK:
	if n == 0 {
		W = d1
		goto bL
	}
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	W = kV
bL:
	if W == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[38])))
	if int32(uint32(aJ)>>16) != W {
		goto ac
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	d2 = c + kW
	d3 = aJ & 65535
	d4 = 3
	d5 = d3 << (uint(d4) % 32)
	lY = *(*float64)(unsafe.Add(a, uint32(l10)))
	*(*float64)(unsafe.Add(a, uint32(d2+d5+aJ&65528)+8)) = lY
	*(*uint8)(unsafe.Add(a, uint32(d2+d3+d5&524224))) = uint8(a9)
	if uint32(base.I32_wrap_i64(a9)) < uint32(d4) {
		goto q
	}
	kX = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	if d6 == kX {
		goto q
	}
	if uint32(n) < uint32(d6) {
		goto bM
	}
	kY = *(*int32)(unsafe.Add(a, _consts[2]))
	d7 = int32(uint32(n) >> 5)
	d8 = kY + d7&134217472 + d7&224
	hl = *(*int64)(unsafe.Add(a, uint32(d8)))
	hm = *(*int64)(unsafe.Add(a, uint32(d8)+16))
	if hl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(hm^-1) == 0 {
		goto q
	}
bM:
	kZ = *(*int32)(unsafe.Add(a, _consts[3]))
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(kZ+int32(uint32(n)>>9)))) = uint8(k0)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ba
	d9 = 0
	lZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	hr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hr == ba {
		goto bN
	}
	o = d9
bO:
	if o == 0 {
		X = d9
		goto bP
	}
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	X = k2
bP:
	if X == 0 {
		goto ad
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[39])))
	if int32(uint32(aK)>>16) != X {
		goto ad
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ea = c + k3
	eb = aK & 65535
	ec = eb << 3
	*(*int64)(unsafe.Add(a, uint32(ea+ec+aK&65528)+8)) = 0
	k4 = 7
	*(*uint8)(unsafe.Add(a, uint32(ea+eb+ec&524224))) = uint8(k4)
	k5 = 0
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	if ed == k5 {
		goto A
	}
	if uint32(o) < uint32(ed) {
		goto bQ
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ee = int32(uint32(o) >> 5)
	ef = k6 + ee&134217472 + ee&224
	hs = *(*int64)(unsafe.Add(a, uint32(ef)))
	ht = *(*int64)(unsafe.Add(a, uint32(ef)+16))
	if hs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(ht^-1) == 0 {
		goto A
	}
bQ:
	k7 = *(*int32)(unsafe.Add(a, _consts[3]))
	k8 = 1
	*(*uint8)(unsafe.Add(a, uint32(k7+int32(uint32(o)>>9)))) = uint8(k8)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	eg = 0
	ma = *(*float64)(unsafe.Add(a, uint32(l3)))
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hy == 7 {
		goto bR
	}
	Y = eg
bS:
	if Y == 0 {
		Z = eg
		goto bT
	}
	la = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = la
bT:
	if Z == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[40])))
	if int32(uint32(aL)>>16) != Z {
		goto ae
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	eh = c + lb
	ei = aL & 65535
	ej = ei << 3
	*(*int64)(unsafe.Add(a, uint32(eh+ej+aL&65528)+8)) = 0
	lc = 1
	*(*uint8)(unsafe.Add(a, uint32(eh+ei+ej&524224))) = uint8(lc)
bU:
	ek = 0
	mb = *(*float64)(unsafe.Add(a, uint32(l3)))
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hD == 7 {
		goto bV
	}
	p = ek
bW:
	if p == 0 {
		aa = ek
		goto bX
	}
	le = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	aa = le
bX:
	if aa == 0 {
		goto af
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[41])))
	if int32(uint32(aM)>>16) != aa {
		goto af
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	el = c + lf
	em = aM & 65535
	en = 3
	eo = em << (uint(en) % 32)
	mc = *(*float64)(unsafe.Add(a, uint32(l12)))
	*(*float64)(unsafe.Add(a, uint32(el+eo+aM&65528)+8)) = mc
	*(*uint8)(unsafe.Add(a, uint32(el+em+eo&524224))) = uint8(bb)
	if uint32(base.I32_wrap_i64(bb)) < uint32(en) {
		goto r
	}
	lg = 0
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	if ep == lg {
		goto r
	}
	if uint32(p) < uint32(ep) {
		goto bY
	}
	lh = *(*int32)(unsafe.Add(a, _consts[2]))
	eq = int32(uint32(p) >> 5)
	er = lh + eq&134217472 + eq&224
	hE = *(*int64)(unsafe.Add(a, uint32(er)))
	hF = *(*int64)(unsafe.Add(a, uint32(er)+16))
	if hE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(hF^-1) == 0 {
		goto r
	}
bY:
	li = *(*int32)(unsafe.Add(a, _consts[3]))
	lj = 1
	*(*uint8)(unsafe.Add(a, uint32(li+int32(uint32(p)>>9)))) = uint8(lj)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bc
	es = 0
	md = *(*float64)(unsafe.Add(a, uint32(l3)))
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hK == bc {
		goto bZ
	}
	q = es
b0:
	if q == 0 {
		ab = es
		goto b1
	}
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	ab = ll
b1:
	if ab == 0 {
		goto ag
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[42])))
	if int32(uint32(aN)>>16) != ab {
		goto ag
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	et = c + lm
	eu = aN & 65535
	ev = eu << 3
	*(*int64)(unsafe.Add(a, uint32(et+ev+aN&65528)+8)) = 0
	ln = 7
	*(*uint8)(unsafe.Add(a, uint32(et+eu+ev&524224))) = uint8(ln)
	lo = 0
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	if ew == lo {
		goto B
	}
	if uint32(q) < uint32(ew) {
		goto b2
	}
	lp = *(*int32)(unsafe.Add(a, _consts[2]))
	ex = int32(uint32(q) >> 5)
	ey = lp + ex&134217472 + ex&224
	hL = *(*int64)(unsafe.Add(a, uint32(ey)))
	hM = *(*int64)(unsafe.Add(a, uint32(ey)+16))
	if hL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(hM^-1) == 0 {
		goto B
	}
b2:
	lq = *(*int32)(unsafe.Add(a, _consts[3]))
	lr = 1
	*(*uint8)(unsafe.Add(a, uint32(lq+int32(uint32(q)>>9)))) = uint8(lr)
B:
	bd = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bd
	be = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = be
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = r
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn986(m, b+1264, b+64, b+48, b+32)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eJ
	if d != 0 {
		goto b3
	}
	ac = 0
b4:
	if ac == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[43])))
	if int32(uint32(aO)>>16) != ac {
		goto ah
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ez = c + lv
	eA = aO & 65535
	eB = 3
	eC = eA << (uint(eB) % 32)
	*(*float64)(unsafe.Add(a, uint32(ez+eC+aO&65528)+8)) = eJ
	*(*uint8)(unsafe.Add(a, uint32(ez+eA+eC&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(eB) {
		goto s
	}
	lw = 0
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	if eD == lw {
		goto s
	}
	if uint32(d) < uint32(eD) {
		goto b5
	}
	lx = *(*int32)(unsafe.Add(a, _consts[2]))
	eE = int32(uint32(d) >> 5)
	eF = lx + eE&134217472 + eE&224
	hR = *(*int64)(unsafe.Add(a, uint32(eF)))
	hS = *(*int64)(unsafe.Add(a, uint32(eF)+16))
	if hR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(hS^-1) == 0 {
		goto s
	}
b5:
	ly = *(*int32)(unsafe.Add(a, _consts[3]))
	lz = 1
	*(*uint8)(unsafe.Add(a, uint32(ly+int32(uint32(d)>>9)))) = uint8(lz)
s:
	lB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lB == 0 {
		goto b6
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hY
b7:
	m.G0 = b + 1280
	return
ai:
	Fn2501(m, 42, 67560)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	s = base.I32_trunc_sat_f64_u(lD)
	goto ak
C:
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eO
	Fn1531(m, b+1264, b+1104, 87784, b+1088, 1310552, 1)
	a = m.M
	h3 = m.ExcPending
	if h3 == 0 {
		goto am
	}
a:
	return
an:
	g = base.I32_trunc_sat_f64_u(lE)
	goto ao
D:
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eV
	Fn1531(m, b+1264, b+1072, 72688, b+1056, 1310624, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto b
ar:
	h = bu
	goto as
E:
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e2
	Fn1531(m, b+1264, b+1040, 88376, b+1024, 1310696, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto t
av:
	d = bu
	goto aw
F:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e8
	Fn1531(m, b+1264, b+1008, 69792, b+992, 1310768, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto u
az:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = is
	goto aA
G:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fe
	Fn1531(m, b+1264, b+976, 105656, b+960, 1310840, 1)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto v
aC:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	y = iA
	goto aD
H:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fi
	Fn1531(m, b+1264, b+944, 90544, b+928, 1310912, 1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto aE
aF:
	i = base.I32_trunc_sat_f64_u(lG)
	goto aG
I:
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fp
	Fn1531(m, b+1264, b+912, 90520, b+896, 1310984, 1)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto w
aJ:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	A = iM
	goto aK
J:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fv
	Fn1531(m, b+1264, b+880, 67600, b+864, 1311056, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto x
aM:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	B = iU
	goto aN
K:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fB
	Fn1531(m, b+1264, b+848, 105264, b+832, 1311128, 1)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto y
aP:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	C = i2
	goto aQ
L:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fH
	Fn1531(m, b+1264, b+816, 4208, b+800, 1311200, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto z
aS:
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	D = ja
	goto aT
M:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fO
	Fn1531(m, b+1264, b+784, 90752, b+768, 1311272, 1)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto c
aV:
	E = base.I32_trunc_sat_f64_u(lI)
	goto aW
N:
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fT
	Fn1531(m, b+1264, b+752, 90768, b+736, 1311344, 1)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto aY
aZ:
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	G = jm
	goto a0
O:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fZ
	Fn1531(m, b+1264, b+704, 90712, b+688, 1311488, 1)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto d
a2:
	H = base.I32_trunc_sat_f64_u(lJ)
	goto a3
P:
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f4
	Fn1531(m, b+1264, b+672, 87720, b+656, 1311560, 1)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	goto a5
a6:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	J = jx
	goto a7
Q:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gb
	Fn1531(m, b+1264, b+640, 90568, b+624, 1311632, 1)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto e
a9:
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	K = jE
	goto ba
R:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gh
	Fn1531(m, b+1264, b+608, 90592, b+592, 1311704, 1)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto f
bc:
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	L = jL
	goto bd
S:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gn
	Fn1531(m, b+1264, b+576, 90696, b+560, 1311776, 1)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto g
bf:
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	N = jS
	goto bg
T:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gu
	Fn1531(m, b+1264, b+544, 90736, b+528, 1311848, 1)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto h
bi:
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	O = jZ
	goto bj
U:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gA
	Fn1531(m, b+1264, b+512, 94088, b+496, 1311920, 1)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto i
bl:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	P = j6
	goto bm
V:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gG
	Fn1531(m, b+1264, b+480, 88440, b+464, 1311992, 1)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto j
bo:
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	Q = kd
	goto bp
W:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gM
	Fn1531(m, b+1264, b+448, 90608, b+432, 1312064, 1)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto k
br:
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	R = kl
	goto bs
X:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gS
	Fn1531(m, b+1264, b+400, 90632, b+384, 1312136, 1)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto l
bu:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	S = kt
	goto bv
Y:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gY
	Fn1531(m, b+1264, b+352, 90672, b+336, 1312208, 1)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto m
bx:
	j = base.I32_trunc_sat_f64_u(lR)
	goto by
Z:
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g5
	Fn1531(m, b+1264, b+320, 99096, b+304, 1312280, 1)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto n
bB:
	k = base.I32_trunc_sat_f64_u(lT)
	goto bC
aa:
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hc
	Fn1531(m, b+1264, b+288, 91504, b+272, 1312352, 1)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto o
bF:
	l = base.I32_trunc_sat_f64_u(lV)
	goto bG
ab:
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hj
	Fn1531(m, b+1264, b+256, 91648, b+240, 1312424, 1)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	goto p
bJ:
	n = base.I32_trunc_sat_f64_u(lX)
	goto bK
ac:
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hq
	Fn1531(m, b+1264, b+224, 99488, b+208, 1312496, 1)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	goto q
bN:
	o = base.I32_trunc_sat_f64_u(lZ)
	goto bO
ad:
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hx
	Fn1531(m, b+1264, b+192, 99416, b+176, 1312568, 1)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto A
bR:
	Y = base.I32_trunc_sat_f64_u(ma)
	goto bS
ae:
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hC
	Fn1531(m, b+1264, b+160, 99392, b+144, 1312640, 1)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto bU
bV:
	p = base.I32_trunc_sat_f64_u(mb)
	goto bW
af:
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hJ
	Fn1531(m, b+1264, b+128, 100160, b+112, 1312712, 1)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto r
bZ:
	q = base.I32_trunc_sat_f64_u(md)
	goto b0
ag:
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hQ
	Fn1531(m, b+1264, b+96, 87736, b+80, 1312784, 1)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto B
b3:
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	ac = lu
	goto b4
ah:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hW
	Fn1531(m, b+1264, b+16, 105672, b, 1312856, 1)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto s
b6:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b7
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, au, av, c3, c4, aw, c5, c6, n, c7, c8, ax, ac, ay, ad, c9 int64
	var da, ae, db, dc, dd, de, az, t, df, dg, dh, di, aA, dj, dk, dl int64
	var dm, aB, o, dn, do, dp, dq, aC, dr, ds, dt, du, aD, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, af, ag, dH, dI, dJ, dK, dL int64
	var dM, dN, aE, dO, dP, dQ, dR, ah, dS, dT, dU, dV, dW, ai, dX, dY int64
	var dZ, d0, d1, d2, d3, aF, d4, d5, aG, aH, aI, aJ, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, aK, aL, aM, aN, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, aO, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, aP, aQ, eK, eL, aR, eM, eN int64
	var eO, aS, aT, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, aU, eZ, e0 int64
	var e1, aV, e2, e3, aW, aX, aY, aZ, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, a0, a1, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, a2, fo int64
	var fp, fq, fr, fs, ft, fu, fv, fw, a3, a4, a5, a6, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, a7, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, a8, gb, gc, gd, ge, gf, a9, gg, gh, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, ba, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, bb, bc, gJ, gK, gL, i, bd int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, be, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, bf int64
	var g7, b, d, bg, bh, aj, u, g8, g9, ha, hb, e, hc, v, bi, bj int32
	var hd, bk, he, bl, bm, hf, j, bn, hg, bo, hh, bp, bq, hi, hj, br int32
	var hk, bs, hl, bt, bu, hm, hn, w, ho, bv, hp, bw, bx, hq, hr, hs int32
	var ht, by, hu, hv, hw, bz, x, hx, y, ak, hy, bA, bB, bC, hz, bD int32
	var bE, bF, bG, al, z, hA, hB, hC, hD, r, hE, bH, A, bI, bJ, hF int32
	var k, hG, B, am, hH, bK, bL, bM, bN, hI, bO, hJ, bP, bQ, hK, hL int32
	var hM, bR, C, hN, D, an, hO, bS, bT, bU, hP, hQ, hR, bV, hS, bW int32
	var bX, hT, hU, bY, hV, hW, hX, hY, hZ, h0, h1, bZ, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, p, ib, E, b0, ic, id, ie, ig, ih, b1, ii int32
	var b2, b3, ao, F, ij, ik, il, im, G, in, io, H, b4, b5, b6, I int32
	var ip, iq, b7, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, J, iC int32
	var s, b8, iD, iE, iF, iG, iH, iI, b9, iJ, ca, cb, ap, K, iK, iL int32
	var iM, iN, L, iO, iP, N, cc, cd, ce, f, iQ, cf, iR, iS, iT, iU int32
	var cg, iV, ch, ci, aq, O, iW, iX, iY, iZ, P, i0, i1, Q, cj, ck int32
	var cl, g, i2, cm, i3, i4, i5, i6, R, i7, S, cn, i8, i9, ja, co int32
	var jb, cp, cq, ar, T, jc, jd, je, jf, U, jg, jh, V, cr, cs, ct int32
	var h, ji, cu, jj, jk, jl, jm, cv, W, jn, X, as, jo, cw, cx, cy int32
	var jp, jq, cz, cA, jr, js, jt, ju, jv, jw, cB, l, jx, Y, at, jy int32
	var cC, cD, cE, cF, jz, cG, jA, cH, cI, jB, jC, jD, jE, jF int32
	var cJ, cK, Z, cL, cM, cN, aa, cO, cP, cQ, q, jG, jH, jI, cR, jJ float64
	var jK, jL, jM, jN, jO, cS, cT, cU, jP, cV, cW, cX, cY, cZ, c0, jQ float64
	var c1, c2, jR, jS, ab, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 float64
	var j4, j5, j6, j7, j8, j9, ka, kb float64
	_ = js
	c = 0
	g7 = m.G0
	b = g7 - 2096
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[5]))))
	aj = bg * 12
	u = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	if uint32(g8) <= uint32(u) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6]))) = u + bh
	g9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ha = 37
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(u)>>4)))) = uint8(ha)
	e = u
C:
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hc+e))) = l1
	v = e + 32
	bi = 0
D:
	bj = 0
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = hd + v
	*(*uint8)(unsafe.Add(a, uint32(bk+-16))) = uint8(bj)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(bk+-24))) = au
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = he + v
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(bl+-8))) = au
	bm = bi + 2
	if 4 != bm {
		v = v + 32
		bi = bm
		goto D
	}
	hf = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hf+e)+4)) = 4
	j = d + e
	cJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = cJ
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(av)
	bn = base.I32_wrap_i64(av)
	if uint32(bn) < 3 {
		goto e
	}
	hg = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	if bo == hg {
		goto e
	}
	if uint32(e) < uint32(bo) {
		goto E
	}
	hh = *(*int32)(unsafe.Add(a, _consts[2]))
	bp = int32(uint32(e) >> 5)
	bq = hh + bp&134217472 + bp&224
	c3 = *(*int64)(unsafe.Add(a, uint32(bq)))
	c4 = *(*int64)(unsafe.Add(a, uint32(bq)+16))
	if c3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(c4^-1) == 0 {
		goto e
	}
E:
	hi = *(*int32)(unsafe.Add(a, _consts[3]))
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(e)>>9)))) = uint8(hj)
e:
	cK = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = cK
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(aw)
	br = base.I32_wrap_i64(aw)
	if uint32(br) < 3 {
		goto f
	}
	hk = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	if bs == hk {
		goto f
	}
	if uint32(e) < uint32(bs) {
		goto F
	}
	hl = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = int32(uint32(e) >> 5)
	bu = hl + bt&134217472 + bt&224
	c5 = *(*int64)(unsafe.Add(a, uint32(bu)))
	c6 = *(*int64)(unsafe.Add(a, uint32(bu)+16))
	if c5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(c6^-1) == 0 {
		goto f
	}
F:
	hm = *(*int32)(unsafe.Add(a, _consts[3]))
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(hm+int32(uint32(e)>>9)))) = uint8(hn)
f:
	Z = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = Z
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+64)) = uint8(n)
	w = base.I32_wrap_i64(n)
	if uint32(w) < 3 {
		goto G
	}
	ho = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	if bv == ho {
		goto l
	}
	if uint32(e) < uint32(bv) {
		goto H
	}
	hp = *(*int32)(unsafe.Add(a, _consts[2]))
	bw = int32(uint32(e) >> 5)
	bx = hp + bw&134217472 + bw&224
	c7 = *(*int64)(unsafe.Add(a, uint32(bx)))
	c8 = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if c7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(c8^-1) == 0 {
		goto l
	}
H:
	hq = *(*int32)(unsafe.Add(a, _consts[3]))
	hr = 1
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(e)>>9)))) = uint8(hr)
l:
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ax
I:
	ad = 7
	cL = float64(0)
	if base.B2i32(n != ad)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 1 {
		o = ad
		q = cL
		goto b
	}
	if w == 2 {
		o = ad
		q = cL
		goto b
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = da
	Fn2612(m, b+2040, b+1528, 87536, 1284416)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ae
	db = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = db
	if 1 < uint64(ae+-1) {
		goto J
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto g
	}
m:
	de = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = de
	az = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = az
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	t = az & 4294967295
	if t == 7 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 4607182418800017408
L:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dg
	Fn2612(m, b+1992, b+1496, 87552, 1284488)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = di
M:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	if 1 < uint64(aA+-1) {
		goto N
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		o = t
		q = aa
		goto b
	}
O:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hw == 0 {
		goto P
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
h:
	m.G0 = b + 2096
	return
B:
	hb = Fn2503(m, bh, 37)
	a = m.M
	e = hb
	goto C
Q:
	Fn2501(m, 42, 67560)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bz = 0
	jG = *(*float64)(unsafe.Add(a, uint32(l3)))
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dn == 7 {
		goto R
	}
	x = bz
S:
	if x == 0 {
		y = bz
		goto T
	}
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(d+x)+6)))
	y = hx
T:
	if y == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+y<<2&28)+uint32(_consts[45])))
	if int32(uint32(ak)>>16) != y {
		goto n
	}
	hy = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	bA = d + hy
	bB = ak & 65535
	bC = bB << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = do
	jH = *(*float64)(unsafe.Add(a, uint32(bA+bC+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = jH
U:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aC
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = dr
	if base.I32_wrap_i64(aC) == 7 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 0
o:
	bR = 0
	jL = *(*float64)(unsafe.Add(a, uint32(l3)))
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dD == 7 {
		goto W
	}
	C = bR
X:
	if C == 0 {
		D = bR
		goto Y
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(d+C)+6)))
	D = hN
Y:
	if D == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+D<<2&28)+uint32(_consts[46])))
	if int32(uint32(an)>>16) != D {
		goto p
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d+C)+12))
	bS = d + hO
	bT = an & 65535
	bU = bT << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dE
	jM = *(*float64)(unsafe.Add(a, uint32(bS+bU+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = jM
Z:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ag
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dM
	Fn793(m, b+1784, b, b+1400, b+1384, b+1368, b+1352)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	if dN != 1 {
		goto q
	}
	jN = *(*float64)(unsafe.Add(a, uint32(b)+1784))
	if base.F64_ne(jN, float64(-1)) != 0 {
		goto q
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aE)
	jO = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = jO
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto i
	}
	hR = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	if bV == hR {
		goto i
	}
	if uint32(e) < uint32(bV) {
		goto aa
	}
	hS = *(*int32)(unsafe.Add(a, _consts[2]))
	bW = int32(uint32(e) >> 5)
	bX = hS + bW&134217472 + bW&224
	dO = *(*int64)(unsafe.Add(a, uint32(bX)))
	dP = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	if dO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(dP^-1) == 0 {
		goto i
	}
aa:
	hT = *(*int32)(unsafe.Add(a, _consts[3]))
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(hT+int32(uint32(e)>>9)))) = uint8(hU)
i:
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dR
	if n != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 0
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ah
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dS
	if 1 < uint64(ah+-1) {
		goto ac
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto s
	}
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ai
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dX
	if 1 < uint64(ai+-1) {
		goto ad
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2024))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto t
	}
k:
	if base.I32_wrap_i64(o) == 7 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 4607182418800017408
af:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d1
	Fn2612(m, b+2024, b+1288, 82144, 1285352)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+2032))
	if h3 != 6 {
		goto ag
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d3
	Fn1507(m, b+1768, b+1160)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	if 1 < uint64(aF+-1) {
		goto ah
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1768))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto u
	}
v:
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	p = Fn2481(m, ia, 72)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	E = d + p
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p + 16
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ev
	Fn2575(m, p, b0, b+1016)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ex
	Fn2575(m, p, 1, b+1000)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ez
	Fn2575(m, p, 2, b+984)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 3
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(p)
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eC
	Fn1138(m, b+2080, b+968, b+952, b+936)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eG
ai:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eI
aj:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eJ
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aQ
	Fn2612(m, b+1976, b+920, 82112, 1285496)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eL
	b1 = b + 1912
	ii = 2
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[5]))))
	ao = b2 * 12
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[6])))
	ij = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	if uint32(ij) <= uint32(F) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[6]))) = F + b3
	ik = *(*int32)(unsafe.Add(a, _consts[8]))
	il = 7
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(F)>>4)))) = uint8(il)
	G = F
al:
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_convert_i32_u(G)
	in = 0
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	H = io + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(ii)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(in)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	b4 = G + 16
	b5 = 2147483647
	if uint32(b4) < uint32(b5) {
		goto am
	}
	b6 = b5
an:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b6
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	I = d + base.I32_trunc_sat_f64_u(jQ)
	ip = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 4607182418800017408
	iq = 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(iq)
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if b7 != 0 {
		goto ao
	}
	ir = Fn2581(m, 103232)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1736)) = base.F64_convert_i32_u(ir)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eO
	Fn1456(m, b+2080, b+904, 1066832, b+888)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
ap:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aS
	aT = 4680756239372648448
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aT
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eW
	Fn2439(m, b+2080, b+872, b+856, b+840, b+824, b+808)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eY
	Fn2612(m, b+2080, b+792, 82144, 1285568)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aU
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eZ
	if base.I32_wrap_i64(aU) != 6 {
		goto aq
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e1
	Fn1507(m, b+1704, b+680)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	if 1 < uint64(aV+-1) {
		goto ar
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto w
	}
x:
	iB = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	J = Fn2481(m, iB, 72)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	s = d + J
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = -536561674267088
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J + 16
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fn
	Fn2575(m, J, b8, b+552)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = base.F64_convert_i32_u(J)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fs
	Fn1138(m, b+2080, b+536, b+520, b+504)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
as:
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ft
	*(*float64)(unsafe.Add(a, uint32(b)+1880)) = jR
at:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fu
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1880))
	ab = jS
au:
	fv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fw
	Fn794(m, b+2064, b+488)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+1968))
	if iG != 72 {
		goto av
	}
	jT = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	iH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jT))+12))
	if iH == 0 {
		goto aw
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	Fn2612(m, b+2080, b+376, 68512, 1285712)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a5
	fx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	b9 = b + 1864
	iJ = 5
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[5]))))
	ap = ca * 12
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	iK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[7])))
	if uint32(iK) <= uint32(K) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6]))) = K + cb
	iL = *(*int32)(unsafe.Add(a, _consts[8]))
	iM = 7
	*(*uint8)(unsafe.Add(a, uint32(iL+int32(uint32(K)>>4)))) = uint8(iM)
	L = K
ay:
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_convert_i32_u(L)
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	N = iP + L
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(iJ)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(iO)
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 65536
	cc = L + 16
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto az
	}
	ce = cd
aA:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ce
	jU = *(*float64)(unsafe.Add(a, uint32(b)+1864))
	f = d + base.I32_trunc_sat_f64_u(jU)
	jV = *(*float64)(unsafe.Add(a, uint32(b)+1928))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = jV
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(fG)
	jW = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = jW
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(fH)
	jX = *(*float64)(unsafe.Add(a, uint32(b)+1896))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = jX
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fI)
	jY = *(*float64)(unsafe.Add(a, uint32(b)+1880))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = jY
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fF)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = ab
	iQ = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(iQ)
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if cf != 0 {
		goto aB
	}
	iR = Fn2581(m, 103272)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = base.F64_convert_i32_u(iR)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fM
	Fn1456(m, b+2080, b+360, 1066904, b+344)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
aC:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fS
	Fn1682(m, b+2080, b+328, b+312, b+296)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fU
aD:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gm
aE:
	cv = 0
	j7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gF == 7 {
		goto aF
	}
	W = cv
aG:
	if W == 0 {
		X = cv
		goto aH
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(d+W)+6)))
	X = jn
aH:
	if X == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+X<<2&28)+uint32(_consts[50])))
	if int32(uint32(as)>>16) != X {
		goto y
	}
	jo = *(*int32)(unsafe.Add(a, uint32(d+W)+12))
	cw = d + jo
	cx = as & 65535
	cy = cx << 3
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(cw+cx+cy&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gG
	j8 = *(*float64)(unsafe.Add(a, uint32(cw+cy+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = j8
aI:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn2612(m, b+2080, b+184, 87840, 1285928)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 37
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+2008)) = base.F64_convert_i32_u(cz)
	cA = d + cz
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[51]))))
	j9 = *(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1992)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gL
	jr = *(*int32)(unsafe.Add(a, _consts[53]))
	js = Fn2579(m, jr+136, e)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i
	ju = *(*int32)(unsafe.Add(a, uint32(j)))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gX
	Fn778(m, b+2080, b+168, ju, b+152, b+136, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
q:
	jw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jw == 0 {
		goto Q
	}
	cB = 0
	ka = *(*float64)(unsafe.Add(a, uint32(l3)))
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gY == 7 {
		goto aJ
	}
	l = cB
aK:
	if l == 0 {
		Y = cB
		goto aL
	}
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	Y = jx
aL:
	if Y == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+Y<<2&28)+uint32(_consts[54])))
	if int32(uint32(at)>>16) != Y {
		goto z
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	jy = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	cC = d + jy
	cD = at & 65535
	cE = 3
	cF = cD << (uint(cE) % 32)
	kb = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	*(*float64)(unsafe.Add(a, uint32(cC+cF+at&65528)+8)) = kb
	*(*uint8)(unsafe.Add(a, uint32(cC+cD+cF&524224))) = uint8(be)
	if uint32(base.I32_wrap_i64(be)) < uint32(cE) {
		goto c
	}
	jz = 0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	if cG == jz {
		goto c
	}
	if uint32(l) < uint32(cG) {
		goto aM
	}
	jA = *(*int32)(unsafe.Add(a, _consts[2]))
	cH = int32(uint32(l) >> 5)
	cI = jA + cH&134217472 + cH&224
	gZ = *(*int64)(unsafe.Add(a, uint32(cI)))
	g0 = *(*int64)(unsafe.Add(a, uint32(cI)+16))
	if gZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(g0^-1) == 0 {
		goto c
	}
aM:
	jB = *(*int32)(unsafe.Add(a, _consts[3]))
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(jB+int32(uint32(l)>>9)))) = uint8(jC)
c:
	jE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jE == 0 {
		goto aN
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g6
	goto h
G:
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ac
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ac
	if base.B2i32(n == ay) == 0 {
		goto I
	}
	o = ac
	q = float64(0)
	goto b
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 0
	goto m
J:
	if ae == 0 {
		goto g
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dd
	ht = Fn2487(m, b+1512)
	a = m.M
	if ht != 0 {
		goto m
	}
	goto g
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 2
	by = base.I32_trunc_sat_f64_u(aa)
	if by != 0 {
		goto aO
	}
	cO = float64(0)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+2008)) = cO
	if by == 0 {
		goto M
	}
	goto L
aO:
	cO = float64(1)
	goto aP
N:
	if aA == 0 {
		o = t
		q = aa
		goto b
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dk
	hv = Fn2487(m, b+1480)
	a = m.M
	if hv == 0 {
		o = t
		q = aa
		goto b
	}
	goto O
P:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto h
R:
	x = base.I32_trunc_sat_f64_u(jG)
	goto S
n:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dq
	Fn1525(m, b+2080, b+1464, 91784, 1284560)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto U
aQ:
	Fn2501(m, 42, 67560)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 2
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	bD = base.I32_trunc_sat_f64_u(jI)
	if bD != 0 {
		goto aR
	}
	cR = float64(1)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+2024)) = cR
	if bD != 0 {
		goto o
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dt
	bE = 0
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[5]))))
	al = bF * 12
	z = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	hA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	if uint32(hA) <= uint32(z) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6]))) = z + bG
	hB = *(*int32)(unsafe.Add(a, _consts[8]))
	hC = 72
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(z)>>4)))) = uint8(hC)
	r = z
aU:
	hE = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	A = bH + r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = hE
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	bI = r + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	base.MemoryFill(m, bH+bI, int32(0), int32(32))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(d+r))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1992)) = base.F64_convert_i32_u(r)
	hF = *(*int32)(unsafe.Add(a, uint32(b)+2016))
	if hF == bJ {
		goto aQ
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if du == 7 {
		goto aV
	}
	k = 0
aW:
	if k == 0 {
		B = bE
		goto aX
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	B = hG
aX:
	if B == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+B<<2&28)+uint32(_consts[56])))
	if int32(uint32(am)>>16) != B {
		goto A
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	hH = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	bK = d + hH
	bL = am & 65535
	bM = 3
	bN = bL << (uint(bM) % 32)
	jK = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	*(*float64)(unsafe.Add(a, uint32(bK+bN+am&65528)+8)) = jK
	*(*uint8)(unsafe.Add(a, uint32(bK+bL+bN&524224))) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < uint32(bM) {
		goto d
	}
	hI = 0
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	if bO == hI {
		goto d
	}
	if uint32(k) < uint32(bO) {
		goto aY
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[2]))
	bP = int32(uint32(k) >> 5)
	bQ = hJ + bP&134217472 + bP&224
	dv = *(*int64)(unsafe.Add(a, uint32(bQ)))
	dw = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	if dv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(dw^-1) == 0 {
		goto d
	}
aY:
	hK = *(*int32)(unsafe.Add(a, _consts[3]))
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(hK+int32(uint32(k)>>9)))) = uint8(hL)
d:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dC
	goto o
aR:
	cR = float64(0)
	goto aS
aT:
	hD = Fn2503(m, bG, 72)
	a = m.M
	r = hD
	goto aU
aV:
	k = base.I32_trunc_sat_f64_u(jJ)
	goto aW
A:
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dA
	Fn1531(m, b+2080, b+1448, 91784, b+1432, 1284632, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto d
W:
	C = base.I32_trunc_sat_f64_u(jL)
	goto X
p:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dG
	Fn1525(m, b+2080, b+1416, 91784, 1284704)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto Z
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	bY = base.B2i32(n != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = base.F64_convert_i32_u(bY)
	if bY != 1 {
		goto r
	}
	if w != 2 {
		goto aZ
	}
	cS = float64(0)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = cS
	goto r
aZ:
	cS = float64(1)
	goto a0
s:
	dV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dW
	Fn2612(m, b+2008, b+1320, 91832, 1285064)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 2
	hX = *(*int32)(unsafe.Add(a, uint32(b)+2016))
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+2024)) = base.F64_convert_i32_u(base.B2i32(hX == 2) & base.B2i32(base.I32_trunc_sat_f64_u(jP) == 1))
	goto j
ac:
	if ah == 0 {
		goto j
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dU
	hV = Fn2487(m, b+1336)
	a = m.M
	if hV == 0 {
		goto j
	}
	goto s
t:
	hZ = *(*int32)(unsafe.Add(a, _consts[53]))
	h0 = Fn2579(m, hZ+739, e)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(h0)
	goto k
ad:
	if ai == 0 {
		goto k
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dZ
	hY = Fn2487(m, b+1304)
	a = m.M
	if hY == 0 {
		goto k
	}
	goto t
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 2
	cX = float64(0)
	bZ = base.I32_trunc_sat_f64_u(q)
	if bZ != 0 {
		goto a1
	}
	cY = cX
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = cY
	if bZ == 0 {
		ab = cX
		goto au
	}
	goto af
a1:
	cY = float64(1)
	goto a2
ag:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aK
	Fn2612(m, b+1896, b+1272, 69336, 1477304)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aN
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aM
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = er
	Fn2440(m, b+2080, b+1256, b+1240, b+1224, b+1208, b+1192, b+1176)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = et
	goto aj
u:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aG
	Fn2612(m, b+1928, b+1128, 69336, 1285424)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aJ
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aI
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ef
	Fn2440(m, b+2080, b+1112, b+1096, b+1080, b+1064, b+1048, b+1032)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eh
	goto ai
ah:
	if aF == 0 {
		goto v
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d5
	h4 = Fn2487(m, b+1144)
	a = m.M
	if h4 == 0 {
		goto v
	}
	goto u
ak:
	im = Fn2503(m, b3, 7)
	a = m.M
	G = im
	goto al
am:
	b6 = b4
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(b7)
	goto ap
aq:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fd
	Fn2612(m, b+1816, b+776, 69336, 1477376)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a0
	a1 = 4680756239372648448
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fl
	Fn2439(m, b+1880, b+760, b+744, b+728, b+712, b+696)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto at
w:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	Fn2612(m, b+1848, b+648, 69336, 1285640)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	aY = 4680756239372648448
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fb
	Fn2439(m, b+2080, b+632, b+616, b+600, b+584, b+568)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto as
ar:
	if aV == 0 {
		goto x
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e3
	iw = Fn2487(m, b+664)
	a = m.M
	if iw == 0 {
		goto x
	}
	goto w
av:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gp
	Fn2612(m, b+2080, b+472, 68512, 1477448)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gr
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+1944))
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	co = b + 1800
	jb = 5
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[5]))))
	ar = cp * 12
	T = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	jc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	if uint32(jc) <= uint32(T) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))) = T + cq
	jd = *(*int32)(unsafe.Add(a, _consts[8]))
	je = 7
	*(*uint8)(unsafe.Add(a, uint32(jd+int32(uint32(T)>>4)))) = uint8(je)
	U = T
a4:
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(co))) = base.F64_convert_i32_u(U)
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	V = jh + U
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(jb)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(jg)
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65536
	cr = U + 16
	cs = 2147483647
	if uint32(cr) < uint32(cs) {
		goto a5
	}
	ct = cs
a6:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ct
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1800))
	h = d + base.I32_trunc_sat_f64_u(j6)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(gt)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(gs)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = cK
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = cJ
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = Z
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = j5
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ab
	ji = 5
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ji)
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if cu != 0 {
		goto a7
	}
	jj = Fn2581(m, 112256)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(jj)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gw
	Fn1456(m, b+2080, b+456, 1285784, b+440)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
a8:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gC
	Fn1682(m, b+2080, b+424, b+408, b+392)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gE
	goto aE
aw:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fW
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = ab
	fX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f3
	cg = b + 2080
	iV = 5
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<1)+uint32(_consts[5]))))
	aq = ch * 12
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	iW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	if uint32(iW) <= uint32(O) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6]))) = O + ci
	iX = *(*int32)(unsafe.Add(a, _consts[8]))
	iY = 7
	*(*uint8)(unsafe.Add(a, uint32(iX+int32(uint32(O)>>4)))) = uint8(iY)
	P = O
ba:
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_convert_i32_u(P)
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = i1 + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(iV)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(i0)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	cj = P + 16
	ck = 2147483647
	if uint32(cj) < uint32(ck) {
		goto bb
	}
	cl = ck
bc:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cl
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f5
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+1896))
	g = d + base.I32_trunc_sat_f64_u(jZ)
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2008))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = j0
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(f6)
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+1992))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = j1
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(f7)
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+1976))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = j2
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(f8)
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+1928))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = j3
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(f9)
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+1912))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = j4
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ga)
	i2 = 5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(i2)
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if cm != 0 {
		goto bd
	}
	i3 = Fn2581(m, 103328)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = base.F64_convert_i32_u(i3)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gd
	Fn1456(m, b+2080, b+280, 1066976, b+264)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
be:
	i6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	R = Fn2481(m, i6, 72)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	S = d + R
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R + 16
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	Fn2575(m, R, cn, b+248)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1608)) = base.F64_convert_i32_u(R)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gi
	Fn1136(m, b+2080, b+232, b+216)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gk
	goto aD
ax:
	iN = Fn2503(m, cb, 7)
	a = m.M
	L = iN
	goto ay
az:
	ce = cc
	goto aA
aB:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(cf)
	goto aC
a9:
	iZ = Fn2503(m, ci, 7)
	a = m.M
	P = iZ
	goto ba
bb:
	cl = cj
	goto bc
bd:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cm)
	goto be
a3:
	jf = Fn2503(m, cq, 7)
	a = m.M
	U = jf
	goto a4
a5:
	ct = cr
	goto a6
a7:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(cu)
	goto a8
aF:
	W = base.I32_trunc_sat_f64_u(j7)
	goto aG
y:
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gI
	Fn1525(m, b+2080, b+200, 98544, 1285856)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto aI
aJ:
	l = base.I32_trunc_sat_f64_u(ka)
	goto aK
z:
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g4
	Fn1531(m, b+2080, b+24, 91784, b+8, 1286072, 1)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto c
aN:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto h
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, ah, ai, cB, cC, cD, cE, cF, cG, cH, cI, aj, ak, cJ, cK, K int64
	var cL, cM, al, r, am, an, cN, cO, cP, cQ, cR, ao, ap, cS, cT, aq int64
	var ar, cU, cV, as, cW, cX, cY, cZ, c0, at, au, c1, c2, av, aw, c3 int64
	var c4, ax, ay, c5, c6, az, aA, c7, c8, aB, aC, c9, da, aD, aE, db int64
	var dc, dd, de, L, df, dg, dh, N, di, aF, dj, dk, dl, dm, aG, dn int64
	var do, dp, dq, aH, dr, ds, dt, du, dv, dw, dx, dy, dz, aI, aJ, dA int64
	var dB, dC, dD, dE, dF, aK, aL, dG, dH, aM, aN, aO, dI, dJ, aP, aQ int64
	var dK, dL, O, aR, aS, aT, dM, dN, dO, dP, aU, dQ, dR, aV, aW, dS int64
	var dT, dU, dV, aX, aY, dW, dX, dY, dZ, aZ, a0, d0, d1, a1, d2, d3 int64
	var d4, d5, d6, d7, d8, a2, a3, d9, ea, eb, ec, ed, ee, a4, a5, o int64
	var a6, a7, a8, ef, k, eg, eh, ei, ej, a9, ba, bb, ek, el, em, en int64
	var bc, eo, ep, eq, bd, er, es, P, et, be, eu, ev, ew, ex, F, ey int64
	var ez, bf, s, bg, bh, eA, eB, eC, eD, eE, bi, bj, eF, eG, bk, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, bl, t, bm, bn, eS, eT int64
	var eU, eV, eW, eX, eY, bo, u, bp, bq, eZ, e0, e1, e2, e3, e4, br int64
	var Q, e5, e6, e7, e8, e9, fa, fb, fc, fd, bs, bt, fe, ff, fg, fh int64
	var fi, fj, bu, fk, fl, fm, fn, fo, R, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, fy, fz, fA, S, T, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, bv, bw, bx int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, by, bz, bA int64
	var ga, gb, bB, bC, bD, p, bE, bF, bG, gc, l, gd, ge, gf, gg int64
	var gh, b, n, gi, c, j, gj, gk, gl, bH, gm, gn, gp, gq, bI, gr int32
	var U, v, gs, gt, f, bJ, V, gu, gv, gw, bK, bL, gx, gy, bM, gz int32
	var gA, bN, gB, gC, gD, bO, gE, bP, gF, gG, gH, gI, bQ, gJ, gK, gL int32
	var bR, gM, gN, gO, bS, gP, gQ, gR, gS, bT, gT, bU, gU, gV, gW, gX int32
	var B, w, gY, q, bV, bW, gZ, C, g0, g1, g2, bX, g3, g4, g5, g6 int32
	var d, x, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, W int32
	var hk, hl, bY, hm, bZ, b0, b1, X, G, hn, ho, hp, D, H, b2, hq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, b3, y, hA, hB, g, b4, Y int32
	var hC, hD, hE, b5, hF, Z, b6, hG, hH, b7, z, hI, hJ, h, b8, aa int32
	var hK, hL, hM, b9, hN, A, hO, hP, i, ca, ab, hQ, hR, hS, cb, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, cc, cd, ce, ac, I, ic, id, ie, E, J, cf, ig, ih, ii int32
	var ij int32
	var ik, il, im, in, cg, io, ip, iq, ir, is, it, iu, iv, iw, ix, ch float64
	var iy, ci, iz, cj, ck, cl, cm, iA, iB, iC, cn, co, iD, ad, iE, iF float64
	var cp, cq, ae, cr, cs, ct, cu, iG, iH, iI, cv, af, iJ, iK, cw, cx float64
	var iL, cy, cz, iM, iN, ag, cA, iO, iP, iQ, iR float64
	e = 0
	gh = m.G0
	b = gh - 3168
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if n|128 == 195 {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, _consts[0]))
	d = gi
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	ci = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = ci
	x = d + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(x)+816)))
	iz = *(*float64)(unsafe.Add(a, uint32(x)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aR
	Fn2612(m, b+3056, b+1104, 67016, 1472192)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aT
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dP
	Fn1682(m, b+3104, b+1088, b+1072, b+1056)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(aU+-1) {
		goto E
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto j
	}
b:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	m.G0 = b + 3168
	return
k:
	cc = 72
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[5]))))
	ac = cd * 12
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	ic = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	if uint32(ic) <= uint32(I) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6]))) = I + ce
	id = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(id+int32(uint32(I)>>4)))) = uint8(cc)
	E = I
G:
	J = c + E
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = E + 16
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = cf
	bC = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bC
	Fn2574(m, E, cf, b+1344)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = p
	bE = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = p
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(E)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bG
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gc
	Fn776(m, b+3120, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = l
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ge
	Fn984(m, b+2656, b+1264, b+1248, b+1232, b+1216)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gg
	Fn2499(m, b+1200)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if by == 0 {
		goto b
	}
	if by != 7 {
		goto I
	}
	iR = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(iR) == 0 {
		goto b
	}
I:
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bz
	bA = 4680884332477284352
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bz
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gb
	Fn278(m, b+3152, l1, b+1872, b+1856)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto b
l:
	h4 = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+912)) = uint8(h4)
	*(*int64)(unsafe.Add(a, uint32(x)+904)) = 4607182418800017408
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fM
	Fn1090(m, b+3152, b+192, b+176)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto J
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fS
	Fn1685(m, b+3152, b+32, b+16, b)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto b
p:
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ba
	bb = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bb
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	em = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = en
	Fn1709(m, l7, b+848, b+832, b+816)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ci
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(x)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bc
	iC = *(*float64)(unsafe.Add(a, uint32(x)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = iC
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	Fn1683(m, b+3040, b+800, b+784)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(bd+-1) {
		goto K
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) != 1 {
		goto m
	}
q:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	et = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(l3))) = et
	if P == 0 {
		goto L
	}
	if P != 7 {
		goto r
	}
	iD = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(iD) != 0 {
		goto r
	}
L:
	be = 7
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	Z = 7
	bi = be
	cq = float64(0)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	if Z == 6 {
		goto N
	}
	ae = float64(0)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ae
	if Z != 6 {
		goto P
	}
	cr = float64(0)
Q:
	b6 = 0
	bj = bi
	cs = ae
	ct = cr
	cu = cq
R:
	if base.F64_eq(cs, float64(0)) != 0 {
		goto S
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eG
	Fn2612(m, b+3152, b+688, 82144, 1203128)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = iG
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bk
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP
	Fn2439(m, b+3152, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if b7 != 33 {
		goto T
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR
	z = b + 2288
	hI = 0
	hJ = m.G0
	h = hJ - 48
	m.G0 = h
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	iH = *(*float64)(unsafe.Add(a, uint32(b+592)))
	aa = b8 + base.I32_trunc_sat_f64_u(iH)
	hK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hK == hI {
		goto U
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if hL != 0 {
		goto V
	}
U:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bl
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bl
f:
	bn = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bn
	eS = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eS
	b9 = base.I32_wrap_i64(bn)
	if b9 == 33 {
		goto W
	}
	if b9 != 6 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665034322607079424
s:
	m.G0 = h + 48
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eW
	hN = Fn2593(m, b+576, 7560, 8)
	a = m.M
	af = base.F64_convert_i32_s(hN)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = af
	if base.F64_eq(af, float64(0)) != 0 {
		goto l
	}
	if b6 == 0 {
		cx = ct
		goto Z
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eY
	A = b + 2272
	hO = 0
	hP = m.G0
	i = hP - 48
	m.G0 = i
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	iJ = *(*float64)(unsafe.Add(a, uint32(b+560)))
	ab = ca + base.I32_trunc_sat_f64_u(iJ)
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if hQ == hO {
		goto aa
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if hR != 0 {
		goto ab
	}
aa:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bo
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bo
g:
	bq = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bq
	eZ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eZ
	cb = base.I32_wrap_i64(bq)
	if cb == 33 {
		goto ac
	}
	if cb != 6 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665034322607079424
t:
	m.G0 = i + 48
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e3
	hT = Fn2593(m, b+544, 7560, 8)
	a = m.M
	if hT != 0 {
		goto ae
	}
	cw = float64(1)
af:
	cx = cw
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = cx
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = e4
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = br
	iL = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.F64_eq(iL, float64(0)) != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(bj) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cu) != 0))
ag:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Q
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = e5
	if 1 < uint64(Q+-1) {
		goto ah
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto u
	}
e:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fA
	Fn2612(m, b+3152, b+288, 82112, 1203344)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fI
	Fn2439(m, b+3152, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto b
n:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = a9
	goto p
ai:
	Fn2501(m, 42, 67560)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2501(m, 42, 67560)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bZ = 72
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<1)+uint32(_consts[5]))))
	X = b0 * 12
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	hn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	if uint32(hn) <= uint32(G) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = G + b1
	ho = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ho+int32(uint32(G)>>4)))) = uint8(bZ)
	D = G
al:
	H = c + D
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = D + 16
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = b2
	a4 = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a4
	Fn2574(m, D, b2, b+1584)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = o
	a6 = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = o
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(D)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a8
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ef
	Fn776(m, b+3120, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eh
	Fn984(m, b+2512, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ej
	Fn2499(m, b+1440)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = c + l1
	hm = 2
	*(*uint8)(unsafe.Add(a, uint32(bY)+912)) = uint8(hm)
	*(*int64)(unsafe.Add(a, uint32(bY)+904)) = 4607182418800017408
	goto b
am:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a2
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ea
	Fn1168(m, b+3104, b+1808, b+1792)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ee
	Fn824(m, b+3152, b+1776, b+1760)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto d
D:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ik = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = c + base.I32_trunc_sat_f64_u(ik)
	gj = *(*int32)(unsafe.Add(a, uint32(j)))
	switch gj + -3 {
	case 0:
		goto an
	default:
		d = c
		goto c
	case 2:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	case 8:
		goto as
	case 20:
		goto at
	case 21:
		goto au
	case 27:
		goto av
	}
aw:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aP
	aQ = 4681069050430750720
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aQ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aP
	g6 = Fn2594(m, b+1904, b+1888)
	a = m.M
	if g6 != 0 {
		goto H
	}
	d = c
	goto c
ax:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aK
	aL = 4681115229919117312
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aL
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aK
	g4 = Fn2594(m, b+1968, b+1952)
	a = m.M
	if g4 == 0 {
		d = c
		goto c
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aM == 0 {
		goto b
	}
	if aM != 7 {
		goto ay
	}
	iy = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto b
	}
ay:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aN
	aO = 4681222982058639360
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aN
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dJ
	Fn278(m, b+3152, l1, b+1936, b+1920)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b
az:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aI
	aJ = 4679511592210006016
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aJ
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aI
	g2 = Fn2594(m, b+1840, b+1824)
	a = m.M
	if g2 == 0 {
		d = c
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bX&-129 != 67 {
		goto aA
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dF
	Fn824(m, b+3152, b+1744, b+1728)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto d
w:
	aD = 4681378013198155776
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aE
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aE
	Fn1090(m, b+3152, b+1648, b+1632)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_eq(iq, float64(0)) != 0 {
		goto k
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = de
	Fn2612(m, b+3136, b+1616, 96648, 1202768)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = L
	df = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = df
	if L == 0 {
		goto d
	}
	if L != 7 {
		goto aB
	}
	ir = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ir) == 0 {
		goto d
	}
aB:
	dg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dh
	Fn2612(m, b+3152, b+1600, 69488, 1202840)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = N
	di = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = di
	if N == 0 {
		goto aC
	}
	if N != 7 {
		goto v
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.I32_trunc_sat_f64_u(is) != 0 {
		goto v
	}
aC:
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if aF == 0 {
		goto x
	}
	if aF != 7 {
		goto aD
	}
	it = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(it) == 0 {
		goto x
	}
aD:
	dj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dk
	Fn2612(m, b+3120, b+1424, 96648, 1202912)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dm
aE:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dq
	B = b + 1408
	w = b + 1392
	gY = m.G0
	q = gY - 32
	m.G0 = q
	aH = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if aH != 1 {
		goto aF
	}
	dr = *(*int64)(unsafe.Add(a, uint32(w)+8))
	iu = *(*float64)(unsafe.Add(a, uint32(B)))
	iv = *(*float64)(unsafe.Add(a, uint32(w)))
	C = base.B2i32(dr == 1) & base.F64_eq(iu, iv)
o:
	m.G0 = q + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 2
	if C != 0 {
		goto aG
	}
	ch = float64(1)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ch
	if C != 0 {
		goto d
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g0 == 0 {
		goto aj
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dz
	Fn1531(m, b+3104, b+1376, 92344, b+1360, 1202984, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto d
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	bU = base.B2i32(uint32(U&-5) < 3) | base.B2i32(U&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(bU)
	if bU != 0 {
		goto k
	}
	goto w
an:
	if n != 195 {
		goto aJ
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bT = gR
aK:
	if bT != 114 {
		d = c
		goto c
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aB
	aC = 4679439574198386688
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aB
	gT = Fn2594(m, b+2224, b+2208)
	a = m.M
	if gT == 0 {
		d = c
		goto c
	}
	goto b
ar:
	if n != 195 {
		goto aL
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bS = gN
aM:
	if bS != 105 {
		d = c
		goto c
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ax
	ay = 4681082244570284032
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ay
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ax
	gP = Fn2594(m, b+2192, b+2176)
	a = m.M
	if gP != 0 {
		goto b
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = az
	aA = 4681092140174934016
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aA
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = az
	gQ = Fn2594(m, b+2160, b+2144)
	a = m.M
	if gQ == 0 {
		d = c
		goto c
	}
	goto b
au:
	if n != 195 {
		goto aN
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bR = gK
aO:
	if bR != 115 {
		d = c
		goto c
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = av
	aw = 4681126774791208960
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aw
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = av
	gM = Fn2594(m, b+2128, b+2112)
	a = m.M
	if gM == 0 {
		d = c
		goto c
	}
	goto b
av:
	if n != 195 {
		goto aP
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bQ = gH
aQ:
	if bQ != 115 {
		d = c
		goto c
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = at
	au = 4681124026012139520
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = au
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = at
	gJ = Fn2594(m, b+2096, b+2080)
	a = m.M
	if gJ == 0 {
		d = c
		goto c
	}
	goto b
ap:
	if n != 195 {
		goto aR
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bO = gC
aS:
	if bO != 111 {
		d = c
		goto c
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aq
	ar = 4681098737244700672
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ar
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aq
	gE = Fn2594(m, b+2064, b+2048)
	a = m.M
	if gE == 0 {
		d = c
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if as == 0 {
		goto b
	}
	if as != 7 {
		goto aT
	}
	io = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(io) == 0 {
		goto b
	}
aT:
	bP = c + l1
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cW
	ip = *(*float64)(unsafe.Add(a, uint32(bP)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ip
	gF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gF == 0 {
		goto ai
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c0
	Fn1531(m, b+3088, b+2032, 93920, b+2016, 1203056, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto b
as:
	if n != 195 {
		goto aU
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bN = gz
aV:
	switch bN&65535 + -111 {
	case 0:
		goto ax
	default:
		d = c
		goto c
	case 5:
		goto aW
	}
aq:
	if n != 195 {
		goto aX
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bM = gx
aY:
	switch bM&65535 + -99 {
	case 0:
		goto az
	default:
		d = c
		goto c
	case 12:
		goto aw
	}
at:
	if n != 195 {
		goto aZ
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bI = gp
a0:
	if bI != 100 {
		d = c
		goto c
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aj
	ak = 4681119627965628416
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ak
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aj
	gr = Fn2594(m, b+1712, b+1696)
	a = m.M
	if gr == 0 {
		d = c
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if K == 0 {
		goto d
	}
	if K != 7 {
		goto a1
	}
	il = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(il) == 0 {
		goto d
	}
a1:
	U = base.I32_wrap_i64(K)
	if U != 33 {
		goto aI
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cM
	v = b + 2768
	gs = 0
	gt = m.G0
	f = gt - 48
	m.G0 = f
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	im = *(*float64)(unsafe.Add(a, uint32(b+1680)))
	V = bJ + base.I32_trunc_sat_f64_u(im)
	gu = *(*int32)(unsafe.Add(a, uint32(V)))
	if gu == gs {
		goto a2
	}
	gv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if gv != 0 {
		goto a3
	}
a2:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = al
h:
	an = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = an
	cN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cN
	bK = base.I32_wrap_i64(an)
	if bK == 33 {
		goto a4
	}
	if bK != 6 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665034322607079424
y:
	m.G0 = f + 48
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cR
	bL = Fn2593(m, b+1664, 7576, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	if bL != 0 {
		goto a6
	}
	cg = float64(1)
a7:
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = cg
	if bL != 0 {
		goto w
	}
	goto k
ao:
	if n != 195 {
		goto a8
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bH = gk
a9:
	if bH != 115 {
		d = c
		goto c
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ah
	ai = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ai
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ah
	gm = Fn2594(m, b+1184, b+1168)
	a = m.M
	if gm == 0 {
		d = c
		goto c
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cI
	Fn606(m, b+3152, l1, b+1152, b+1136, b+1120)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto b
a8:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bH = gl
	goto a9
a:
	return
aZ:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bI = gq
	goto a0
a3:
	gw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bJ+gw)))
	if r == 0 {
		am = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = am
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = am
		goto h
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
		goto h
	}
	if r&4398046511104 != 0 {
		Fn2482(m, f+32, r)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
a5:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665051914793123840
	goto y
a4:
	cO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cP
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	in = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(in))
	goto y
a6:
	cg = float64(0)
	goto a7
aX:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bM = gy
	goto aY
aU:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bN = gA
	goto aV
aW:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ao
	ap = 4681118528454000640
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ap
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ao
	gB = Fn2594(m, b+2000, b+1984)
	a = m.M
	if gB == 0 {
		d = c
		goto c
	}
	goto b
aR:
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bO = gD
	goto aS
aP:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bQ = gI
	goto aQ
aN:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bR = gL
	goto aO
aL:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bS = gO
	goto aM
aJ:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bT = gS
	goto aK
x:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aG
	goto aE
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = base.I32_wrap_i64(aH)
	if bW&-129 != 67 {
		goto ba
	}
	if bV&-129 == 67 {
		ds = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(q))) = du
		dv = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = dv
		gZ = Fn2594(m, q+16, q)
		a = m.M
		C = gZ
		goto o
	}
ba:
	if bW != bV {
		C = 0
		goto o
	}
	iw = *(*float64)(unsafe.Add(a, uint32(B)))
	ix = *(*float64)(unsafe.Add(a, uint32(w)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(iw) == base.I32_trunc_sat_f64_u(ix))
	goto o
aG:
	ch = float64(0)
	goto aH
aA:
	switch bX + -1 {
	case 0, 3:
		goto am
	default:
		goto b
	}
j:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aW
	dS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	Fn1683(m, b+2400, b+1024, b+1008)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dV
	hb = Fn2593(m, b+992, 96968, 1)
	a = m.M
	if hb == 0 {
		goto l
	}
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aX
	aY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aY
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aX
	Fn1683(m, b+2368, b+976, b+960)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dZ
	hd = Fn2593(m, b+944, 96984, 1)
	a = m.M
	if hd == 0 {
		goto l
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aZ
	a0 = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a0
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aZ
	Fn1710(m, l6, b+928, b+912)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(a1+-1) {
		goto bb
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l6)))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto z
	}
	goto n
E:
	if aU == 0 {
		goto j
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dR
	g9 = Fn2487(m, b+1040)
	a = m.M
	if g9 != 0 {
		goto b
	}
	goto j
z:
	hg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hg != 72 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 1
	iA = *(*float64)(unsafe.Add(a, uint32(l4)))
	hh = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iA))))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(hh)
	W = b + 3072
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	iB = *(*float64)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_add(iB, float64(-7))
	goto p
bb:
	if a1 == 0 {
		goto n
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d3
	hf = Fn2487(m, b+896)
	a = m.M
	if hf == 0 {
		goto n
	}
	goto z
bc:
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d5
	Fn1690(m, b+3072, b+880)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if d6 == 1 {
		W = b + 3072
		goto A
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d8
	Fn1001(m, b+3152, b+864)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	W = b + 3152
	goto A
ak:
	hp = Fn2503(m, b1, bZ)
	a = m.M
	D = hp
	goto al
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	goto q
K:
	if bd == 0 {
		goto m
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = es
	hy = Fn2487(m, b+768)
	a = m.M
	if hy != 0 {
		goto q
	}
	goto m
r:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ex
	Fn1683(m, b+3152, b+752, b+736)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	F = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(l3))) = ad
	b3 = base.I32_wrap_i64(F)
	if b3 != 33 {
		Z = b3
		bi = F
		cq = ad
		goto M
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ez
	y = b + 2304
	hA = 0
	hB = m.G0
	g = hB - 48
	m.G0 = g
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	iE = *(*float64)(unsafe.Add(a, uint32(b+720)))
	Y = b4 + base.I32_trunc_sat_f64_u(iE)
	hC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hC == hA {
		goto bd
	}
	hD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if hD != 0 {
		goto be
	}
bd:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bf
i:
	bh = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bh
	eA = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eA
	b5 = base.I32_wrap_i64(bh)
	if b5 == 33 {
		goto bf
	}
	if b5 != 6 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665034322607079424
B:
	m.G0 = g + 48
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eE
	hF = Fn2593(m, b+704, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 2
	cp = base.F64_convert_i32_s(hF)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cp
	b6 = 1
	bj = F
	cs = cp
	ct = float64(1)
	cu = ad
	goto R
be:
	hE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	s = *(*int64)(unsafe.Add(a, uint32(b4+hE)))
	if s == 0 {
		bg = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = bg
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bg
		goto i
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = s
		goto i
	}
	if s&4398046511104 != 0 {
		Fn2482(m, g+32, s)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto i
bg:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665051914793123840
	goto B
bf:
	eB = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eC
	Fn1283(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	iF = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iF))
	goto B
N:
	ae = float64(1)
	goto O
P:
	cr = float64(1)
	goto Q
T:
	if b7 == 6 {
		goto bh
	}
	cv = float64(0)
bi:
	af = cv
	goto Y
V:
	hM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = *(*int64)(unsafe.Add(a, uint32(b8+hM)))
	if t == 0 {
		bm = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = bm
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = bm
		goto f
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = t
		goto f
	}
	if t&4398046511104 != 0 {
		Fn2482(m, h+32, t)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665051914793123840
	goto s
W:
	eT = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = eU
	Fn1283(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	iI = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iI))
	goto s
bh:
	cv = float64(1)
	goto bi
ab:
	hS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = *(*int64)(unsafe.Add(a, uint32(ca+hS)))
	if u == 0 {
		bp = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = bp
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = bp
		goto g
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = u
		goto g
	}
	if u&4398046511104 != 0 {
		Fn2482(m, i+32, u)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto g
ad:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665051914793123840
	goto t
ac:
	e0 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = e1
	Fn1283(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	iK = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(iK))
	goto t
ae:
	cw = float64(0)
	goto af
u:
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fd
	Fn1090(m, b+3152, b+512, b+496)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_eq(iM, float64(0)) != 0 {
		goto bj
	}
	bs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bs
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bt
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	Fn1685(m, b+3152, b+336, b+320, b+304)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto e
ah:
	if Q == 0 {
		goto e
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e7
	hU = Fn2487(m, b+528)
	a = m.M
	if hU == 0 {
		goto e
	}
	goto u
bj:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fj
	Fn2612(m, b+3152, b+480, 97112, 1203200)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = iN
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fo
	Fn1682(m, b+3152, b+464, b+448, b+432)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	R = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = ag
	if 1 < uint64(R+-1) {
		goto bk
	}
	cA = float64(0)
	if base.F64_gt(ag, cA)|base.F64_lt(ag, cA) != 1 {
		goto e
	}
bl:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fs
	Fn2612(m, b+2976, b+400, 93352, 1203272)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fy
	Fn1682(m, b+3152, b+384, b+368, b+352)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto e
bk:
	if R == 0 {
		goto e
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fq
	hZ = Fn2487(m, b+416)
	a = m.M
	if hZ == 0 {
		goto e
	}
	goto bl
J:
	h7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if h7 != 2 {
		goto C
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(iP) != 1 {
		goto C
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fW
	Fn2612(m, b+3152, b+112, 86200, 1203416)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = iQ
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bw
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn1689(m, b+3152, b+96, b+80, b+64, b+48)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = f3
	goto b
C:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f9
	Fn821(m, b+3056, l1, b+160, b+144, b+128)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto b
F:
	ie = Fn2503(m, ce, cc)
	a = m.M
	E = ie
	goto G
}
func Fn961(m *base.Module) {
	a := m.M
	var c, X, Y, Z, aa, ab, cY, cZ, c0, ac, ad, ae, af, ag, ah, ai int64
	var c1, c2, c3, aj, ak, al, am, an, ao, ap, aq, ar, c4, c5, c6, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, c7, c8, c9, aD, aE, aF int64
	var aG, aH, da, db, dc, aI, aJ, dd, de, aK, aL, df, dg, dh, di, dj int64
	var dk, aM, dl, aN, aO, dm, dn, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, do, dp, dq, dr, aZ, a0, ds, dt, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, du, dv, dw, dx, bb, bc, dy, dz, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, dA, dB, bp, bq, dC, dD, br, bs, dE int64
	var dF, dG, dH, bt, dI, bu, r, bv, dJ, dK, bw, bx, dL, dM, dN, dO int64
	var dP, dQ, by, bz, dR, dS, dT, dU, dV, dW, bA, bB, dX, dY, dZ, d0 int64
	var d1, d2, bC, bD, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bE, g int64
	var bF, bG, ed, bH, ee, ef, eg, bI, bJ, eh, ei, ej, ek, bK, el, em int64
	var bL, bM, bN, bO, bP, bQ, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, bR, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, bS, bT, bU, bV, eN, eO, bW, bX, bY, bZ, eP, eQ, b0, b1, eR int64
	var eS, eT, eU, eV, eW, b2, b3, b4, eX, eY, eZ, e0, e1, b5, b6, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, b7, b8, fa, fb, fc, fd, b9, ca, fe int64
	var ff, fg, fh, fi, fj, fk, fl, cb, cc, fm, fn, fo, fp, fq, fr, cd int64
	var ce, fs, ft, cf, cg, ch, fu, fv, ci, cj, ck, cl, fw, fx int64
	var fy, b, cm, cn, K, s, fz, fA, fB, fC, t, fD, co, fE, cp, fF int32
	var j, cq, cr, cs, L, u, fG, fH, fI, k, v, ct, fJ, fK, fL, cu int32
	var cv, cw, N, w, fM, fN, fO, h, x, cx, fP, fQ, fR, fS, cy, cz int32
	var cA, O, y, fT, fU, fV, f, z, cB, fW, fX, fY, fZ, f0, cC, cD int32
	var cE, P, A, f1, f2, f3, d, B, cF, f4, f5, f6, f7, f8, f9, cG int32
	var cH, cI, Q, C, ga, gb, gc, l, D, cJ, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var cK, cL, R, E, gA, gB, gC, gD, n, cM, gE, F, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, S, i, ha, e, cN int32
	var T, hb, hc, hd, he, hf, hg, G, hh, o, hi, U, hj, hk, hl, hm int32
	var hn, H, ho, p, hp, V, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var I, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, J, h0, q, h1, W int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, cO, cP, cQ, ii, cR, cS, cT, cU, cV, cW, cX float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gg, gh, gt, gu, gN, gO, hf, hg, hl, hm, hs, ht, hP, hQ
	c = 0
	fy = m.G0
	b = fy - 2896
	m.G0 = b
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
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[5]))))
	K = cm * 12
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	fz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	if uint32(fz) <= uint32(s) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6]))) = s + cn
	fA = *(*int32)(unsafe.Add(a, _consts[8]))
	fB = 37
	*(*uint8)(unsafe.Add(a, uint32(fA+int32(uint32(s)>>4)))) = uint8(fB)
	t = s
g:
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fD+t))) = 0
	co = 0
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = fE + t + co
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cp)+16)) = uint8(co)
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fF+t)+4)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = 72
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[5]))))
	L = cr * 12
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	fG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	if uint32(fG) <= uint32(u) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6]))) = u + cs
	fH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(u)>>4)))) = uint8(cq)
	k = u
i:
	v = j + k
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k + 16
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	X = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = X
	Fn2574(m, k, ct, b+1872)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Z
	aa = 4679212525047250944
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Z
	Fn2574(m, k, 1, b+1856)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(k)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ab
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cY
	Fn954(m, b+2752, b+1840)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[60])) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[61])) = c0
	cu = 72
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[5]))))
	N = cv * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	fM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	if uint32(fM) <= uint32(w) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))) = w + cw
	fN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(fN+int32(uint32(w)>>4)))) = uint8(cu)
	h = w
k:
	x = j + h
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h + 16
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = cx
	ac = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ac
	Fn2574(m, h, cx, b+1824)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ae
	af = 4679218022605389824
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ae
	Fn2574(m, h, 1, b+1808)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ag
	ah = 4679219122117017600
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ag
	Fn2574(m, h, 2, b+1792)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(h)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ai
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c1
	Fn954(m, b+2752, b+1776)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[62])) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[63])) = c3
	cy = 72
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[5]))))
	O = cz * 12
	y = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	fT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	if uint32(fT) <= uint32(y) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))) = y + cA
	fU = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(fU+int32(uint32(y)>>4)))) = uint8(cy)
	f = y
m:
	z = j + f
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f + 16
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	aj = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aj
	Fn2574(m, f, cB, b+1760)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = al
	am = 4679218022605389824
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = al
	Fn2574(m, f, 1, b+1744)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = an
	ao = 4679243311372828672
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = an
	Fn2574(m, f, 2, b+1728)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ap
	aq = 4679243861128642560
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ap
	Fn2574(m, f, 3, b+1712)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(f)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ar
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c4
	Fn954(m, b+2752, b+1696)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[64])) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[65])) = c6
	cC = 72
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[5]))))
	P = cD * 12
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	f1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(f1) <= uint32(A) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = A + cE
	f2 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(f2+int32(uint32(A)>>4)))) = uint8(cC)
	d = A
o:
	B = j + d
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d + 16
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	as = 4679246609907712000
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = as
	Fn2574(m, d, cF, b+1680)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = au
	av = 4679247159663525888
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = au
	Fn2574(m, d, 1, b+1664)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aw
	ax = 4679247709419339776
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aw
	Fn2574(m, d, 2, b+1648)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ay
	az = 4679248259175153664
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ay
	Fn2574(m, d, 3, b+1632)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aA
	aB = 4679248808930967552
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aA
	Fn2574(m, d, 4, b+1616)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(d)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aC
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c7
	Fn954(m, b+2752, b+1600)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[67])) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[68])) = c9
	cG = 72
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1)+uint32(_consts[5]))))
	Q = cH * 12
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	ga = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(ga) <= uint32(C) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = C + cI
	gb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(C)>>4)))) = uint8(cG)
	l = C
q:
	D = j + l
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l + 16
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	aD = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aD
	Fn2574(m, l, cJ, b+1584)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aF
	aG = 4679252107465850880
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aF
	Fn2574(m, l, 1, b+1568)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(l)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aH
	da = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = da
	Fn954(m, b+2752, b+1552)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = 8
	db = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[69])) = db
	gh = 0
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[70])) = dc
	aI = 4679255406000734208
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aJ
	dd = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = de
	Fn1139(m, b+2880, b+1536, b+1520, 795997144)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aK
	aL = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aK
	df = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dg
	Fn1139(m, b+2864, b+1504, b+1488, 132808088)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dk
	Fn1680(m, b+2848, b+1472, b+1456)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = Fn1328(m)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(gl)
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aM
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dl
	ig = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	ih = *(*float64)(unsafe.Add(a, _consts[75]))
	Fn2629(m, base.I32_trunc_sat_f64_u(ig), b+1440, base.I32_trunc_sat_f64_u(ih))
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	aN = 4679256505512361984
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aO
	dm = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dn
	Fn1139(m, b+2752, b+1424, b+1408, -1309052332)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aQ
	aR = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aP
	Fn1139(m, b+2752, b+1392, b+1376, 132808088)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aU
	aV = 4679257605023989760
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aT
	Fn1139(m, b+2752, b+1360, b+1344, 1183039982)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aY
	do = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = do
	dp = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aX
	Fn1680(m, b+2752, b+1328, b+1312)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = 8
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[76])) = dq
	gu = 0
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[77])) = dr
	aZ = 4679256505512361984
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a0
	ds = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dt
	Fn1139(m, b+2752, b+1296, b+1280, -1309052332)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = a2
	a3 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a1
	Fn1139(m, b+2752, b+1264, b+1248, 132808088)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = a6
	a7 = 4679259254291431424
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a5
	Fn1139(m, b+2752, b+1232, b+1216, -475492168)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ba
	du = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a9
	Fn1680(m, b+2752, b+1200, b+1184)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[78])) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[79])) = dx
	gz = 2
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[5]))))
	R = cK * 12
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6])))
	gA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	if uint32(gA) <= uint32(E) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[6]))) = E + cL
	gB = *(*int32)(unsafe.Add(a, _consts[8]))
	gC = 72
	*(*uint8)(unsafe.Add(a, uint32(gB+int32(uint32(E)>>4)))) = uint8(gC)
	n = E
s:
	cM = 0
	gE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = gE + n
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	bb = 4679256505512361984
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bc
	dy = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dy
	dz = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dz
	Fn1139(m, b+2752, b+1168, b+1152, -1309052332)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = be
	bf = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bd
	Fn1139(m, b+2752, b+1136, b+1120, 132808088)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bi
	bj = 4679257605023989760
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bh
	Fn1139(m, b+2752, b+1104, b+1088, 1183039982)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bl
	Fn2578(m, n, 0, b+1072)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bn
	bo = 4679256505512361984
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bn
	dA = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dA
	dB = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dB
	Fn1139(m, b+2832, b+1056, b+1040, -1309052332)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bp
	bq = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bp
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dD
	Fn1139(m, b+2816, b+1024, b+1008, 132808088)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = br
	bs = 4679259254291431424
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dF
	Fn1139(m, b+2800, b+992, b+976, -475492168)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dH
	Fn2578(m, n, 1, b+960)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = 0
	*(*float64)(unsafe.Add(a, _consts[80])) = base.F64_convert_i32_u(n)
	gO = 8
	bt = 72
	*(*int64)(unsafe.Add(a, _consts[81])) = bt
	*(*int64)(unsafe.Add(a, _consts[82])) = bt
	dI = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, _consts[83])) = dI
	bu = 4679260903558873088
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bu
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = r
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	Fn1163(m, b+2752, b+944, b+928)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, _consts[84])) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, _consts[85])) = dK
	gQ = Fn1324(m)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(gQ)
	gS = *(*int32)(unsafe.Add(a, _consts[86]))
	if gS == 0 {
		goto t
	}
	bw = 4679287841593753600
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bx
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dM
	dN = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dN
	dO = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dO
	Fn1142(m, b+2752, b+912, b+896, b+880, 588181694)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dQ
	gU = *(*int32)(unsafe.Add(a, _consts[88]))
	if gU != 0 {
		cO = float64(57568)
		goto u
	}
	gV = Fn1317(m)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	cO = base.F64_convert_i32_u(gV)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cO
	gX = *(*int32)(unsafe.Add(a, _consts[86]))
	if gX == 0 {
		goto v
	}
	by = 4679288391349567488
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bz
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dS
	dT = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dT
	dU = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dU
	Fn1142(m, b+2752, b+864, b+848, b+832, 561236152)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dW
	gZ = *(*int32)(unsafe.Add(a, _consts[89]))
	if gZ != 0 {
		cP = float64(57576)
		goto w
	}
	g0 = Fn1311(m)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cP = base.F64_convert_i32_u(g0)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cP
	g2 = *(*int32)(unsafe.Add(a, _consts[86]))
	if g2 == 0 {
		goto x
	}
	bA = 4679288941105381376
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dZ
	d0 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d0
	Fn1142(m, b+2752, b+816, b+800, b+784, 1324961726)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d2
	g4 = *(*int32)(unsafe.Add(a, _consts[90]))
	if g4 != 0 {
		cQ = float64(57544)
		goto y
	}
	g5 = Fn1309(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	cQ = base.F64_convert_i32_u(g5)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cQ
	g7 = *(*int32)(unsafe.Add(a, _consts[86]))
	if g7 == 0 {
		goto z
	}
	bC = 4679290040617009152
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bC
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d6
	Fn1142(m, b+2752, b+768, b+752, b+736, -1711475521)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ea
	Fn1582(m, b+2752, b+720)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ec
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	S = base.I32_trunc_sat_f64_u(ii)
	i = 0
A:
	ha = *(*int32)(unsafe.Add(a, uint32(j+S)))
	if ha <= i {
		goto B
	}
	e = b + 2752
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	T = cN + S
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(hb) <= uint32(i) {
		goto C
	}
	hc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(i) < uint32(hc) {
		goto D
	}
C:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(e))) = bE
b:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bG
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ed
	if base.I32_wrap_i64(bG) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(S)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ee
	Fn1583(m, b+2752, b+208, i)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eg
E:
	hf = 0
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, _consts[91])) = bI
	hg = 8
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, _consts[92])) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bI
	eh = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ei
	Fn1507(m, b+2096, b+192)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	G = b + 176
	hh = m.G0
	o = hh - 16
	m.G0 = o
	bK = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if 1 < uint64(bK+-1) {
		goto F
	}
	cR = *(*float64)(unsafe.Add(a, uint32(G)))
	cS = float64(0)
	U = base.F64_gt(cR, cS) | base.F64_lt(cR, cS)
c:
	m.G0 = o + 16
	if U == 0 {
		goto G
	}
	bL = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bM
	bN = 4679291689884450816
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bN
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn1139(m, b+2752, b+160, b+144, 1389047385)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	en = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eq
	Fn1682(m, b+2752, b+128, b+112, b+96)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = es
H:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eA
	H = b + 48
	ho = m.G0
	p = ho - 16
	m.G0 = p
	bR = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if 1 < uint64(bR+-1) {
		goto I
	}
	cT = *(*float64)(unsafe.Add(a, uint32(H)))
	cU = float64(0)
	V = base.F64_gt(cT, cU) | base.F64_lt(cT, cU)
d:
	m.G0 = p + 16
	if V != 0 {
		goto J
	}
	eD = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	Fn1041(m, b+2064, b+32)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	Fn1229(m, b+2752, b+16, b)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
J:
	i = i + 1
	goto A
f:
	fC = Fn2503(m, cn, 37)
	a = m.M
	t = fC
	goto g
h:
	fI = Fn2503(m, cs, cq)
	a = m.M
	k = fI
	goto i
a:
	return
j:
	fO = Fn2503(m, cw, cu)
	a = m.M
	h = fO
	goto k
l:
	fV = Fn2503(m, cA, cy)
	a = m.M
	f = fV
	goto m
n:
	f3 = Fn2503(m, cE, cC)
	a = m.M
	d = f3
	goto o
p:
	gc = Fn2503(m, cI, cG)
	a = m.M
	l = gc
	goto q
r:
	gD = Fn2503(m, cL, 72)
	a = m.M
	n = gD
	goto s
K:
	Fn2501(m, 42, 64120)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn2501(m, 42, 64120)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2501(m, 42, 64120)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 64120)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2501(m, 42, 64120)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2501(m, 42, 64120)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2501(m, 42, 64120)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 64120)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2501(m, 42, 64120)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 64120)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2501(m, 42, 64120)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hs = 0
	eJ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eJ
	ht = 8
	eK = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eL
	eM = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eM
	Fn1133(m, b+2752, b+704, b+688)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, _consts[86]))
	if hv == 0 {
		goto Q
	}
	bS = 4679019011000762368
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	Fn1142(m, b+2752, b+672, b+656, b+640, -199021106)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eO
	hx = *(*int32)(unsafe.Add(a, _consts[86]))
	if hx == 0 {
		goto P
	}
	bW = 4679247159663525888
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	Fn1142(m, b+2752, b+624, b+608, b+592, -1368812677)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = 0
	eP = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eP
	eQ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eQ
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	hA = Fn2579(m, I+59, hz)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(hA)
	hC = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if hC == 0 {
		goto O
	}
	b0 = 4679292239640264704
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b1
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eU
	Fn1142(m, b+2752, b+576, b+560, b+544, 492411378)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eW
	hE = *(*int32)(unsafe.Add(a, _consts[89]))
	if hE != 0 {
		cV = float64(57576)
		goto R
	}
	hF = Fn1311(m)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	cV = base.F64_convert_i32_u(hF)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cV
	hH = Fn2579(m, I+60, 0)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(hH)
	b2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b2
	b3 = 4679293888907706368
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b2
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eZ
	Fn1142(m, b+2752, b+528, b+512, b+496, -723495549)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = 0
	e0 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = e1
	hL = Fn2579(m, I+61, hK)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(hL)
	hN = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if hN == 0 {
		goto N
	}
	b5 = 4679295538175148032
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b6
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e5
	Fn1142(m, b+2752, b+480, b+464, b+448, 280507039)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e7
	hP = 0
	e8 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e8
	hQ = 8
	e9 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = e9
	b7 = 4679297737198403584
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	fa = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fa
	fb = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fb
	Fn1139(m, b+2752, b+432, b+416, 1079421440)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fd
	hS = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if hS == 0 {
		goto M
	}
	b9 = 4679296637686775808
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b9
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ca
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ca
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fh
	Fn1142(m, b+2752, b+400, b+384, b+368, 156637649)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fj
	hU = 0
	fk = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = fk
	fl = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fl
	hV = Fn2579(m, I+62, hU)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(hV)
	hX = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if hX == 0 {
		goto L
	}
	cb = 4679298286954217472
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cb
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cc
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fp
	Fn1142(m, b+2752, b+352, b+336, b+320, 2022770350)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fr
	cd = 4679299386465845248
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ce
	fs = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ft
	Fn1139(m, b+2752, b+304, b+288, 740530769)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	J = b + 272
	h0 = m.G0
	q = h0 - 16
	m.G0 = q
	ch = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if 1 < uint64(ch+-1) {
		goto S
	}
	cW = *(*float64)(unsafe.Add(a, uint32(J)))
	cX = float64(0)
	W = base.F64_gt(cW, cX) | base.F64_lt(cW, cX)
e:
	m.G0 = q + 16
	if W == 0 {
		goto T
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[86]))
	if h2 == 0 {
		goto K
	}
	ci = 4679300485977473024
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cj
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ck
	cl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	fw = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fw
	fx = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fx
	Fn1142(m, b+2752, b+256, b+240, b+224, 1387444787)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
T:
	m.G0 = b + 2896
	return
D:
	hd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = *(*int64)(unsafe.Add(a, uint32(cN+hd+i<<3)))
	if g == 0 {
		bF = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bF
		*(*int64)(unsafe.Add(a, uint32(e))) = bF
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2482(m, e, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
G:
	hl = 0
	et = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = et
	hm = 8
	eu = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	ew = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	Fn1547(m, b+2752, b+80, b+64)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ey
	goto H
F:
	if base.B2i32(bK == 0) != 0 {
		U = 0
		goto c
	}
	el = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(o))) = em
	hi = Fn2487(m, o)
	a = m.M
	U = hi
	goto c
I:
	if base.B2i32(bR == 0) != 0 {
		V = 0
		goto d
	}
	eB = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(p))) = eC
	hp = Fn2487(m, p)
	a = m.M
	V = hp
	goto d
S:
	if base.B2i32(ch == 0) != 0 {
		W = 0
		goto e
	}
	fu = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fv
	h1 = Fn2487(m, q)
	a = m.M
	W = h1
	goto e
}
func Fn1088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, c4, ah, c5, c6, a3, aw, x, c7, y, K, a4, a5, a6, c8 int64
	var a7, z, a8, a9, ba, c9, da, db, dc, A, dd, ai, de, df, bb, bc int64
	var bd, aj, dg, dh, be, bf, bg, di, dj, bh, dk, dl, bi, dm, dn, bj int64
	var do, dp, L, N, dq, dr, bk, B, bl, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, bm, bn, bo, bp, dC, bq, C, br, bs, dD, dE, dF, dG int64
	var bt, D, bu, bv, E, bw, bx, dH, dI, dJ, dK, by, F, bz, bA, dL int64
	var dM, dN, dO, bB, G, bC, bD, dP, dQ, dR, dS, dT, dU, dV, bE, H int64
	var bF, dW, dX, bG, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var bH, bI, bJ, bK, ea, bL, eb, ec, bM, ed, ee, ef, bN, I, bO, bP int64
	var eg, eh, ei, ej, bQ, ek, el, em, bR, en, eo, ep, eq, bS, bT, bU int64
	var bV, bW, er, es, bX, bY, et int64
	var eu, b, g, h, d, ev, ew, ex, bZ, ey, O, ez, eA, b0, eB, P int32
	var eC, eD, b1, b2, b3, b4, eE, b5, eF, ax, eG, eH, eI, b6, eJ, eK int32
	var eL, eM, eN, b7, eO, J, eP, eQ, eR, eS, eT, eU, eV, eW, ay, eX int32
	var eY, eZ, b8, b9, ca, f, cb, Q, e0, e1, e2, cc, l, cd, ce, az int32
	var e3, e4, e5, e6, e7, e8, R, cf, e9, fa, cg, aA, ch, S, i, fb int32
	var ci, fc, cj, T, n, ck, aB, fd, fe, ff, fg, o, cl, cm, aC, fh int32
	var fi, fj, cn, co, aD, cp, U, p, cq, aE, fk, fl, fm, fn, aF, cr int32
	var V, q, cs, aG, fo, fp, fq, fr, ct, cu, aH, ak, fs, ft, fu, fv int32
	var W, fw, cv, al, cw, cx, X, r, cy, aI, fx, fy, fz, fA, fB, cz int32
	var Y, s, cA, aJ, fC, fD, fE, fF, fG, cB, fH, cC, am, fI, an, ao int32
	var cD, ac, cE, cF, ad, cG, aK, fJ, cH, aL, ap, cI, ae, cJ, cK, fK int32
	var cL, aq, fL, ar, as, cM, af, cN, cO, ag, aM, fM, aN, aO, fN, cP int32
	var aP, fO, cQ, cR, fP, cS, cT, cU, fQ, fR, cV, fS, aQ, fT, fU, fV int32
	var fW, cW, Z, t, cX, aR, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, aS, aT, cY, aU, f9, u, ga, j, gb, aV, aW, cZ, aX, gc float64
	var k, aY, gd, aa, aZ, a0, a1, c, c0, ge, ab, gf, gg, gh, at, au float64
	var gi, av, v, c1, c2, a2, gj, gk, c3, gl float64
	e = 0
	eu = m.G0
	b = eu - 1280
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(f7)
	d = g + h
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ev) < 3 {
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ew) < 3 {
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int64)(unsafe.Add(a, uint32(g+ex)+16))
	if w == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(w) {
		goto R
	}
	aT = base.F64_reinterpret_i64(w)
S:
	cY = float64(0)
	if base.F64_gt(aT, cY)|base.F64_lt(aT, cY) == 1 {
		goto y
	}
c:
	aU = float64(0)
	aw = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != 0 {
		goto T
	}
	y = aw
	P = O
	u = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = u
	if uint32(P) < 4 {
		j = aU
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eC) < 4 {
		j = aU
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int64)(unsafe.Add(a, uint32(g+eD)+24))
	if K == 0 {
		j = aU
		goto e
	}
	if 18444492273895866367 < uint64(K) {
		goto U
	}
	j = base.F64_reinterpret_i64(K)
e:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto z
	}
	b4 = base.I32_trunc_sat_f64_s(j)
V:
	switch b4 {
	case 0:
		goto W
	default:
	case 4:
		goto X
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	Fn1411(m, b+1136, b+80)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eL) < 3 {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eM) < 3 {
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int64)(unsafe.Add(a, uint32(g+eN)+16))
	if A == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(A) {
		goto Y
	}
	aW = base.F64_reinterpret_i64(A)
Z:
	cZ = float64(0)
	if base.F64_gt(aW, cZ)|base.F64_lt(aW, cZ) == 1 {
		goto A
	}
f:
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bT
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	Fn2578(m, h, 2, b+48)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bV = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bV
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	er = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = es
	Fn1139(m, b+1264, b+32, b+16, 344506837)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bX
	bY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	et = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	Fn2578(m, h, 2, b)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	*(*float64)(unsafe.Add(a, uint32(l0))) = gl
b:
	m.G0 = b + 1280
	return
y:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto b
aa:
	if ah == 0 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	ey = Fn2487(m, b+752)
	a = m.M
	if ey == 0 {
		goto c
	}
	goto y
R:
	if w&4398046511104 == 0 {
		goto ab
	}
	bZ = b + 1264
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aS = f8
	ah = c4
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	if 1 < uint64(ah+-1) {
		goto aa
	}
	aT = aS
	goto S
ab:
	aS = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	ah = int64(uint64(w)>>43) & 255
	goto ac
T:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ez == 0 {
		y = aw
		P = O
		u = float64(0)
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+eA)))
	if base.B2i32(x == 0) != 0 {
		y = aw
		P = O
		u = float64(0)
		goto d
	}
	if !(18444492273895866367 < uint64(x)) {
		y = 1
		P = O
		u = base.F64_reinterpret_i64(x)
		goto d
	}
	if x&4398046511104 != 0 {
		b0 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		eB = *(*int32)(unsafe.Add(a, uint32(d)))
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
		f9 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		y = c7
		P = eB
		u = f9
		goto d
	}
	y = int64(uint64(x)>>43) & 255
	P = O
	u = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto d
U:
	if K&4398046511104 != 0 {
		b1 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		ga = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		j = ga
		goto e
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto e
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ad
	}
	b2 = 2147483647
ae:
	if base.F64_ne(j, j) != 0 {
		goto af
	}
	b3 = b2
ag:
	b4 = b3
	goto V
ad:
	b2 = -2147483648
	goto ae
af:
	b3 = 0
	goto ag
W:
	J = base.I32_wrap_i64(y)
	if J != 38 {
		goto ah
	}
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bc
	bd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	Fn2578(m, h, 2, b+256)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	eQ = Fn2442(m, b+240, b+224, 0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		goto ai
	}
	be = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto b
X:
	a4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a4
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn2578(m, h, 2, b+128)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b5 = base.I32_trunc_sat_f64_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(b5)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	Fn1489(m, b+1184, b+112)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ax = g + b5
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(eG) < 3 {
		goto aj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if 2 < uint32(eH) {
		goto ak
	}
aj:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn2578(m, h, 2, b+96)
	a = m.M
	eJ = m.ExcPending
	if eJ == 0 {
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
		da = *(*int64)(unsafe.Add(a, uint32(b)+1184))
		*(*int64)(unsafe.Add(a, uint32(l0))) = da
		goto b
	}
a:
	return
ak:
	eI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	z = *(*int64)(unsafe.Add(a, uint32(g+eI)+16))
	if z == 0 {
		a8 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a8
		goto n
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = z
		goto n
	}
	if z&4398046511104 != 0 {
		b6 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto n
A:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto b
al:
	if ai == 0 {
		goto f
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	eO = Fn2487(m, b+64)
	a = m.M
	if eO == 0 {
		goto f
	}
	goto A
Y:
	if A&4398046511104 == 0 {
		goto am
	}
	b7 = b + 1264
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aV = gb
	ai = dd
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	if 1 < uint64(ai+-1) {
		goto al
	}
	aW = aV
	goto Z
am:
	aV = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	ai = int64(uint64(A)>>43) & 255
	goto an
ah:
	aX = float64(0)
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eX) < 2 {
		k = aX
		goto g
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eY) < 2 {
		k = aX
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int64)(unsafe.Add(a, uint32(g+eZ)+8))
	if L == 0 {
		k = aX
		goto g
	}
	if 18444492273895866367 < uint64(L) {
		goto ao
	}
	k = base.F64_reinterpret_i64(L)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto B
	}
	f = base.I32_trunc_sat_f64_s(k)
ap:
	if 1 < uint32(J+-11) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 72
	cb = g + base.I32_trunc_sat_f64_u(u)
	Q = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(Q)
	aY = float64(0)
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e0) < 8 {
		aa = aY
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e1) < 8 {
		aa = aY
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int64)(unsafe.Add(a, uint32(g+e2)+56))
	if N == 0 {
		aa = aY
		goto h
	}
	if 18444492273895866367 < uint64(N) {
		goto ar
	}
	aa = base.F64_reinterpret_i64(N)
h:
	if Q == base.I32_trunc_sat_f64_u(aa) {
		R = f
		goto as
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dr
	l = b + 1152
	cd = 7
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	az = ce + h
	e3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(e3) <= uint32(cd) {
		goto at
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(cd) < uint32(e4) {
		goto au
	}
at:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l))) = bk
o:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dv
	e6 = Fn1569(m, b+528, b+512, f)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dx
	Fn2578(m, h, 7, b+496)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dz
	R = e6
as:
	aZ = base.F64_convert_i32_s(R)
	cf = g + Q
	e9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	a0 = base.F64_convert_i32_u(e9)
	if base.F64_lt(aZ, a0) == 0 {
		i = R
		c = aZ
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = g + fa
	dA = *(*int64)(unsafe.Add(a, uint32(cg+R<<3)))
	if dA != -1 {
		i = R
		c = aZ
		goto t
	}
	aA = R
av:
	ch = aA + 1
	if ch < aA {
		goto aw
	}
	S = ch
ax:
	a1 = base.F64_convert_i32_s(S)
	if base.F64_lt(a1, a0) == 0 {
		i = S
		c = a1
		goto t
	}
	dB = *(*int64)(unsafe.Add(a, uint32(cg+S<<3)))
	if dB == -1 {
		aA = S
		goto av
	}
	i = S
	c = a1
t:
	if base.F64_ge(c, a0) == 0 {
		goto ay
	}
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bm
	bn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	Fn2578(m, h, 2, b+480)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto b
ai:
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	Fn2578(m, h, 2, b+208)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dj
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bh
	Fn2443(m, b+1264, b+192)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	eU = Fn2444(m, b+176)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU != 0 {
		goto az
	}
	ay = b + 1264
aA:
	do = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	goto b
az:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bi
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	bj = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	Fn1139(m, b+1248, b+160, b+144, 344506837)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ay = b + 1248
	goto aA
ao:
	if L&4398046511104 != 0 {
		b8 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		gc = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		k = gc
		goto g
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto g
B:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aB
	}
	b9 = 2147483647
aC:
	if base.F64_ne(k, k) != 0 {
		goto aD
	}
	ca = b9
aE:
	f = ca
	goto ap
aB:
	b9 = -2147483648
	goto aC
aD:
	ca = 0
	goto aE
aq:
	if 11 < uint32(J+-80) {
		goto aF
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d6
	cB = b + 736
	fH = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	gh = *(*float64)(unsafe.Add(a, uint32(cB)))
	am = cC + base.I32_trunc_sat_f64_u(gh)
	fI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(cC+(fI-an)+-4)))
	if fH <= ao {
		goto aG
	}
	ap = -1
u:
	if ap <= -1 {
		goto aH
	}
aF:
	cI = base.I32_trunc_sat_f64_u(u)
	ae = g + cI
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cJ != -1 {
		aP = cJ
		goto aI
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d8
	cK = b + 720
	au = float64(0)
	fK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	gi = *(*float64)(unsafe.Add(a, uint32(cK)))
	aq = cL + base.I32_trunc_sat_f64_u(gi)
	fL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	as = *(*int32)(unsafe.Add(a, uint32(cL+(fL-ar)+-4)))
	if as < fK {
		v = au
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if -1 < cM {
		aO = cM
		goto C
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	af = base.I32_wrap_i64(d9)
	if 83 <= af {
		goto aJ
	}
	ag = 1
v:
	aM = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if -1 < aM {
		goto aK
	}
	if as < ar {
		v = au
		goto p
	}
	av = base.F64_floor(base.F64_div(base.F64_convert_i32_s(as-ar), base.F64_convert_i32_u(ag)))
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto D
	}
	aN = base.I32_trunc_sat_f64_s(av)
aL:
	if aN < 0 {
		v = au
		goto p
	}
	aO = aN
C:
	v = base.F64_convert_i32_u(aO)
p:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto E
	}
	cP = base.I32_trunc_sat_f64_s(v)
aM:
	aP = cP
aI:
	if f < aP {
		goto aN
	}
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	Fn2578(m, h, 2, b+704)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto b
ar:
	if N&4398046511104 != 0 {
		cc = b + 1264
		*(*int64)(unsafe.Add(a, uint32(cc)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		gd = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		aa = gd
		goto h
	}
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto h
au:
	e5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	B = *(*int64)(unsafe.Add(a, uint32(ce+e5+56)))
	if B == 0 {
		bl = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bl
		*(*int64)(unsafe.Add(a, uint32(l))) = bl
		goto o
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = B
		goto o
	}
	if B&4398046511104 != 0 {
		Fn2482(m, l, B)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto o
aw:
	S = 2147483647
	goto ax
ay:
	ci = 1
	c0 = base.F64_convert_i32_s(i + ci)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c0
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	dC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dC
	Fn2578(m, h, ci, b+464)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c0
	if J != 11 {
		goto aO
	}
	if -1 < i {
		T = i
		goto aP
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto aQ
	}
	cj = 0
aR:
	T = cj
aP:
	if 2147483646 < uint32(T) {
		goto F
	}
	if base.F64_ne(c, base.F64_convert_i32_u(T)) != 0 {
		goto F
	}
	n = b + 1264
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = ck + Q
	fd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(fd) <= uint32(T) {
		goto aS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(T) < uint32(fe) {
		goto aT
	}
aS:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(n))) = bq
i:
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*float64)(unsafe.Add(a, uint32(l0))) = ge
	goto b
aO:
	o = b + 1264
	cl = 6
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = cm + h
	fh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(fh) <= uint32(cl) {
		goto aU
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(cl) < uint32(fi) {
		goto aV
	}
aU:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(o))) = bt
q:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aD = base.I32_trunc_sat_f64_s(ab)
aW:
	if aD != 1 {
		goto aX
	}
	if -1 < i {
		U = i
		goto aY
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto aZ
	}
	cp = 0
a0:
	U = cp
aY:
	if 2147483646 < uint32(U) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(U)) != 0 {
		goto H
	}
	p = b + 1264
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = cq + Q
	fk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(fk) <= uint32(U) {
		goto a1
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(U) < uint32(fl) {
		goto a2
	}
a1:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(p))) = bv
j:
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*float64)(unsafe.Add(a, uint32(l0))) = gf
	goto b
aQ:
	cj = -1
	goto aR
F:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bs
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	dF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dF
	Fn1121(m, b+1264, b+288, b+272)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto i
aT:
	ff = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	C = *(*int64)(unsafe.Add(a, uint32(ck+ff+T<<3)))
	if C == 0 {
		br = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = br
		*(*int64)(unsafe.Add(a, uint32(n))) = br
		goto i
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = C
		goto i
	}
	if C&4398046511104 != 0 {
		Fn2482(m, n, C)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto i
aV:
	fj = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cm+fj+48)))
	if D == 0 {
		bu = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bu
		*(*int64)(unsafe.Add(a, uint32(o))) = bu
		goto q
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto q
	}
	if D&4398046511104 != 0 {
		Fn2482(m, o, D)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto q
G:
	if base.F64_lt(ab, float64(0)) != 0 {
		goto a3
	}
	cn = 2147483647
a4:
	if base.F64_ne(ab, ab) != 0 {
		goto a5
	}
	co = cn
a6:
	aD = co
	goto aW
a3:
	cn = -2147483648
	goto a4
a5:
	co = 0
	goto a6
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	aF = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(aF)
	if aD != 2 {
		goto a7
	}
	if -1 < i {
		V = i
		goto a8
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto a9
	}
	cr = 0
ba:
	V = cr
a8:
	if 2147483646 < uint32(V) {
		goto I
	}
	if base.F64_ne(c, base.F64_convert_i32_u(V)) != 0 {
		goto I
	}
	q = b + 1264
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cs + aF
	fo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(fo) <= uint32(V) {
		goto bb
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(V) < uint32(fp) {
		goto bc
	}
bb:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(q))) = by
k:
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	*(*float64)(unsafe.Add(a, uint32(l0))) = gg
	goto b
aZ:
	cp = -1
	goto a0
H:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bx
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	Fn1121(m, b+1264, b+320, b+304)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto j
a2:
	fm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cq+fm+U<<3)))
	if E == 0 {
		bw = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bw
		*(*int64)(unsafe.Add(a, uint32(p))) = bw
		goto j
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto j
	}
	if E&4398046511104 != 0 {
		Fn2482(m, p, E)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto j
a7:
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[5]))))
	aH = ct * 12
	ak = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	if uint32(fs) <= uint32(ak) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6]))) = ak + cu
	ft = *(*int32)(unsafe.Add(a, _consts[8]))
	fu = 72
	*(*uint8)(unsafe.Add(a, uint32(ft+int32(uint32(ak)>>4)))) = uint8(fu)
	W = ak
be:
	fw = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	al = cv + W
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	cw = W + 16
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	base.MemoryFill(m, cv+cw, int32(0), int32(32))
	if -1 < i {
		X = i
		goto bf
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bg
	}
	cx = 0
bh:
	X = cx
bf:
	if 2147483646 < uint32(X) {
		goto J
	}
	if base.F64_ne(c, base.F64_convert_i32_u(X)) != 0 {
		goto J
	}
	r = b + 1168
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = cy + Q
	fx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(fx) <= uint32(X) {
		goto bi
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(X) < uint32(fy) {
		goto bj
	}
bi:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(r))) = bB
l:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	Fn2578(m, W, 0, b+416)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dV
	if -1 < i {
		Y = i
		goto bk
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bl
	}
	cz = 0
bm:
	Y = cz
bk:
	if 2147483646 < uint32(Y) {
		goto K
	}
	if base.F64_ne(c, base.F64_convert_i32_u(Y)) != 0 {
		goto K
	}
	s = b + 1264
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = cA + aF
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(fC) <= uint32(Y) {
		goto bn
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(Y) < uint32(fD) {
		goto bo
	}
bn:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(s))) = bE
r:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dX
bp:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d4
	Fn2578(m, W, 1, b+368)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(W)
	goto b
a9:
	cr = -1
	goto ba
I:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bA
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	dN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dN
	Fn1121(m, b+1264, b+352, b+336)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto k
bc:
	fq = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	F = *(*int64)(unsafe.Add(a, uint32(cs+fq+V<<3)))
	if F == 0 {
		bz = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = bz
		*(*int64)(unsafe.Add(a, uint32(q))) = bz
		goto k
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(q))) = F
		goto k
	}
	if F&4398046511104 != 0 {
		Fn2482(m, q, F)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto k
bd:
	fv = Fn2503(m, cu, 72)
	a = m.M
	W = fv
	goto be
bg:
	cx = -1
	goto bh
J:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bD
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	dR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	Fn1121(m, b+1168, b+448, b+432)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto l
bj:
	fz = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	G = *(*int64)(unsafe.Add(a, uint32(cy+fz+X<<3)))
	if G == 0 {
		bC = 0
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = bC
		*(*int64)(unsafe.Add(a, uint32(r))) = bC
		goto l
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(r))) = G
		goto l
	}
	if G&4398046511104 != 0 {
		Fn2482(m, r, G)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto l
bl:
	cz = -1
	goto bm
K:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = c
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bG
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d0
	Fn1121(m, b+1264, b+400, b+384)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d2
	goto bp
bo:
	fE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	H = *(*int64)(unsafe.Add(a, uint32(cA+fE+Y<<3)))
	if H == 0 {
		bF = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = bF
		*(*int64)(unsafe.Add(a, uint32(s))) = bF
		goto r
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = H
		goto r
	}
	if H&4398046511104 != 0 {
		Fn2482(m, s, H)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto r
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*float64)(unsafe.Add(a, uint32(l0))) = c3
	goto b
M:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bS = eq
	c3 = gk
	goto L
s:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(f)
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	en = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	ep = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ep
	Fn1086(m, b+1264, b+576, b+560)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto M
aH:
	Fn2501(m, 42, 4408)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < cD {
		aL = cD
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if 83 <= ac {
		goto bq
	}
	ad = 1
x:
	cG = -1
	aK = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if cG < aK {
		goto br
	}
	if ao < an {
		aL = cG
		goto w
	}
	at = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ao-an), base.F64_convert_i32_u(ad)))
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto N
	}
	ap = base.I32_trunc_sat_f64_s(at)
	goto u
w:
	ap = aL
	goto u
bq:
	if !(85 <= uint32(ac)) {
		ad = 2
		goto x
	}
	if !(87 <= uint32(ac)) {
		ad = 4
		goto x
	}
	if ac == 90 {
		goto bs
	}
	cE = 8
bt:
	if ac == 89 {
		goto bu
	}
	cF = cE
bv:
	ad = cF
	goto x
bs:
	cE = 4
	goto bt
bu:
	cF = 2
	goto bv
br:
	if ao < aK*ad+an {
		goto bw
	}
	cH = aK
bx:
	aL = cH
	goto w
N:
	fJ = Fn2490(m, at)
	a = m.M
	ap = fJ
	goto u
bw:
	cH = -1
	goto bx
aJ:
	if !(85 <= uint32(af)) {
		ag = 2
		goto v
	}
	if !(87 <= uint32(af)) {
		ag = 4
		goto v
	}
	if af == 90 {
		goto by
	}
	cN = 8
bz:
	if af == 89 {
		goto bA
	}
	cO = cN
bB:
	ag = cO
	goto v
by:
	cN = 4
	goto bz
bA:
	cO = 2
	goto bB
D:
	fM = Fn2490(m, av)
	a = m.M
	aN = fM
	goto aL
aK:
	if aM*ag+ar <= as {
		aO = aM
		goto C
	}
	v = au
	goto p
E:
	fN = Fn2490(m, v)
	a = m.M
	cP = fN
	goto aM
aN:
	cQ = 1
	cR = f + cQ
	c1 = base.F64_convert_i32_s(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c1
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	ea = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ea
	Fn2578(m, h, cQ, b+688)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c1
	if J != 67 {
		goto O
	}
	if aP <= cR {
		goto O
	}
	cS = ae + f<<1
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+4)))
	if cT&64512 != 55296 {
		goto s
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+6)))
	if cU&-1024&65535 != 56320 {
		goto s
	}
	c2 = base.F64_convert_i32_s(f + 2)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c2
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	eb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eb
	Fn2578(m, h, 1, b+544)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c2
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	cV = Fn2481(m, fR, 67)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	aQ = g + cV
	*(*uint16)(unsafe.Add(a, uint32(aQ)+6)) = uint16(cU)
	*(*uint16)(unsafe.Add(a, uint32(aQ)+4)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cV)
	goto b
O:
	switch J + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto bC
	case 5:
		goto bD
	default:
	}
	if J == 195 {
		goto s
	}
bC:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(f)
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	em = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = em
	Fn1121(m, b+1264, b+608, b+592)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto M
bD:
	fT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(fT) <= uint32(f) {
		goto P
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(fU) <= uint32(f) {
		goto P
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ec = *(*int64)(unsafe.Add(a, uint32(g+fV+f<<3)))
	if ec != 0 {
		goto bE
	}
P:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(f)
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	ef = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ef
	Fn1121(m, l0, b+640, b+624)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto b
bE:
	a2 = base.F64_convert_i32_s(f)
	if -1 < f {
		Z = f
		goto bF
	}
	if base.F64_gt(a2, float64(0)) != 0 {
		goto bG
	}
	cW = 0
bH:
	Z = cW
bF:
	if 2147483646 < uint32(Z) {
		goto Q
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(Z)) != 0 {
		goto Q
	}
	t = b + 1168
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = cX + cI
	fX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(fX) <= uint32(Z) {
		goto bI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(Z) < uint32(fY) {
		goto bJ
	}
bI:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(t))) = bN
m:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bS = ej
	c3 = gj
	goto L
bG:
	cW = -1
	goto bH
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a2
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	ei = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ei
	Fn1121(m, b+1168, b+672, b+656)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto m
bJ:
	fZ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	I = *(*int64)(unsafe.Add(a, uint32(cX+fZ+Z<<3)))
	if I == 0 {
		bO = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = bO
		*(*int64)(unsafe.Add(a, uint32(t))) = bO
		goto m
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = I
		goto m
	}
	if I&4398046511104 != 0 {
		Fn2482(m, t, I)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto m
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, k, bw, eT, eU, bx, eV, eW, by, eX, eY, eZ, e0, e1, e2, ay int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, bz, bA, fk, fl, fm, fn, bB, fo, fp, fq, fr, fs, ft, az, fu int64
	var bC, fv, fw, bD, bE, bF, fx, fy, bG, fz, fA, aA, fB, fC, fD, bH int64
	var e, bI, fE, fF, fG, fH, bJ, bK, fI, fJ, bL, fK, fL, bM, fM, fN int64
	var fO, fP, fQ, bN, fR, fS, fT, bO, fU, fV, fW, fX, fY, fZ, f0, aB int64
	var f1, f2, z, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, bP, bQ, bR, bS, gh, gi, gj, gk, bT, bU, gl, gm, bV, gn, gp int64
	var bW, gq, gr, gs, gt, gu, bX, gv, gw, aC, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, aD, gJ, aE, gK, gL, bY, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, bZ, gV, gW, gX, gY, gZ, g0, g1, g2, b0, g3 int64
	var g4, b1, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, aF, hf, hg, hh int64
	var hi int64
	var hj, b, f, n, d, i, U, aG, aH, p, b2, b3, b4, b5, V, b6 int32
	var hk, hl, b7, b8, A, aI, hm, b9, hn, ca, aJ, aK, W, cb, cc, cd int32
	var X, aL, Y, ho, ce, B, cf, cg, hp, ch, ci, hq, cj, aM, hr, hs int32
	var ck, aN, cl, cm, C, cn, ht, hu, aO, aP, aQ, hv, co, hw, q, hx int32
	var cp, cq, hy, hz, hA, Z, aR, hB, hC, cr, cs, ct, cu, cv, aa, hD int32
	var aS, aT, hE, cw, cx, hF, ab, cy, hG, cz, cA, hH, cB, aU, D, hI int32
	var cC, aV, cD, hJ, cE, E, hK, cF, hL, cG, cH, cI, hM, cJ, cK, hN int32
	var cL, cM, hO, hP, hQ, cN, hR, hS, aW, hT, hU, hV, aX, hW, hX, cO int32
	var hY, hZ, h0, h1, h2, cP, h3, h4, h5, cQ, cR, cS, h6, cT, cU, aY int32
	var h7, h8, h9, ia, ib, ic, id, cV, c, r, ac, ie, aZ, F, cW, cX int32
	var cY, cZ, ad, c0, ig, ih, c1, c2, G, a0, ii, c3, ij, c4, c5, ik int32
	var c6, ae, il, a1, a2, af, c7, c8, im, ag, a3, ah, in, c9, H, da int32
	var db, io, dc, dd, ip, de, a4, iq, ir, df, a5, dg, dh, I, di, is int32
	var it, a6, a7, a8, iu, dj, iv, s, iw, dk, ix, iy, iz, ai, a9, iA int32
	var iB, dl, dm, dn, do, dp, aj, iC, ba, bb, iD, dq, dr, iE, ak, ds int32
	var iF, dt, du, iG, dv, dw, bc, dx, iH, iI, iJ, dy, iK, dz, iL, iM int32
	var iN, dA, iO, iP, dB, iQ, iR, t, dC, dD, bd, u, al, iS, be, J int32
	var dE, am, dF, iT, iU, dG, dH, K, bf, iV, dI, iW, dJ, dK, iX, dL int32
	var an, iY, bg, bh, ao, dM, dN, iZ, ap, bi, aq, i0, dO, L, dP, dQ int32
	var i1, dR, dS, i2, dT, bj, i3, i4, dU, bk, dV, dW, N, dX, i5, i6 int32
	var bl, bm, bn, i7, dY, i8, v, i9, dZ, ja, d0, jb, ar, bo, jc, jd int32
	var d1, d2, d3, d4, d5, as, je, bp, bq, jf, d6, d7, jg, d8, at, jh int32
	var d9, ea, ji, eb, ec, br, ed, jj, jk, jl, ee, jm, ef, jn, jo, eg int32
	var eh, au, jp, ei, av, ej, ek, jq, el, O, em, jr, en, eo, js, jt int32
	var ju, jv, bs, jw, ep, P, eq, aw, er, es, jx, et, eu, jy, ev, ew int32
	var jz, ex, jA, jB, jC, jD, jE, jF, jG, Q, j, ey, ez, jH, eA, eB int32
	var eC, jI, eD, eE, jJ, eF, eG, jK, jL, jM, eH, jN, jO, bt, jP, jQ int32
	var jR, bu, jS, jT, eI, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, l, o, w, j2, eJ, j3, g, eK, j4, eL, h, j5, R, x, j6 float64
	var j7, j8, eM, eN, j9, eO, bv, ka, S, y, kb, eP, kc, kd, eQ, eR float64
	var ke, ax, kf, eS float64
	T = 0
	hj = m.G0
	b = hj - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = T
	j1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(j1)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 7 {
		goto d
	}
	if f == 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = d + f
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if U != 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = aG * 20
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = aH + p
	if base.I32_wrap_i64(k) != 5 {
		goto ac
	}
	if aH < 1 {
		goto i
	}
	b3 = base.I32_trunc_sat_f64_u(l)
	b4 = 2147483647
	if uint32(b3) < uint32(b4) {
		goto ad
	}
	b5 = b4
ae:
	V = p
af:
	b6 = d + V
	hk = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if hk != b5 {
		goto ag
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	if hl&255 == 5 {
		q = V
		goto k
	}
ag:
	b7 = V + 20
	if b7 < b2 {
		V = b7
		goto af
	}
d:
	if n != 33 {
		goto ah
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	Fn1132(m, b+1104, b+48, b+32, b+16, b)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_eq(j3, float64(0)) != 0 {
		goto ai
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
f:
	m.G0 = b + 1120
	return
q:
	Fn2501(m, 42, 4656)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2501(m, 42, 4816)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2501(m, 42, 4776)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2501(m, 42, 4736)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cV = base.I32_trunc_sat_f64_u(eL)
	if cV == 0 {
		goto am
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = c + cV
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if ac != 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eL
	ie = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = ie * 20
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cW = aZ + F
	if base.I32_wrap_i64(e) != 5 {
		goto ao
	}
	if aZ < 1 {
		goto c
	}
	cX = base.I32_trunc_sat_f64_u(h)
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto ap
	}
	cZ = cY
aq:
	ad = F
ar:
	c0 = c + ad
	ig = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	if ig != cZ {
		goto as
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c0+18))))
	if ih&255 == 5 {
		s = ad
		goto l
	}
as:
	c1 = ad + 20
	if c1 < cW {
		ad = c1
		goto ar
	}
c:
	if n != 7 {
		goto at
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bM
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fM
	dx = base.I32_wrap_i64(bM)
	if dx == 7 {
		goto u
	}
	if dx != 33 {
		goto au
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fO
	Fn1131(m, b+1088, b+512)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
v:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fT
av:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = z
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f3
	if z == 0 {
		goto j
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if z != 7 {
		goto aw
	}
	if base.I32_trunc_sat_f64_u(eN) == 0 {
		goto j
	}
aw:
	dB = base.I32_wrap_i64(z)
	if dB == 7 {
		bP = z
		eO = eN
		goto w
	}
	if dB != 33 {
		goto ax
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gb
	Fn1132(m, b+1104, b+480, b+464, b+448, b+432)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
	goto f
x:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fA
	Fn1129(m, b+1104, b+768)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fB
	if base.I32_wrap_i64(aA) == 7 {
		bH = aA
		goto t
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto f
y:
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(j4) != 0 {
		goto q
	}
	goto x
o:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bG
	goto y
ai:
	Fn2501(m, 42, 46872)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if base.I32_wrap_i64(bB) == 7 {
		bH = bB
		goto t
	}
	if 11 < uint32(n+-80) {
		goto ay
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ft
	Fn1126(m, l0, b+752, b+736, b+720)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto f
m:
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e2
	hI = *(*int32)(unsafe.Add(a, _consts[9]))
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cC = d + base.I32_trunc_sat_f64_u(j2)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+6)))
	if aV != 0 {
		goto az
	}
	cD = cC + 12
aA:
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if aV != 0 {
		goto aB
	}
	cE = 20
aC:
	E = D + -1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(d+hJ+cE*E+16))))
	if hK&9 != 8 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if hL != 0 {
		goto aD
	}
	cG = d + cF + E*20
	*(*uint8)(unsafe.Add(a, uint32(cG)+17)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(cG)+8)) = eJ
aE:
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto h
	}
	hM = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if cJ == hM {
		goto h
	}
	cK = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cJ) {
		goto aF
	}
	hN = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = int32(uint32(f) >> 5)
	cM = hN + cL&134217472 + cL&224
	e3 = *(*int64)(unsafe.Add(a, uint32(cM)))
	e4 = *(*int64)(unsafe.Add(a, uint32(cM)+16))
	if e3&(int64(1)<<(uint(base.I64_extend_i32_u(cK))%64))&(e4^-1) == 0 {
		goto aG
	}
aF:
	hO = *(*int32)(unsafe.Add(a, _consts[3]))
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(f)>>9)))) = uint8(hP)
aG:
	hQ = *(*int32)(unsafe.Add(a, _consts[8]))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+cK))))
	if cN == 7 {
		goto h
	}
	if cN == 246 {
		goto h
	}
	hR = 7
	hS = *(*int32)(unsafe.Add(a, _consts[95]))
	aW = int32(uint32(f) >> 13)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS+aW))))
	switch hT + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
h:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e6
	goto f
i:
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e0
	goto e
z:
	if base.F64_lt(w, float64(0)) != 0 {
		goto aJ
	}
	cB = 2147483647
aK:
	if base.F64_ne(w, w) != 0 {
		goto aL
	}
	aU = cB
aM:
	if aU != 0 {
		D = aU
		goto m
	}
	goto d
ab:
	if base.I32_wrap_i64(k) != 5 {
		goto aN
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cq == 0 {
		goto i
	}
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[9]))
	hA = *(*int32)(unsafe.Add(a, uint32(d+hz+U*24)+8))
	Z = hA + d + 17
	aR = hy
aO:
	hB = *(*int32)(unsafe.Add(a, uint32(Z+-5)))
	if hB != base.I32_trunc_sat_f64_u(l) {
		goto aP
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hC&255 == 5 {
		goto aQ
	}
aP:
	cr = aR + 1
	if cq != cr {
		Z = Z + 12
		aR = cr
		goto aO
	}
	goto d
k:
	if q == 0 {
		goto d
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = base.F64_add(base.F64_div(base.F64_convert_i32_s(q-hx), float64(20)), float64(1))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cp = base.I32_trunc_sat_f64_s(w)
	if cp != 0 {
		D = cp
		goto m
	}
	goto d
ac:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b8&8 != 0 {
		goto aR
	}
	if aH < 1 {
		goto i
	}
	A = p
aS:
	aI = d + A
	hm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if hm != l4 {
		goto aT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if b9 == base.I32_trunc_sat_f64_u(l) {
		q = A
		goto k
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(aI+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(b9)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bw
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eU
	hn = Fn2594(m, b+912, b+896)
	a = m.M
	if hn != 0 {
		q = A
		goto k
	}
aT:
	ca = A + 20
	if ca < b2 {
		A = ca
		goto aS
	}
	goto d
ad:
	b5 = b3
	goto ae
aR:
	if b8&32 == 0 {
		goto aU
	}
	aJ = d + p
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+19)))
	W = aK & 31
	cb = int32(1) << (uint(aK) % 32)
	if cb < 16 {
		X = 0
		goto A
	}
	if 15 < uint32(W) {
		goto aV
	}
	o = base.F64_convert_i32_u(int32(5) << (uint(W) % 32))
aW:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto B
	}
	X = base.I32_trunc_sat_f64_s(o)
A:
	aL = int32(int64(aJ) + int64(int32(20)<<(uint(aK)%32)))
	if X == 0 {
		goto aX
	}
	base.MemoryFill(m, aL, int32(0), X)
aX:
	if aG < 1 {
		goto aY
	}
	Y = 0
aZ:
	ho = *(*int32)(unsafe.Add(a, uint32(aJ+Y*20)))
	ce = ho
a0:
	B = ce & int32(int64(int32(2)<<(uint(W)%32))+int64(int32(-1)))
	if cb < 32769 {
		goto a1
	}
	cf = 2
	cg = aL + int32(uint32(B)>>(uint(cf)%32))*20 + B<<(uint(cf)%32)&12
	hp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hp != 0 {
		goto C
	}
	ch = Y + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	aM = ch
a2:
	if aM != aG {
		Y = aM
		goto aZ
	}
aY:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	hs = hr & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(hs)
aU:
	ck = d + p
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+19)))
	cl = int32(int64(ck) + int64(int32(20)<<(uint(aN)%32)))
	cm = l4
a3:
	C = cm & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aN)%32) < 32769 {
		goto a4
	}
	cn = 2
	ht = *(*int32)(unsafe.Add(a, uint32(cl+int32(uint32(C)>>(uint(cn)%32))*20+C<<(uint(cn)%32)&12)))
	aO = ht
a5:
	if aO == 0 {
		goto d
	}
	aP = p + -20 + aO*20
	aQ = d + aP
	hv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if hv != l4 {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if co == base.I32_trunc_sat_f64_u(l) {
		q = aP
		goto k
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(co)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eW
	hw = Fn2594(m, b+944, b+928)
	a = m.M
	if hw != 0 {
		q = aP
		goto k
	}
a6:
	cm = C + 1
	goto a3
B:
	if base.F64_lt(o, float64(0)) != 0 {
		goto a7
	}
	cc = 2147483647
a8:
	if base.F64_ne(o, o) != 0 {
		goto a9
	}
	cd = cc
ba:
	X = cd
	goto A
aV:
	o = base.F64_convert_i32_s(int32(10) << (uint(W) % 32))
	goto aW
a7:
	cc = -2147483648
	goto a8
a9:
	cd = 0
	goto ba
bb:
	cj = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(cj)
	aM = cj
	goto a2
C:
	ce = B + 1
	goto a0
a1:
	ci = aL + B>>3*20 + B<<1&14
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if hq == 0 {
		goto bb
	}
	goto C
a4:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(cl+C>>3*20+C<<1&14))))
	aO = hu
	goto a5
aQ:
	D = aR + 1
	goto m
aN:
	if U == 1 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, _consts[9]))
	ct = U * 24
	cu = cs + ct
	cv = d + cu
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+6)))
	if 11 < uint32(aa) {
		goto bc
	}
	if aa == 0 {
		goto i
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	aS = d + hD + 8
	aT = 0
bd:
	hE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if hE == l4 {
		goto be
	}
	cw = aT + 1
	if aa != cw {
		aS = aS + 12
		aT = cw
		goto bd
	}
	goto d
D:
	hG = *(*int32)(unsafe.Add(a, uint32(d+cy+ct)+8))
	cz = d + hG + ab*12
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == base.I32_trunc_sat_f64_u(l) {
		D = ab
		goto m
	}
	by = int64(*(*uint8)(unsafe.Add(a, uint32(cz+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eY
	hH = Fn2594(m, b+976, b+960)
	a = m.M
	if hH != 0 {
		D = ab
		goto m
	}
	goto d
be:
	ab = aT + 1
	cy = cs
	goto D
bc:
	cx = Fn1585(m, cu, aa, l4)
	a = m.M
	if cx == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = cx
	cy = hF
	goto D
aJ:
	cB = -2147483648
	goto aK
aL:
	aU = 0
	goto aM
az:
	cD = d + hI + aV*24 + 8
	goto aA
aB:
	cE = 12
	goto aC
aD:
	cH = d + cF
	cI = E << 3
	*(*float64)(unsafe.Add(a, uint32(cH+cI+E&-8+8))) = eJ
	*(*uint8)(unsafe.Add(a, uint32(cH+E+cI&-64))) = uint8(ay)
	goto aE
E:
	h0 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(f)>>4)))) = uint8(hR)
	goto h
aI:
	if f&8191 != 0 {
		goto h
	}
	goto E
aH:
	hU = 0
	hV = *(*int32)(unsafe.Add(a, _consts[96]))
	aX = hV + aW*12
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	if hW&8 == hU {
		cO = aW
		goto bf
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cO = hX
bf:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	hZ = base.I32_rem_u_s(f-cO<<13, hY)
	if hZ == 0 {
		goto E
	}
	goto h
ah:
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fi
	if n != 9 {
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = h2 + f
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+20)))
	if h3 != 0 {
		goto e
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fj&4294967167 != 67 {
		goto e
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bz
	bA = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bA
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	h4 = Fn2594(m, b+880, b+864)
	a = m.M
	if h4 == 0 {
		goto e
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h5 != 1 {
		goto e
	}
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(g, base.F64_trunc(g)) != 0 {
		goto e
	}
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto bg
	}
	if base.F64_lt(base.F64_div(float64(1), g), float64(0)) != 0 {
		goto e
	}
bg:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto F
	}
	cS = base.I32_trunc_sat_f64_s(g)
bh:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = cS
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	goto f
a:
	return
F:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bi
	}
	cQ = 2147483647
bj:
	if base.F64_ne(g, g) != 0 {
		goto bk
	}
	cR = cQ
bl:
	cS = cR
	goto bh
bi:
	cQ = -2147483648
	goto bj
bk:
	cR = 0
	goto bl
ay:
	if n != 36 {
		goto x
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+f)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fu
	aY = Fn1083(m, b+848)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if aY == -1 {
		goto bm
	}
	if !(aY < cU) {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(aY)
	bE = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fy
	Fn1086(m, b+992, b+832, b+816)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if ib != 0 {
		goto q
	}
	goto y
bm:
	if base.I32_wrap_i64(az) != 195 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eK
	h8 = *(*int32)(unsafe.Add(a, uint32(cT+base.I32_trunc_sat_f64_u(eK))))
	if h8 != 6 {
		goto o
	}
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fw
	bD = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	h9 = Fn2594(m, b+800, b+784)
	a = m.M
	if h9 == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(cU)
	goto q
G:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = he
	kf = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	j = base.I32_trunc_sat_f64_u(kf)
	ey = c + j
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(l3)))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ey)+6)))
	if jH != 0 {
		goto bn
	}
	eA = c + ez + Q*20
	*(*uint8)(unsafe.Add(a, uint32(eA)+17)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(eA)+8)) = eS
bo:
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto g
	}
	if j == 0 {
		goto g
	}
	jI = 0
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	if eD == jI {
		goto g
	}
	eE = int32(uint32(j) >> 4)
	if uint32(j) < uint32(eD) {
		goto bp
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[2]))
	eF = int32(uint32(j) >> 5)
	eG = jJ + eF&134217472 + eF&224
	hf = *(*int64)(unsafe.Add(a, uint32(eG)))
	hg = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	if hf&(int64(1)<<(uint(base.I64_extend_i32_u(eE))%64))&(hg^-1) == 0 {
		goto bq
	}
bp:
	jK = *(*int32)(unsafe.Add(a, _consts[3]))
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(jK+int32(uint32(j)>>9)))) = uint8(jL)
bq:
	jM = *(*int32)(unsafe.Add(a, _consts[8]))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(jM+eE))))
	if eH == 7 {
		goto g
	}
	if eH == 246 {
		goto g
	}
	jN = 7
	jO = *(*int32)(unsafe.Add(a, _consts[95]))
	bt = int32(uint32(j) >> 13)
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+bt))))
	switch jP + -1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
g:
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hi
	goto f
j:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g2
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b0
	ex = base.I32_wrap_i64(b0)
	if ex == 7 {
		goto H
	}
	if ex != 33 {
		goto bt
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g4
	Fn1245(m, b+1104, b+128)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(b1+-1) {
		goto bu
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	eR = float64(0)
	ax = base.F64_convert_i32_u(base.F64_gt(eQ, eR) | base.F64_lt(eQ, eR) ^ 1)
r:
	if base.F64_ne(ax, float64(0)) != 0 {
		goto aj
	}
bv:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	jF = Fn1514(m, b+80, b+64, l4, 14)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	Q = jF
	goto G
I:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gU
	kd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	eq = c + base.I32_trunc_sat_f64_u(kd)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(eq)+6)))
	er = eq + 12
	if aw != 0 {
		goto bw
	}
	es = er
bx:
	jx = *(*int32)(unsafe.Add(a, uint32(es)))
	if aw != 0 {
		goto by
	}
	et = 20
bz:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c+jx+et*P+16))))
	if eu&1 == 0 {
		goto bA
	}
	jy = *(*int32)(unsafe.Add(a, uint32(er)))
	if aw != 0 {
		goto bB
	}
	ev = P*20 + 8
bC:
	ew = *(*int32)(unsafe.Add(a, uint32(c+ev+jy)+4))
	if ew == 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ew)
	bZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gZ
	Fn1682(m, b+1104, b+288, b+272, b+256)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g1
	goto f
s:
	jw = *(*int32)(unsafe.Add(a, _consts[9]))
	ep = jw
	P = bs + -1
	goto I
bD:
	Fn2501(m, 42, 4656)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn2501(m, 42, 4736)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2501(m, 42, 4704)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gL
	jp = *(*int32)(unsafe.Add(a, _consts[9]))
	kc = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ei = c + base.I32_trunc_sat_f64_u(kc)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+6)))
	ej = ei + 12
	if av != 0 {
		goto bF
	}
	ek = ej
bG:
	jq = *(*int32)(unsafe.Add(a, uint32(ek)))
	if av != 0 {
		goto bH
	}
	el = 20
bI:
	O = au + -1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c+jq+el*O+16))))
	if em&1 == 0 {
		goto bJ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ej)))
	if av != 0 {
		goto bK
	}
	en = O*20 + 8
bL:
	eo = *(*int32)(unsafe.Add(a, uint32(c+en+jr)+4))
	if eo == 0 {
		goto bE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(eo)
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gQ
	Fn1682(m, b+1104, b+592, b+576, b+560)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	goto f
bM:
	au = a9 + 1
	goto p
J:
	if bc != 0 {
		au = bc
		goto p
	}
	goto c
K:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bN
	}
	dv = 2147483647
bO:
	if base.F64_ne(x, x) != 0 {
		goto bP
	}
	dw = dv
bQ:
	bc = dw
	goto J
an:
	if base.I32_wrap_i64(e) != 5 {
		goto bR
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if dk == 0 {
		goto c
	}
	ix = 0
	iy = *(*int32)(unsafe.Add(a, _consts[9]))
	iz = *(*int32)(unsafe.Add(a, uint32(c+iy+ac*24)+8))
	ai = iz + c + 17
	a9 = ix
bS:
	iA = *(*int32)(unsafe.Add(a, uint32(ai+-5)))
	if iA != base.I32_trunc_sat_f64_u(h) {
		goto bT
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if iB&255 == 5 {
		goto bM
	}
bT:
	dl = a9 + 1
	if dk != dl {
		ai = ai + 12
		a9 = dl
		goto bS
	}
	goto c
l:
	if s == 0 {
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-iw), float64(20)), float64(1))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto K
	}
	bc = base.I32_trunc_sat_f64_s(x)
	goto J
ao:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c2&8 != 0 {
		goto bU
	}
	if aZ < 1 {
		goto c
	}
	G = F
bV:
	a0 = c + G
	ii = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ii != l4 {
		goto bW
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if c3 == base.I32_trunc_sat_f64_u(h) {
		s = G
		goto l
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(a0+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(c3)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bI
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fF
	ij = Fn2594(m, b+624, b+608)
	a = m.M
	if ij != 0 {
		s = G
		goto l
	}
bW:
	c4 = G + 20
	if c4 < cW {
		G = c4
		goto bV
	}
	goto c
ap:
	cZ = cX
	goto aq
bU:
	if c2&32 == 0 {
		goto bX
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fH
	c5 = b + 1104
	ik = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	j5 = *(*float64)(unsafe.Add(a, uint32(b+672)))
	ae = c6 + base.I32_trunc_sat_f64_u(j5)
	il = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a1 = c6 + il
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+19)))
	af = a2 & 31
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c8 = int32(1) << (uint(a2) % 32)
	if c8 < 16 {
		ag = ik
		goto L
	}
	if 15 < uint32(af) {
		goto bY
	}
	R = base.F64_convert_i32_u(int32(5) << (uint(af) % 32))
bZ:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto M
	}
	ag = base.I32_trunc_sat_f64_s(R)
L:
	a3 = int32(int64(a1) + int64(int32(20)<<(uint(a2)%32)))
	if ag == 0 {
		goto b0
	}
	base.MemoryFill(m, a3, int32(0), ag)
b0:
	if c7 < 1 {
		goto b1
	}
	ah = 0
b2:
	in = *(*int32)(unsafe.Add(a, uint32(a1+ah*20)))
	c9 = in
b3:
	H = c9 & int32(int64(int32(2)<<(uint(af)%32))+int64(int32(-1)))
	if c8 < 32769 {
		goto b4
	}
	da = 2
	db = a3 + int32(uint32(H)>>(uint(da)%32))*20 + H<<(uint(da)%32)&12
	io = *(*int32)(unsafe.Add(a, uint32(db)))
	if io != 0 {
		goto N
	}
	dc = ah + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	a4 = dc
b5:
	if a4 != c7 {
		ah = a4
		goto b2
	}
b1:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(c5))) = bJ
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = bJ
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	ir = iq & 223
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(ir)
bX:
	df = c + F
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+19)))
	dg = int32(int64(df) + int64(int32(20)<<(uint(a5)%32)))
	dh = l4
b6:
	I = dh & int32(int64(int32(2)<<(uint(a5)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a5)%32) < 32769 {
		goto b7
	}
	di = 2
	is = *(*int32)(unsafe.Add(a, uint32(dg+int32(uint32(I)>>(uint(di)%32))*20+I<<(uint(di)%32)&12)))
	a6 = is
b8:
	if a6 == 0 {
		goto c
	}
	a7 = F + -20 + a6*20
	a8 = c + a7
	iu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if iu != l4 {
		goto b9
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if dj == base.I32_trunc_sat_f64_u(h) {
		s = a7
		goto l
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dj)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bK
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fJ
	iv = Fn2594(m, b+656, b+640)
	a = m.M
	if iv != 0 {
		s = a7
		goto l
	}
b9:
	dh = I + 1
	goto b6
M:
	im = Fn2490(m, R)
	a = m.M
	ag = im
	goto L
bY:
	R = base.F64_convert_i32_s(int32(10) << (uint(af) % 32))
	goto bZ
ca:
	de = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(dd))) = uint16(de)
	a4 = de
	goto b5
N:
	c9 = H + 1
	goto b3
b4:
	dd = a3 + H>>3*20 + H<<1&14
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if ip == 0 {
		goto ca
	}
	goto N
b7:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(dg+I>>3*20+I<<1&14))))
	a6 = it
	goto b8
bR:
	if ac == 1 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, _consts[9]))
	dn = ac * 24
	do = dm + dn
	dp = c + do
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(dp)+6)))
	if 11 < uint32(aj) {
		goto cb
	}
	if aj == 0 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	ba = c + iC + 8
	bb = 0
cc:
	iD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if iD == l4 {
		goto cd
	}
	dq = bb + 1
	if aj != dq {
		ba = ba + 12
		bb = dq
		goto cc
	}
	goto c
O:
	iF = *(*int32)(unsafe.Add(a, uint32(c+ds+dn)+8))
	dt = c + iF + ak*12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == base.I32_trunc_sat_f64_u(h) {
		au = ak
		goto p
	}
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(dt+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(du)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bL
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fL
	iG = Fn2594(m, b+704, b+688)
	a = m.M
	if iG == 0 {
		goto c
	}
	au = ak
	goto p
cd:
	ak = bb + 1
	ds = dm
	goto O
cb:
	dr = Fn1585(m, do, aj, l4)
	a = m.M
	if dr == 0 {
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = dr
	ds = iE
	goto O
bN:
	dv = -2147483648
	goto bO
bP:
	dw = 0
	goto bQ
at:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bO
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fU
	dz = base.I32_wrap_i64(bO)
	if dz == 7 {
		goto P
	}
	if dz != 33 {
		goto ce
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fW
	Fn1131(m, b+1088, b+544)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aB = fX
	eM = j7
cf:
	if base.I32_wrap_i64(aB) == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eM
cg:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f2
	goto av
u:
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dy = c + base.I32_trunc_sat_f64_u(j6)
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(dy)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fR
	iK = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(iK)
	goto v
au:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fQ
	Fn1129(m, b+1104, b+496)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iJ == 7 {
		goto u
	}
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bN
	goto v
Q:
	Fn1412(m, b+1104, n)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto cg
P:
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dA = c + base.I32_trunc_sat_f64_u(j8)
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(dA)+5)))
	iO = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	aB = f0
	eM = base.F64_convert_i32_s(iO)
	goto cf
ce:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fZ
	Fn1129(m, b+1104, b+528)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if iN != 7 {
		goto Q
	}
	goto P
w:
	t = base.I32_trunc_sat_f64_u(h)
	dC = 2147483647
	if uint32(t) < uint32(dC) {
		goto ch
	}
	dD = dC
ci:
	bQ = e & 4294967295
	bR = bP
	bv = eO
cj:
	bd = base.I32_trunc_sat_f64_u(bv)
	if bd == 0 {
		goto b
	}
	u = c + bd
	al = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	if al != 0 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bv
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	be = iS * 20
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dE = be + J
	if bQ != 5 {
		goto cl
	}
	if be < 1 {
		goto b
	}
	am = J
cm:
	dF = c + am
	iT = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	if iT != dD {
		goto cn
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dF+18))))
	if iU&255 == 5 {
		v = am
		goto n
	}
cn:
	dG = am + 20
	if dG < dE {
		am = dG
		goto cm
	}
b:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bW
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gq
	ed = base.I32_wrap_i64(bW)
	if ed == 7 {
		goto R
	}
	if ed != 33 {
		goto co
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gs
	Fn1131(m, b+1088, b+240)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
S:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gw
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	ef = base.I32_wrap_i64(aC)
	if ef == 7 {
		aE = aC
		goto T
	}
	if ef != 33 {
		goto cp
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	Fn1132(m, b+1104, b+208, b+192, b+176, b+160)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gG
	goto f
ax:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gf
	Fn1129(m, b+1008, b+416)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bP = gg
	eO = j9
	goto w
ch:
	dD = t
	goto ci
U:
	if br != 0 {
		bs = br
		goto s
	}
	goto b
V:
	if base.F64_lt(y, float64(0)) != 0 {
		goto cq
	}
	eb = 2147483647
cr:
	if base.F64_ne(y, y) != 0 {
		goto cs
	}
	ec = eb
ct:
	br = ec
	goto U
ck:
	if bQ != 5 {
		goto cu
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if dZ == 0 {
		goto b
	}
	ja = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[9]))
	jb = *(*int32)(unsafe.Add(a, uint32(c+d0+al*24)+8))
	ar = c + 17 + jb
	bo = ja
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if jc != t {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if jd&255 == 5 {
		ep = d0
		P = bo
		goto I
	}
cw:
	d1 = bo + 1
	if dZ != d1 {
		ar = ar + 12
		bo = d1
		goto cv
	}
	goto b
n:
	if v == 0 {
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(v-i9), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto V
	}
	br = base.I32_trunc_sat_f64_s(y)
	goto U
cl:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dH&8 != 0 {
		goto cx
	}
	if be < 1 {
		goto b
	}
	K = J
cy:
	bf = c + K
	iV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if iV != l4 {
		goto cz
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if dI == t {
		v = K
		goto n
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(bf+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dI)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gi
	iW = Fn2594(m, b+320, b+304)
	a = m.M
	if iW != 0 {
		v = K
		goto n
	}
cz:
	dJ = K + 20
	if dJ < dE {
		K = dJ
		goto cy
	}
	goto b
cx:
	if dH&32 == 0 {
		goto cA
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gk
	dK = b + 1104
	iX = 0
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	ka = *(*float64)(unsafe.Add(a, uint32(b+368)))
	an = dL + base.I32_trunc_sat_f64_u(ka)
	iY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bg = dL + iY
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+19)))
	ao = bh & 31
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	dN = int32(1) << (uint(bh) % 32)
	if dN < 16 {
		ap = iX
		goto W
	}
	if 15 < uint32(ao) {
		goto cB
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
cC:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto X
	}
	ap = base.I32_trunc_sat_f64_s(S)
W:
	bi = int32(int64(bg) + int64(int32(20)<<(uint(bh)%32)))
	if ap == 0 {
		goto cD
	}
	base.MemoryFill(m, bi, int32(0), ap)
cD:
	if dM < 1 {
		goto cE
	}
	aq = 0
cF:
	i0 = *(*int32)(unsafe.Add(a, uint32(bg+aq*20)))
	dO = i0
cG:
	L = dO & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if dN < 32769 {
		goto cH
	}
	dP = 2
	dQ = bi + int32(uint32(L)>>(uint(dP)%32))*20 + L<<(uint(dP)%32)&12
	i1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if i1 != 0 {
		goto Y
	}
	dR = aq + 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	bj = dR
cI:
	if bj != dM {
		aq = bj
		goto cF
	}
cE:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(dK))) = bT
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = bT
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	i4 = i3 & 223
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(i4)
cA:
	dU = c + J
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+19)))
	dV = int32(int64(dU) + int64(int32(20)<<(uint(bk)%32)))
	dW = l4
cJ:
	N = dW & int32(int64(int32(2)<<(uint(bk)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bk)%32) < 32769 {
		goto cK
	}
	dX = 2
	i5 = *(*int32)(unsafe.Add(a, uint32(dV+int32(uint32(N)>>(uint(dX)%32))*20+N<<(uint(dX)%32)&12)))
	bl = i5
cL:
	if bl == 0 {
		goto b
	}
	bm = J + -20 + bl*20
	bn = c + bm
	i7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if i7 != l4 {
		goto cM
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if dY == t {
		v = bm
		goto n
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(dY)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gm
	i8 = Fn2594(m, b+352, b+336)
	a = m.M
	if i8 != 0 {
		v = bm
		goto n
	}
cM:
	dW = N + 1
	goto cJ
X:
	iZ = Fn2490(m, S)
	a = m.M
	ap = iZ
	goto W
cB:
	S = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto cC
cN:
	dT = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(dS))) = uint16(dT)
	bj = dT
	goto cI
Y:
	dO = L + 1
	goto cG
cH:
	dS = bi + L>>3*20 + L<<1&14
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if i2 == 0 {
		goto cN
	}
	goto Y
cK:
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(dV+N>>3*20+N<<1&14))))
	bl = i6
	goto cL
cu:
	if al == 1 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[9]))
	d3 = al * 24
	d4 = d2 + d3
	d5 = c + d4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+6)))
	if 11 < uint32(as) {
		goto cO
	}
	if as == 0 {
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	bp = c + je + 8
	bq = 0
cP:
	jf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if jf == l4 {
		goto cQ
	}
	d6 = bq + 1
	if as != d6 {
		bp = bp + 12
		bq = d6
		goto cP
	}
	goto b
Z:
	jh = *(*int32)(unsafe.Add(a, uint32(c+d8+d3)+8))
	d9 = c + jh + at*12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea == t {
		bs = at
		goto s
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(d9+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(ea)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gp
	ji = Fn2594(m, b+400, b+384)
	a = m.M
	if ji == 0 {
		goto b
	}
	bs = at
	goto s
cQ:
	d8 = d2
	at = bq + 1
	goto Z
cO:
	d7 = Fn1585(m, d4, as, l4)
	a = m.M
	if d7 == 0 {
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, _consts[9]))
	d8 = jg
	at = d7
	goto Z
cq:
	eb = -2147483648
	goto cr
cs:
	ec = 0
	goto ct
R:
	kb = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ee = c + base.I32_trunc_sat_f64_u(kb)
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(ee)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gv
	jm = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(jm)
	goto S
co:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gu
	Fn1129(m, b+1104, b+224)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if jl == 7 {
		goto R
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bX
	goto S
T:
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	eg = base.I32_trunc_sat_f64_u(eP)
	if eg == bd {
		goto j
	}
	eh = 0
	if base.B2i32(aE == 7)&base.B2i32(eg == eh) == eh {
		bR = aE
		bv = eP
		goto cj
	}
	goto j
cp:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gI
	Fn1129(m, b+1104, b+144)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gJ
	if aD == 0 {
		goto j
	}
	aE = aD
	goto T
bJ:
	if em&8 == 0 {
		goto bD
	}
	Q = O
	goto G
bF:
	ek = c + jp + av*24 + 8
	goto bG
bH:
	el = 12
	goto bI
bK:
	en = O<<3 + O&-8 + 8
	goto bL
bA:
	if eu&8 == 0 {
		goto ak
	}
	goto j
bw:
	es = c + ep + aw*24 + 8
	goto bx
by:
	et = 12
	goto bz
bB:
	ev = P<<3 + P&-8 + 8
	goto bC
H:
	ke = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ke))+4)))
	ax = base.F64_convert_i32_u(jE & 1)
	goto r
bt:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g8
	Fn1129(m, b+1088, b+96)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if jD != 7 {
		goto bv
	}
	goto H
bu:
	if base.B2i32(b1 == 0) != 0 {
		ax = base.F64_convert_i32_u(int32(1))
		goto r
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g6
	jB = Fn2487(m, b+112)
	a = m.M
	ax = base.F64_convert_i32_u(base.B2i32(jB == 0))
	goto r
bn:
	eB = c + ez
	eC = Q << 3
	*(*float64)(unsafe.Add(a, uint32(eB+eC+Q&-8+8))) = eS
	*(*uint8)(unsafe.Add(a, uint32(eB+Q+eC&-64))) = uint8(aF)
	goto bo
aa:
	jW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(jW+int32(uint32(j)>>4)))) = uint8(jN)
	goto g
bs:
	if j&8191 != 0 {
		goto g
	}
	goto aa
br:
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[96]))
	bu = jR + bt*12
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+2)))
	if jS&8 == jQ {
		eI = bt
		goto cR
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	eI = jT
cR:
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	jV = base.I32_rem_u_s(j-eI<<13, jU)
	if jV == 0 {
		goto aa
	}
	goto g
	goto g
}
func Fn1489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, aI, o, v, U, p, aJ, C, aK, aL, aM, aN, q, aO, D int64
	var aP, aQ, V, aR, aS, W, aT, aU, X, r, Y, aV, aW, Z, aa, aX int64
	var ab, aY, aZ, ac, s, ad, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, I, t, bh, i, bi, bj, bk, bl, ae int64
	var u, af, ag, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var J, bx, by, j, bz, d, bA, K, L, ah, bB, N, O, ai, bC, bD float64
	var w, P, aj, ak, B, al, am, k, bE, bF, Q, bG, l, an, bH float64
	var bI, b, e, ao, c, x, bJ, bK, ap, bL, y, bM, bN, aq, ar, as int32
	var E, n, at, au, bO, bP, bQ, av, bR, F, aw, bS, bT, bU, bV, bW int32
	var bX, bY, ax, bZ, b0, b1, b2, b3, b4, b5, ay, b6, b7, az, z, g int32
	var aA, R, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aB, ci, S, cj int32
	var ck, cl, aC, cm, aD, aE, aF, T, G, cn, co, cp, cq, A, cr, aG int32
	var H, aH, cs, ct int32
	f = 0
	J = float64(0)
	bI = m.G0
	b = bI - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = base.I32_trunc_sat_f64_u(bx)
	c = e + ao
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto x
	}
	o = f
	y = x
	j = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = j
	if uint32(y) < 7 {
		d = J
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bM) < 7 {
		d = J
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int64)(unsafe.Add(a, uint32(e+bN)+48))
	if v == 0 {
		d = J
		goto d
	}
	if 18444492273895866367 < uint64(v) {
		goto y
	}
	d = base.F64_reinterpret_i64(v)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	E = base.I32_trunc_sat_f64_s(d)
z:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	n = base.I32_wrap_i64(o)
	at = n + -80
	if uint32(at) < 12 {
		goto j
	}
	au = n + -11
	if 27 < uint32(au) {
		goto A
	}
	if int32(1)<<(uint(au)%32)&134217731 != 0 {
		goto j
	}
A:
	switch n + -67 {
	case 0, 5:
		goto j
	case 1, 2, 3, 4:
		goto p
	default:
	}
	if n != 195 {
		goto p
	}
j:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bO) < 3 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bP) < 3 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+bQ)+16))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto B
	}
	L = base.F64_reinterpret_i64(p)
C:
	ah = float64(0)
	F = base.F64_gt(L, ah) | base.F64_lt(L, ah) ^ 1
l:
	if 11 < uint32(at) {
		goto q
	}
	if F == 0 {
		goto q
	}
	aw = e + base.I32_trunc_sat_f64_u(j)
	bS = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bS-bT+e+-4)))
	if bU <= -1 {
		goto D
	}
q:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn1088(m, b+352, b+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
e:
	Q = float64(0)
	I = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cf) < 3 {
		i = I
		l = Q
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cg) < 3 {
		i = I
		l = Q
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+ch)+16))
	if t == 0 {
		i = I
		l = Q
		goto f
	}
	if 18444492273895866367 < uint64(t) {
		goto E
	}
	i = 1
	l = base.F64_reinterpret_i64(t)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	if 1 < uint64(i+-1) {
		goto F
	}
	an = float64(0)
	S = base.F64_gt(l, an) | base.F64_lt(l, an) ^ 1
r:
	if base.B2i32(n != 12)&base.B2i32(E != 0)&S != 1 {
		goto G
	}
	if n != 11 {
		goto H
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
I:
	if E != 1 {
		goto J
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
s:
	m.G0 = b + 400
	return
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ == 0 {
		o = f
		y = x
		j = float64(0)
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bK)))
	if base.B2i32(h == 0) != 0 {
		o = f
		y = x
		j = float64(0)
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
		o = 1
		y = x
		j = base.F64_reinterpret_i64(h)
		goto c
	}
	if h&4398046511104 != 0 {
		ap = b + 384
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		bL = *(*int32)(unsafe.Add(a, uint32(c)))
		aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
		by = *(*float64)(unsafe.Add(a, uint32(b)+384))
		o = aI
		y = bL
		j = by
		goto c
	}
	o = int64(uint64(h)>>43) & 255
	y = x
	j = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
y:
	if v&4398046511104 != 0 {
		aq = b + 384
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		bz = *(*float64)(unsafe.Add(a, uint32(b)+384))
		d = bz
		goto d
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
o:
	if base.F64_lt(d, float64(0)) != 0 {
		goto K
	}
	ar = 2147483647
L:
	if base.F64_ne(d, d) != 0 {
		goto M
	}
	as = ar
N:
	E = as
	goto z
K:
	ar = -2147483648
	goto L
M:
	as = 0
	goto N
m:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	goto e
t:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	Fn1086(m, b+320, b+176, b+160)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto m
D:
	Fn2501(m, 42, 4240)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bW) < 3 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bX) < 3 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+bY)+16))
	if q == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(q) {
		goto O
	}
	O = base.F64_reinterpret_i64(q)
P:
	ai = float64(0)
	if base.F64_gt(O, ai)|base.F64_lt(O, ai) != 1 {
		goto b
	}
	goto e
Q:
	if base.B2i32(C == 0) == 0 {
		goto R
	}
	F = 1
	goto l
u:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	if 1 < uint64(C+-1) {
		goto Q
	}
	L = K
	goto C
S:
	K = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	C = int64(uint64(p)>>43) & 255
	goto u
k:
	F = 1
	goto l
B:
	if p&4398046511104 == 0 {
		goto S
	}
	av = b + 384
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = bA
	C = aJ
	goto u
R:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	bR = Fn2487(m, b+80)
	a = m.M
	F = base.B2i32(bR == 0)
	goto l
a:
	return
b:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	W = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	Fn1121(m, b+336, b+256, b+240)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if b1 != 1 {
		goto T
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = bC
U:
	P = float64(0)
	if base.F64_gt(w, P)|base.F64_lt(w, P) != 1 {
		B = P
		goto n
	}
	if base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto V
	}
	B = w
n:
	al = float64(9.007199254740991e+15)
	if base.F64_gt(B, al) != 0 {
		goto W
	}
	am = B
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b3) < 2 {
		goto Y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(b4) {
		goto Z
	}
Y:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	k = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ge(k, am) == 0 {
		goto aa
	}
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn2578(m, ao, 2, b+208)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4607182418800017408
	goto e
ab:
	if D == 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	bZ = Fn2487(m, b+272)
	a = m.M
	if bZ != 0 {
		goto e
	}
	goto b
O:
	if q&4398046511104 == 0 {
		goto ac
	}
	ax = b + 384
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	N = bB
	D = aO
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	if 1 < uint64(D+-1) {
		goto ab
	}
	O = N
	goto P
ac:
	N = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	D = int64(uint64(q)>>43) & 255
	goto ad
T:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn989(m, b+384, b+224)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+384))
	w = bD
	goto U
V:
	aj = float64(0)
	ak = base.F64_trunc(w)
	if base.F64_eq(ak, aj) != 0 {
		B = aj
		goto n
	}
	B = ak
	goto n
W:
	am = al
	goto X
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+b5)+8))
	if r == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
		goto h
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
		goto h
	}
	if r&4398046511104 != 0 {
		ay = b + 384
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(k, float64(1))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	bE = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn2578(m, base.I32_trunc_sat_f64_u(bE), 1, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if E == 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = k
	switch n + -67 {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto ae
	case 5:
		goto af
	default:
	}
	if n == 195 {
		goto t
	}
ae:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn1121(m, b+384, b+112, b+96)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	goto m
af:
	if base.F64_gt(k, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto v
	}
	z = base.I32_trunc_sat_f64_u(k)
ag:
	if 2147483646 < uint32(z) {
		goto w
	}
	if base.F64_ne(k, base.F64_convert_i32_u(z)) != 0 {
		goto w
	}
	g = b + 384
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aA + base.I32_trunc_sat_f64_u(j)
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(b8) <= uint32(z) {
		goto ah
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(z) < uint32(b9) {
		goto ai
	}
ah:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(g))) = ac
g:
	bF = *(*float64)(unsafe.Add(a, uint32(b)+384))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bF
	goto m
v:
	if base.F64_gt(k, float64(0)) != 0 {
		goto aj
	}
	az = 0
ak:
	z = az
	goto ag
aj:
	az = -1
	goto ak
w:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn1121(m, b+384, b+144, b+128)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto g
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(R)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aA+ca+z<<3)))
	if s == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(g))) = ad
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn2482(m, g, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
E:
	if t&4398046511104 != 0 {
		aB = b + 384
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bh = *(*int64)(unsafe.Add(a, uint32(b)+392))
		bG = *(*float64)(unsafe.Add(a, uint32(b)+384))
		i = bh
		l = bG
		goto f
	}
	i = int64(uint64(t)>>43) & 255
	l = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto f
F:
	if base.B2i32(i == 0) != 0 {
		S = 1
		goto r
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	ci = Fn2487(m, b+48)
	a = m.M
	S = base.B2i32(ci == 0)
	goto r
G:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto s
H:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cj) < 2 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(ck) {
		goto am
	}
al:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
i:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	bm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	if ag == 1 {
		aD = b + 320
		goto an
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	Fn1001(m, b+384, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aD = b + 384
an:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	bH = *(*float64)(unsafe.Add(a, uint32(aD)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(bH, float64(-1))
	goto I
am:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+cl)+8))
	if u == 0 {
		af = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
		goto i
	}
	if u&4398046511104 != 0 {
		aC = b + 384
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
J:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[5]))))
	T = aE * 12
	G = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	cn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	if uint32(cn) <= uint32(G) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6]))) = G + aF
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	cp = 72
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(G)>>4)))) = uint8(cp)
	A = G
ap:
	cr = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aG + A
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aH = A + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aG+aH, int32(0), int32(32))
	br = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn2578(m, A, 0, b+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	Fn2578(m, A, 1, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	goto s
ao:
	cq = Fn2503(m, aF, 72)
	a = m.M
	A = cq
	goto ap
}
