package p30

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p29"
	"unsafe"
)

func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dA, b, dB, dC, ai, d, aj, g, dD, aY, l, dE, dF, dG, dH, dI int32
	var dJ, dK, ak, y, al, dL, dM, dN, am, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, an, d0, d1, aZ, D, a0, Q, d2, d3, d4, d5 int32
	var d6, d7, R, d8, d9, ea, eb, ec, ed, ee, ao, a1, ap, aq, ef, ar int32
	var a2, as, S, at, au, eg, eh, ei, av, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, a3, n, eC, eD int32
	var eE, eF, eG, eH, eI, a4, eJ, a5, T, eK, eL, eM, a6, a7, U, eN int32
	var eO, a8, a9, ba, aw, V, eP, eQ, eR, E, W, bb, eS, bc, o, eT int32
	var eU, eV, eW, eX, bd, eY, be, X, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, F, bf, Y, e8, e9, fa, fb, fc, fd, Z, fe, ff, fg, fh, fi int32
	var fj, fk, ax, bg, bh, ay, fl, az, aa, G, aA, fm, fn, fo, bi, fp int32
	var fq, fr, fs, ft, fu, bj, bk, p, bl, aB, fv, fw, fx, fy, fz, fA int32
	var fB, H, fC, bm, bn, bo, q, bp, aC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, bq, fL, br, ab, fM, fN, fO, bs, fP, bt, fQ, fR, fS, fT, fU int32
	var I, fV, i, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, aD, aE, aF, gi, gj, gk int32
	var c, bu, bv, r, gl, gm, gn, gp, bw, bx, gq, by, gr, gs, gt, gu int64
	var gv, gw, bz, gx, gy, bA, gz, gA, aG, gB, gC, bB, bC, gD, gE, bD int64
	var gF, gG, aH, gH, gI, gJ, bE, bF, gK, gL, gM, gN, aI, gO, gP, gQ int64
	var gR, gS, bG, bH, bI, bJ, bK, bL, gT, gU, gV, gW, gX, gY, bM, gZ int64
	var g0, g1, g2, bN, bO, g3, g4, bP, bQ, g5, g6, g7, g8, g9, ha, bR int64
	var bS, hb, hc, hd, he, bT, hf, bU, hg, hh, hi, hj, hk, hl, s, bV int64
	var bW, hm, hn, ho, hp, hq, hr, bX, hs, ht, hu, hv, bY, hw, hx, bZ int64
	var hy, hz, b0, b1, b2, hA, hB, hC, hD, hE, hF, hG, b3, b4, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, b5, b6, hP, hQ, hR, hS, J, hT, hU, hV int64
	var hW, f, b7, hX, hY, hZ, h0, h1, h2, b8, b9, h3, h4, z, h5, h6 int64
	var h7, h8, aJ, t, h9, aK, ca, ia, ib, aL, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, iq, ir, is, cb, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, iQ, iR, iS, j, cc, iT, iU, iV, cd, u, iW, iX, iY, iZ int64
	var i0, i1, ce, cf, i2, cg, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc int64
	var jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, ch int64
	var ci, js, jt, ju, jv, jw, jx, cj, jy, jz, jA, jB, aM, jC, jD, jE int64
	var jF, jG, ac, aN, ck, jH, jI, jJ, jK, jL, jM, v, cl, cm, jN, jO int64
	var jP, jQ, jR, jS, cn, jT, jU, jV, jW, co, w, jX, jY, jZ, j0, j1 int64
	var j2, aO, j3, j4, j5, j6, j7, j8, aP, j9, ka, kb, kc, kd, ke, cp int64
	var cq, kf, cr, kg, kh, ki, kj, kk, kl, km, kn, ko, x, kp, kq, kr int64
	var ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, cs, ct, kF int64
	var cu, kG, kH, kI, cv, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int64
	var kU, kV, kW, kX, kY, cw, kZ, k0, k1, k2, k3, k4, k5, aQ, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, ad, cx, lf, lg, lh, li, cy, cz, aR int64
	var lj, lk, ll, cA, cB, lm, ln, cC, lo, lp, lq, lr, ls, lt, cD, lu int64
	var lv, lw, lx, ly, lz, cE, cF, cG, lA, lB, lC, cH, cI, cJ, cK, cL int64
	var lD, e, cM, cN, cO, cP, cQ, lE, lF, lG, lH, lI, cR, lJ, lK, lL int64
	var lM, lN, lO, ae, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l8 int64
	var l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int64
	var mp int64
	var mq, mr, A, ms, cS, mt, mu, aS, mv, cT, cU, cV, cW, cX, cY, cZ float64
	var c0, c1, c2, mw, mx, my, mz, c3, c4, mA, c5, c6, mB, B, c7, c8 float64
	var k, c9, da, aT, af, db, dc, ag, dd, de, K, L, mC, df, mD, aU float64
	var mE, ah, h, C, mF, dg, dh, di, dj, dk, mG, mH, mI, dl, dm, N float64
	var mJ, mK, dn, O, mL, mM, P, mN, mO, do, mP, dp, dq, dr, aV, ds float64
	var dt, du, dv, aW, mQ, aX, dw, dx, dy, dz, mR, mS, mT, mU float64
	_, _, _, _ = d4, eb, fa, fh
	dA = m.G0
	b = dA - 5376
	m.G0 = b
	if 33030144 <= uint32(b+3312) {
		goto N
	}
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dB-(b+3312)) < 131073 {
		goto N
	}
	Fn1427(m, b+3312)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
N:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	bu = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bu
	mq = *(*float64)(unsafe.Add(a, uint32(l7)))
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bu
	ai = 0
	mr = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = base.I32_trunc_sat_f64_u(mq)
	g = d + aj
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(mr, base.F64_convert_i32_u(dD)) == ai {
		goto az
	}
	A = float64(2)
aA:
	if base.F64_gt(A, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto O
	}
	l = base.I32_trunc_sat_f64_u(A)
aB:
	if 2147483646 < uint32(l) {
		goto P
	}
	if base.F64_ne(A, base.F64_convert_i32_u(l)) != 0 {
		goto P
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(dE) <= uint32(l) {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dF) <= uint32(l) {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+dG+l<<3)))
	if r == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
i:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bx
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gq
	if base.I32_wrap_i64(bx) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(aj)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = by
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gr
	Fn2157(m, b+3232, b+2512, l)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
aD:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gt
aE:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gv
	Fn276(m, b+5360, l1, b+2496)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = gw
	ms = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	cS = base.F64_add(ms, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = cS
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bz
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bz
	mt = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(mt, base.F64_convert_i32_u(dK)) != 0 {
		A = cS
		goto aA
	}
az:
	Fn1511(m, b+3280, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 7
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bA
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gA
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aG == bA {
		U = ai
		goto j
	}
	mu = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = base.I32_trunc_sat_f64_u(mu)
	if aG != 7 {
		goto aF
	}
	if ak == 0 {
		U = ai
		goto j
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 37
	aS = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = aS
	y = d + l1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+752)))
	mv = *(*float64)(unsafe.Add(a, uint32(y)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = base.I64_extend_i32_u(al) & 255
	if 1 < uint32((al+-1)&255) {
		goto aG
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) != 1 {
		goto k
	}
Q:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aH
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gH
	if 1 < uint64(aH+-1) {
		goto aH
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) != 1 {
		goto l
	}
R:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aI
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gO
	if 1 < uint64(aI+-1) {
		goto aI
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) != 1 {
		goto m
	}
S:
	gX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gY
	Fn273(m, b+3184, l1, b+2272)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if 1 < uint64(bM+-1) {
		goto aJ
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto T
	}
n:
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bT
	hf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hf
	aZ = 0
	bU = bT & 4294967295
	if bU != 7 {
		R = aZ
		goto o
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	D = base.I32_trunc_sat_f64_u(mx)
	a0 = d + D
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+6)))
	if Q == 0 {
		R = D
		goto o
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hh
	d2 = Fn1796(m, b+2128)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		R = D
		goto o
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[1]))
	d6 = *(*int32)(unsafe.Add(a, _consts[4]))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+d6+Q*24)+22)))
	if d7 == 0 {
		goto aK
	}
	R = D
o:
	hi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hj
	Fn1594(m, b+5360, b+2112)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hl
	my = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	d9 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(my))))
	ao = aZ
	a1 = R
	ap = d9
	aq = 65536
aL:
	ef = *(*int32)(unsafe.Add(a, _consts[5]))
	if ap == 0 {
		U = ao
		goto j
	}
	ar = d + ak
	a2 = base.I32_wrap_i64(aG)
	as = ao
	S = 0
	at = d
aM:
	if aq != 65536 {
		goto aN
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	au = d + base.I32_trunc_sat_f64_u(mz)
	eg = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(eg) <= uint32(S) {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(eh) <= uint32(S) {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	s = *(*int64)(unsafe.Add(a, uint32(at+ei)))
	if s == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(s) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
q:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hn
aP:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(d+a1)+6)))
	if aq == el {
		goto e
	}
	if bU != 7 {
		goto aQ
	}
	em = *(*int32)(unsafe.Add(a, _consts[5]))
	if em == ef {
		goto e
	}
aQ:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hr
	Fn1877(m, b+2864, b+2096, b+2080)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if 1 < uint64(bX+-1) {
		goto aR
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto e
	}
b:
	a6 = as + 12
	a7 = S + 1
	if ap != a7 {
		as = a6
		S = a7
		at = at + 8
		goto aM
	}
	U = a6
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = base.F64_add(base.F64_convert_i32_u(eN), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ah
	if base.F64_ne(ah, float64(1)) != 0 {
		goto aS
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iQ
	Fn1559(m, b+5360, b+1136, 90728, b+1120, 1055312, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
U:
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cj+-1) {
		goto aT
	}
	dh = *(*float64)(unsafe.Add(a, uint32(l4)))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto V
	}
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aQ
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = k6
	if 1 < uint64(aQ+-1) {
		goto aU
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto W
	}
r:
	aW = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 37
	i = d + l1
	mQ = *(*float64)(unsafe.Add(a, uint32(i)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = mQ
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(i)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cC
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lo
	Fn3806(m, b+3264, b+432, 85928, 1108304)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if fX != 1 {
		goto aV
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lq
aW:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lt
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	aX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_add(aX, float64(1))
	if base.I32_wrap_i64(cD) == 0 {
		goto aX
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lx
	Fn1559(m, b+5360, b+400, 85928, b+384, 1108376, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = lz
	if base.F64_lt(aX, float64(10000)) == 0 {
		goto aY
	}
	dw = float64(73720)
	f0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if f0 != 0 {
		dx = dw
		goto aZ
	}
	f1 = Fn1810(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dx = base.F64_convert_i32_u(f1)
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = dx
	cE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cE
	cF = 4681025619721453568
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lA
	Fn1777(m, b+5360, b+368, b+352, -1177073701)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lC
	f4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if f4 != 0 {
		dy = dw
		goto a0
	}
	f5 = Fn1810(m)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	dy = base.F64_convert_i32_u(f5)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = dy
	cH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cH
	cI = 4681025619721453568
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cJ
	cK = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lD
	Fn1780(m, b+5360, b+336, b+320, b+304, -1177073701)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e
	cM = 4680655634058706944
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	Fn1509(m, b+3024, b+288, b+272, b+256, b+240)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if f9 != 0 {
		dz = float64(73720)
		goto a1
	}
	ga = Fn1810(m)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	dz = base.F64_convert_i32_u(ga)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = dz
	cO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cO
	cP = 4681025619721453568
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cP
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lG
	Fn1780(m, b+5360, b+224, b+208, b+192, -1177073701)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lI
a2:
	lK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lL
	Fn272(m, b+3264, l1)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if base.F64_lt(aX, float64(10000)) == 0 {
		goto a3
	}
	lM = int64(*(*uint8)(unsafe.Add(a, uint32(i)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = lM
	mS = *(*float64)(unsafe.Add(a, uint32(i)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = mS
	lN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lO
	Fn268(m, b+3168, l1, b+176)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lS
	Fn2464(m, b+5360, b+160, b+144, b+128)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lU
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = aW
	lW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lZ
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mf
	Fn1049(m, b+5360, l1, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = mh
	gh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gh == 0 {
		goto a5
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ml
	aD = b + 16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE < 6 {
		goto X
	}
	if aE&2147483519 == 67 {
		goto X
	}
	mU = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.B2i32(aE != 7)|base.B2i32(base.I32_trunc_sat_f64_u(mU) != 0) != 0 {
		aF = aD
		goto a6
	}
X:
	aF = b
a6:
	mm = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mn
a7:
	m.G0 = b + 5376
	return
a:
	return
O:
	if base.F64_gt(A, float64(0)) != 0 {
		goto a8
	}
	aY = 0
a9:
	l = aY
	goto aB
a8:
	aY = -1
	goto a9
h:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bw
	goto i
P:
	gl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gp
	Fn1759(m, b+3248, b+2544, b+2528)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aE
aC:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto i
ba:
	Fn3694(m, 42, 85048)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bB
	bC = 4680968994872623104
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bC
	gD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bB
	Fn1878(m, b+2960, b+2464, b+2448)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(bD+-1) {
		goto bb
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	cW = float64(0)
	am = base.F64_gt(cV, cW) | base.F64_lt(cV, cW) ^ 1
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(am)
	goto Q
aG:
	if al&255 == 0 {
		goto k
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gC
	dL = Fn3680(m, b+2480)
	a = m.M
	if dL != 0 {
		goto Q
	}
	goto k
bb:
	if base.B2i32(bD == 0) != 0 {
		am = 1
		goto Y
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gG
	dN = Fn3680(m, b+2432)
	a = m.M
	am = base.B2i32(dN == 0)
	goto Y
l:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bE
	bF = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bF
	gK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gK
	Fn1878(m, b+5360, b+2400, b+2384)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gN
	goto R
aH:
	if aH == 0 {
		goto l
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gJ
	dO = Fn3680(m, b+2416)
	a = m.M
	if dO != 0 {
		goto R
	}
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = aS
	dR = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+752)) = uint8(dR)
	*(*int64)(unsafe.Add(a, uint32(y)+744)) = 4607182418800017408
	gR = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gR
	gS = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gS
	Fn3806(m, b+3168, b+2352, 84560, 1107512)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bG
	Fn3806(m, b+3136, b+2336, 85584, 1107584)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bJ
	bK = 4680992084616806400
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bI
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gU
	Fn2464(m, b+5360, b+2320, b+2304, b+2288)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gW
	goto S
aI:
	if aI == 0 {
		goto m
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gQ
	dQ = Fn3680(m, b+2368)
	a = m.M
	if dQ != 0 {
		goto S
	}
	goto m
T:
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g2
	Fn3806(m, b+5360, b+2240, 87736, 1107656)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bN
	Fn271(m, b+5360, b, b+2224)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = g4
	Fn3806(m, b+3152, b+2208, 87736, 1107728)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if an < 6 {
		goto s
	}
	mw = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.B2i32(an == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mw) == 0) != 0 {
		goto s
	}
	if an|128 == 195 {
		goto s
	}
	bP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bQ
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bQ
	Fn1765(m, b+5360, b+2192, b+2176)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = g8
bc:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bR
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bR
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hc
	Fn1710(m, b+3200, b+2160, b+2144)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = he
	goto n
aJ:
	if bM == 0 {
		goto n
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g0
	dW = Fn3680(m, b+2256)
	a = m.M
	if dW == 0 {
		goto n
	}
	goto T
s:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ha
	goto bc
aK:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = *(*int32)(unsafe.Add(a, _consts[4]))
	ee = *(*int32)(unsafe.Add(a, uint32(ec+ed+Q*24)+8))
	ao = ee + 8
	a1 = D
	ap = ea
	aq = Q
	goto aL
p:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bW
	goto q
aN:
	av = d + as
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(av+8))))
	if ej&4 == 0 {
		goto b
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(av+9))))
	if bV == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bV
	ek = *(*int32)(unsafe.Add(a, uint32(av+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(ek)
	goto aP
aO:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto q
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = aS
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hv
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(y)+352)))
	mA = *(*float64)(unsafe.Add(a, uint32(y)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bY
	if bY != 6 {
		goto bd
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hx
	Fn1927(m, b+2848, b+1968)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(bZ+-1) {
		goto be
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto Z
	}
aa:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b5
	hP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hP
	Fn2464(m, b+5360, b+1856, b+1840, b+1824)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
ab:
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	B = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = J
	if 1 < uint64(J+-1) {
		goto bf
	}
	c7 = float64(0)
	if base.F64_gt(B, c7)|base.F64_lt(B, c7) == 1 {
		goto ac
	}
	k = B
	f = J
t:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f
	b7 = f + -1
	if 1 < uint64(b7) {
		goto bg
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto u
	}
bh:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = h2
	b8 = 2
	ez = Fn3786(m, b+1760, 90696, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b8
	if ez != 0 {
		goto bi
	}
	aT = float64(1)
bj:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = aT
	af = aT
	b9 = b8
bk:
	db = float64(0)
	if base.F64_gt(af, db)|base.F64_lt(af, db) != 1 {
		ag = af
		z = b9
		goto v
	}
bl:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h4
	eA = Fn3786(m, b+1728, 90712, 8)
	a = m.M
	if eA != 0 {
		goto bm
	}
	dc = float64(1)
bn:
	ag = dc
	z = 2
v:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = z
	if 1 < uint64(z+-1) {
		goto bo
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto ad
	}
	goto b
aR:
	if bX == 0 {
		goto b
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ht
	eo = Fn3680(m, b+2064)
	a = m.M
	if eo == 0 {
		goto b
	}
	goto e
bd:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b3
	Fn3806(m, b+3056, b+2048, 84024, 1670552)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hM = *(*int64)(unsafe.Add(a, uint32(l5)))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hL
	Fn2469(m, b+5360, b+2032, b+2016, b+2000, b+1984)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto ab
Z:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b0
	Fn3806(m, b+5360, b+1936, 84024, 1107800)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	mB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = mB
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b2
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hG
	Fn2469(m, b+5360, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto ab
be:
	if bZ == 0 {
		goto aa
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hz
	ep = Fn3680(m, b+1952)
	a = m.M
	if ep == 0 {
		goto aa
	}
	goto Z
ac:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hW
	ew = Fn3786(m, b+1792, 87736, 3)
	a = m.M
	if ew != 0 {
		goto bp
	}
	c8 = float64(1)
bq:
	k = c8
	f = 2
	goto t
bf:
	if J == 0 {
		k = B
		f = 0
		goto t
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hU
	ev = Fn3680(m, b+1808)
	a = m.M
	if ev == 0 {
		k = B
		f = J
		goto t
	}
	goto ac
bp:
	c8 = float64(0)
	goto bq
u:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	if uint64(b7) < 2 {
		af = k
		b9 = f
		goto bk
	}
	if f != 0 {
		goto br
	}
	ag = k
	z = 0
	goto v
bg:
	if f == 0 {
		goto u
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hY
	ex = Fn3680(m, b+1776)
	a = m.M
	if ex != 0 {
		goto bh
	}
	goto u
br:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h0
	ey = Fn3680(m, b+1744)
	a = m.M
	if ey == 0 {
		ag = k
		z = f
		goto v
	}
	goto bl
bi:
	aT = float64(0)
	goto bj
bm:
	dc = float64(0)
	goto bn
ad:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = h8
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	K = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if a2 != 72 {
		goto bs
	}
	if aJ != 1 {
		goto w
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	n = base.I32_trunc_sat_f64_u(L)
bt:
	if 2147483646 < uint32(n) {
		goto af
	}
	if base.F64_ne(L, base.F64_convert_i32_u(n)) != 0 {
		goto af
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(eC) <= uint32(n) {
		goto f
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(eD) <= uint32(n) {
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+eE+n<<3)))
	if t == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(t) {
		goto bu
	}
	aL = 1
	aU = base.F64_reinterpret_i64(t)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = aU
x:
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3064)))
	if base.I32_wrap_i64(aJ) != 1 {
		goto bv
	}
	a4 = base.I32_wrap_i64(cb)
	if a4 == 72 {
		goto bw
	}
	if a4 != 0 {
		goto bx
	}
	Fn3694(m, 42, 85048)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if z == 0 {
		goto b
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = h6
	eB = Fn3680(m, b+1712)
	a = m.M
	if eB == 0 {
		goto b
	}
	goto ad
w:
	in = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iq
	Fn2471(m, b+5360, b+1664, b+1648)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = is
	goto x
bs:
	if a2&-129 != 67 {
		goto w
	}
	if aJ != 1 {
		goto w
	}
	ih = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ik
	Fn1679(m, b+5360, b+1696, b+1680)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = im
	goto x
ae:
	if base.F64_gt(L, float64(0)) != 0 {
		goto by
	}
	a3 = 0
bz:
	n = a3
	goto bt
by:
	a3 = -1
	goto bz
af:
	ic = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ig
	Fn2471(m, b+3040, b+1632, b+1616)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto x
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(ak)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ca
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ia
	Fn2157(m, b+5360, b+1600, n)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	mD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aL = ib
	aU = mD
	goto ag
bu:
	if t&4398046511104 == 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	mC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	aK = h9
	df = mC
bB:
	if base.I32_wrap_i64(aK) != 0 {
		aL = aK
		aU = df
		goto ag
	}
	goto f
bA:
	aK = int64(uint64(t)>>43) & 255
	df = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto bB
bv:
	if cb == 0 {
		goto ba
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iM
	Fn1764(m, b+5360, b+1584, b+1568, b+1552)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto b
bx:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iG
	Fn1764(m, b+5360, b+1472, b+1456, b+1440)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto b
bw:
	mE = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	T = base.I32_trunc_sat_f64_u(K)
bC:
	if 2147483646 < uint32(T) {
		goto ai
	}
	if base.F64_ne(K, base.F64_convert_i32_u(T)) != 0 {
		goto ai
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iu
	Fn3771(m, base.I32_trunc_sat_f64_u(mE), T, b+1488)
	a = m.M
	goto b
ah:
	if base.F64_gt(K, float64(0)) != 0 {
		goto bD
	}
	a5 = 0
bE:
	T = a5
	goto bC
bD:
	a5 = -1
	goto bE
ai:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iA
	Fn1764(m, b+5360, b+1536, b+1520, b+1504)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto b
aS:
	if base.F64_gt(ah, float64(1)) == 0 {
		goto U
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	a9 = 72
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[10]))))
	aw = a8 * 12
	V = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[11])))
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[12])))
	if uint32(eP) <= uint32(V) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[11]))) = V + ba
	eQ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(V)>>4)))) = uint8(a9)
	E = V
bG:
	W = d + E
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = E + 16
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iS
	Fn3768(m, E, bb, b+1424)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(E)
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = j
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = j
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iT
	Fn1905(m, b+3008, b+1408, b+1392, b+1376)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	h = float64(0)
bH:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = iV
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = h
	C = base.F64_add(h, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = C
	if base.F64_gt(C, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	o = base.I32_trunc_sat_f64_u(C)
bI:
	if 2147483646 < uint32(o) {
		goto ak
	}
	if base.F64_ne(C, base.F64_convert_i32_u(o)) != 0 {
		goto ak
	}
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(eT) <= uint32(o) {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(eU) <= uint32(o) {
		goto y
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+eV+o<<3)))
	if u == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(u) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = u
z:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cf
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = i2
	if base.I32_wrap_i64(cf) != 0 {
		goto bK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(aj)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cg
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = i3
	Fn2157(m, b+3184, b+1328, o)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
bK:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = i5
bL:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if bd == 72 {
		goto bM
	}
	if bd != 0 {
		goto bN
	}
	Fn3694(m, 42, 85048)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	eR = Fn3696(m, ba, a9)
	a = m.M
	E = eR
	goto bG
bO:
	ch = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ch
	ci = 4679895321768099840
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ch
	e1 = Fn3680(m, b+1200)
	a = m.M
	if e1 == 0 {
		goto bP
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jt
	Fn1868(m, b+5360, b+1184)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
bP:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jx
	Fn1559(m, b+5360, b+1168, 90728, b+1152, 1055384, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto U
aj:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bQ
	}
	bc = 0
bR:
	o = bc
	goto bI
bQ:
	bc = -1
	goto bR
y:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ce
	goto z
ak:
	iW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iZ
	Fn1759(m, b+5360, b+1360, b+1344)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = i1
	goto bL
bJ:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto z
al:
	dg = base.F64_add(h, float64(1))
	if base.F64_lt(dg, ah) != 0 {
		h = dg
		goto bH
	}
	goto bO
bN:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jp
	Fn1764(m, b+5360, b+1248, b+1232, b+1216)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jr
	goto al
bM:
	mF = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto am
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto am
	}
	X = base.I32_trunc_sat_f64_u(h)
bS:
	if 2147483646 < uint32(X) {
		goto an
	}
	if base.F64_ne(h, base.F64_convert_i32_u(X)) != 0 {
		goto an
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i7
	Fn3771(m, base.I32_trunc_sat_f64_u(mF), X, b+1264)
	a = m.M
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = i9
bT:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jj
	goto al
am:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bU
	}
	be = 0
bV:
	X = be
	goto bS
bU:
	be = -1
	goto bV
an:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jf
	Fn1764(m, b+5360, b+1312, b+1296, b+1280)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jh
	goto bT
aX:
	Fn3694(m, 42, 85048)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn3694(m, 42, 85048)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	jA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jB
	Fn3806(m, b+5360, b+1088, 91216, 1107872)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aM
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jC
	if 1 < uint64(aM+-1) {
		goto bX
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto ao
	}
	goto d
aT:
	if cj == 0 {
		goto d
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jz
	e4 = Fn3680(m, b+1104)
	a = m.M
	if e4 == 0 {
		goto d
	}
	goto V
ao:
	jF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jG
	Fn3806(m, b+5360, b+1056, 91216, 1107944)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ac
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aN
	ck = ac & 4294967295
	if ck != 7 {
		Z = 0
		goto A
	}
	mG = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	F = base.I32_trunc_sat_f64_u(mG)
	bf = d + F
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+6)))
	if Y == 0 {
		Z = F
		goto A
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jI
	e8 = Fn1796(m, b+1040)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 != 0 {
		Z = F
		goto A
	}
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	fc = *(*int32)(unsafe.Add(a, _consts[4]))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fb+fc+Y*24)+22)))
	if fd == 0 {
		goto bY
	}
	Z = F
A:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jK
	Fn1594(m, b+5360, b+1024)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jM
	mH = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ff = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mH))))
	ax = ff
	bg = U
	bh = Z
	ay = 65536
bZ:
	fl = *(*int32)(unsafe.Add(a, _consts[5]))
	if ax == 0 {
		goto d
	}
	az = d
	aa = 0
	G = bg + d + 4
b0:
	if ay != 65536 {
		goto b1
	}
	mI = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	aA = d + base.I32_trunc_sat_f64_u(mI)
	fm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(fm) <= uint32(aa) {
		goto B
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(fn) <= uint32(aa) {
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	v = *(*int64)(unsafe.Add(a, uint32(az+fo)))
	if v == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(v) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = v
C:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jO
b3:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(d+bh)+6)))
	if ay == fr {
		goto g
	}
	if ck != 7 {
		goto b4
	}
	fs = *(*int32)(unsafe.Add(a, _consts[5]))
	if fs == fl {
		goto g
	}
b4:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jS
	Fn1877(m, b+2752, b+1008, b+992)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(cn+-1) {
		goto b5
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto g
	}
c:
	bs = aa + 1
	if ax != bs {
		az = az + 8
		aa = bs
		G = G + 12
		goto b0
	}
	goto d
bX:
	if aM == 0 {
		goto d
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jE
	e6 = Fn3680(m, b+1072)
	a = m.M
	if e6 == 0 {
		goto d
	}
	goto ao
bY:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	fj = *(*int32)(unsafe.Add(a, _consts[4]))
	fk = *(*int32)(unsafe.Add(a, uint32(fi+fj+Y*24)+8))
	ax = fg
	bg = fk + 8
	bh = F
	ay = Y
	goto bZ
B:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cm
	goto C
b1:
	bi = 4
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(G+bi))))
	if fp&bi == 0 {
		goto c
	}
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	if cl == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cl
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(fq)
	goto b3
b2:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto C
g:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jW
	bj = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if bj != 72 {
		goto b6
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if co != 1 {
		aP = co
		goto D
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto ap
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto ap
	}
	p = base.I32_trunc_sat_f64_u(N)
b7:
	if 2147483646 < uint32(p) {
		goto aq
	}
	if base.F64_ne(N, base.F64_convert_i32_u(p)) != 0 {
		goto aq
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	bl = base.I32_trunc_sat_f64_u(mJ)
	aB = d + bl
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(fv) <= uint32(p) {
		goto E
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(fw) <= uint32(p) {
		goto E
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+fx+p<<3)))
	if w == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(w) {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = w
F:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cq
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kf
	if base.I32_wrap_i64(cq) != 0 {
		goto b9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(bl)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kg
	Fn2157(m, b+5360, b+864, p)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ki
b9:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kk
	H = 1
G:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+3192))
	if fC == 0 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 0
	goto c
b5:
	if cn == 0 {
		goto c
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jU
	fu = Fn3680(m, b+976)
	a = m.M
	if fu == 0 {
		goto c
	}
	goto g
E:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cp
	goto F
D:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kc
	Fn2471(m, b+5360, b+928, b+912)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ke
	H = base.B2i32(aP == 1)
	goto G
b6:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if bj&-129 != 67 {
		aP = aO
		goto D
	}
	if aO != 1 {
		aP = aO
		goto D
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j6
	Fn1679(m, b+5360, b+960, b+944)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = j8
	H = 1
	goto G
ap:
	if base.F64_gt(N, float64(0)) != 0 {
		goto cb
	}
	bk = 0
cc:
	p = bk
	goto b7
cb:
	bk = -1
	goto cc
aq:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j0
	Fn2471(m, b+5360, b+896, b+880)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = j2
	H = 1
	goto G
b8:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto F
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 2
	mK = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	bm = base.I32_trunc_sat_f64_u(mK)
	if bm != 0 {
		goto cd
	}
	dn = float64(1)
ce:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = dn
	if bm != 0 {
		goto c
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ko
	bn = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if bn != 72 {
		goto cf
	}
	if H == 0 {
		goto ar
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto as
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto as
	}
	q = base.I32_trunc_sat_f64_u(O)
cg:
	if 2147483646 < uint32(q) {
		goto at
	}
	if base.F64_ne(O, base.F64_convert_i32_u(q)) != 0 {
		goto at
	}
	mL = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	bp = base.I32_trunc_sat_f64_u(mL)
	aC = d + bp
	fD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(fD) <= uint32(q) {
		goto H
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(fE) <= uint32(q) {
		goto H
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+fF+q<<3)))
	if x == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(x) {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = x
I:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ct
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kF
	if base.I32_wrap_i64(ct) != 0 {
		goto ci
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(bp)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kG
	Fn2157(m, b+3104, b+752, q)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
ci:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kI
J:
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3160)))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if fK != 1 {
		goto cj
	}
	bq = base.I32_wrap_i64(cv)
	if bq == 72 {
		goto ck
	}
	if bq != 0 {
		goto cl
	}
	Fn3694(m, 42, 85048)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dn = float64(0)
	goto ce
H:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cs
	goto I
ar:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kC
	Fn2471(m, b+5360, b+816, b+800)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kE
	goto J
cf:
	if base.B2i32(bn&-129 == 67)&H != 1 {
		goto ar
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kw
	Fn1679(m, b+5360, b+848, b+832)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ky
	goto J
as:
	if base.F64_gt(O, float64(0)) != 0 {
		goto cm
	}
	bo = 0
cn:
	q = bo
	goto cg
cm:
	bo = -1
	goto cn
at:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ks
	Fn2471(m, b+3120, b+784, b+768)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto J
ch:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto I
cj:
	if cv == 0 {
		goto bW
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k4
	Fn1764(m, b+5360, b+736, b+720, b+704)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = k5
	mP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = mP
	goto c
au:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = do
	goto c
av:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	mO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	do = mO
	cw = kY
	goto au
cl:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kX
	Fn1764(m, b+5360, b+624, b+608, b+592)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto av
ck:
	mM = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	P = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto aw
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto aw
	}
	ab = base.I32_trunc_sat_f64_u(P)
co:
	if 2147483646 < uint32(ab) {
		goto ax
	}
	if base.F64_ne(P, base.F64_convert_i32_u(ab)) != 0 {
		goto ax
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kK
	Fn3771(m, base.I32_trunc_sat_f64_u(mM), ab, b+640)
	a = m.M
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	mN = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	do = mN
	cw = kL
	goto au
aw:
	if base.F64_gt(P, float64(0)) != 0 {
		goto cp
	}
	br = 0
cq:
	ab = br
	goto co
cp:
	br = -1
	goto cq
ax:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kR
	Fn1764(m, b+5360, b+688, b+672, b+656)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto av
W:
	bt = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bt != 33 {
		goto cr
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = la
	Fn1896(m, b+2704, b+560)
	a = m.M
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lc
	fQ = Fn3786(m, b+544, 26696, 8)
	a = m.M
	aV = base.F64_convert_i32_s(fQ)
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = aV
	if base.F64_eq(aV, float64(0)) != 0 {
		I = l4
		goto K
	}
	ld = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = le
	Fn3806(m, b+5360, b+528, 84520, 1108160)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ad
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ad
	if 1 < uint64(ad+-1) {
		goto ct
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) != 1 {
		goto L
	}
ay:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aR
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = lj
	if 1 < uint64(aR+-1) {
		goto cu
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) != 1 {
		goto M
	}
	I = b + 3168
K:
	cA = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cB
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	Fn274(m, b+5360, l1, b+464, b+448)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto r
aU:
	if aQ == 0 {
		goto r
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k8
	fP = Fn3680(m, b+576)
	a = m.M
	if fP == 0 {
		goto r
	}
	goto W
cr:
	if bt == 6 {
		goto cv
	}
	dr = float64(0)
cw:
	aV = dr
	goto cs
cv:
	dr = float64(1)
	goto cw
L:
	lh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = li
	Fn3806(m, b+5360, b+496, 368, 1108232)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cy
	goto ay
ct:
	if ad == 0 {
		goto L
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lg
	fS = Fn3680(m, b+512)
	a = m.M
	if fS != 0 {
		goto ay
	}
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 4681024520209825792
	I = b + 3168
	goto K
cu:
	if aR == 0 {
		goto M
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ll
	fU = Fn3680(m, b+480)
	a = m.M
	if fU == 0 {
		goto M
	}
	I = b + 3168
	goto K
aV:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ls
	Fn1514(m, b+5360, b+416)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto aW
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = aW
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(i)+768)))
	mR = *(*float64)(unsafe.Add(a, uint32(i)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cR
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lJ
	goto a2
a3:
	lV = int64(*(*uint8)(unsafe.Add(a, uint32(i)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lV
	mT = *(*float64)(unsafe.Add(a, uint32(i)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = mT
	goto a4
a5:
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mp
	goto a7
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var fE, b, fF, fG, al, e, P, am, fH, fI, fJ, bi, fK, bj, fL, bk int32
	var bl, bm, an, Q, fM, fN, fO, fP, K, fQ, bn, R, bo, S, y, T int32
	var fR, fS, fT, fU, fV, bp, F, fW, fX, fY, fZ, f0, f1, f2, f3, bq int32
	var f4, br, bs, ao, U, f5, f6, f7, f8, H, bt, f9, V, bu, ap, ga int32
	var gb, gc, bv, bw, aq, W, gd, ge, gf, L, X, bx, gg, by, bz, ar int32
	var Y, gh, gi, gj, N, Z, bA, gk, gl, gm, gn, bB, bC, as, aa, gp int32
	var gq, gr, O, ab, bD, gs, gt, gu, gv, gw, gx, bE, gy, bF, gz, bG int32
	var gA, bH, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, bI, bJ, gS, bK, gT, at, bL, bM, gU, bN, gV, au, bO int32
	var bP, gW, bQ, gX, av, bR, bS, gY, bT, gZ, aw, bU, bV, g0, bW, g1 int32
	var ax, bX, bY, g2, bZ, g3, ay, b0, b1, g4, g5, g6, g7, b2, b3, g8 int32
	var b4, g9, az, b5, b6, ha, b7, hb, aA, b8, b9, hc, ca, hd, aB, cb int32
	var cc, he, cd, hf, aC, ce, cf, hg, cg, hh, aD, ch, ci, hi, cj, hj int32
	var aE, ck, cl, hk, hl, cm, cn, co, cp, cq, aF, ac, hm, hn, ho, j int32
	var I, cr, cs, hp, hq, hr, hs, ht, ct, cu, hu, cv, hv, aG, cw, cx int32
	var hw, cy, hx, aH, cz, cA, hy, cB, hz, aI, cC, cD, hA, cE, hB, aJ int32
	var cF, cG, hC, cH, hD, aK, cI, cJ, hE, hF, hG, cK, hH, hI, hJ, cL int32
	var hK, cM, hL, hM, cN, hN, hO, cO, cP, h, cQ, cR, hP, hQ, ad, hR int32
	var cS, hS, hT, cT, z, cU, hU, hV, hW, aL, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, cV, cW, aM, ae, ib, ic, id, J int32
	var af, cX, ie, ig, ih, ii, ij, ik, il, im int32
	var c, cY, in, io, A, cZ, ip, iq, ir, c0, is, it, iu, iv, iw, ix int64
	var iy, iz, G, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, iP, c1, c2, iQ, c3, iR, iS, iT, iU, iV, c4, c5, ag, iW int64
	var c6, iX, iY, iZ, i0, i1, i2, c7, i3, i4, i5, i6, i7, B, c8, i8 int64
	var i9, ja, jb, jc, jd, je, C, c9, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, da, db, jq, jr, js, jt, ju, jv, dc, jw, jx, jy, jz int64
	var jA, jB, jC, jD, jE, jF, jG, dd, de, jH, jI, jJ, jK, df, D, jL int64
	var jM, jN, E, jO, jP, ah, jQ, jR, dg, jS, jT, jU, jV, jW, dh, jX int64
	var jY, jZ, j0, j1, di, j2, j3, j4, j5, j6, dj, j7, j8, j9, ka, kb int64
	var kc, kd, ai, dk, ke, kf, dl, dm, dn, do, kg, kh, dp, dq, ki, kj int64
	var dr, kk, kl, ds, dt, km, kn, ko, aN, kp, kq, du, dv, dw, dx, dy int64
	var dz, aO, dA, dB, dC, dD, aP, dE, dF, dG, dH, dI, aQ, dJ, dK, dL int64
	var dM, aR, dN, dO, dP, aS, dQ, dR, dS, dT, dU, aT, kr, ks, kt, ku int64
	var kv, kw, kx, ky, kz, kA, dV, dW, dX, dY, dZ, d0, d1, d2, aU, d3 int64
	var d4, d5, d6, aV, d7, d8, d9, ea, aW, eb, ec, ed, ee, aX, ef, eg int64
	var eh, aY, ei, ej, ek, el, em, aZ, kB, kC, kD, kE, kF, kG, kH, kI int64
	var kJ, kK, en, eo, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, ep, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb int64
	var lc, a0, a1, eq, er, ld, le, lf, lg, es, et, eu, ev, ew, ex, a2 int64
	var ey, ez, eA, eB, eC, a3, eD, eE, eF, eG, eH, a4, eI, eJ, eK, a5 int64
	var eL, eM, eN, eO, eP, a6, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int64
	var eQ, f, aj, eR, eS, lr, ls, lt, lu, lv, lw, lx, eT, ly, lz, lA int64
	var eU, eV, ak, eW, eX, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int64
	var eY, lM, lN, lO, lP, lQ, lR, lS, lT, eZ, lU, lV, lW, lX, lY, lZ int64
	var l7, l8, l9, ma, e0, mb, mc, md, me, mf, mg, mh, e1, e2, e3, e4 int64
	var mi, mj, mk, ml, mm, mn, e5, e6, mo, mp, e7, mq, mr, ms, mt, mu int64
	var mv, e8, e9, mw, mx, fa, fb, fc, my, mz, mA, fd, mB, mC, fe, ff int64
	var fg, fh, mD, mE, fi, fj, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO int64
	var fk, fl, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int64
	var m3, m4, m5, m6, m7, m8, m9, na, fm, nb, nc, nd, ne, nf, ng, nh int64
	var ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, a7, a8, a9, ba int64
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, bb, bc, bd, be, nE, nF int64
	var nG, nH, fn int64
	var nI, bf, fo, nJ, g, nK, nL, nM, bg, nN, d, fp, nO, fq, fr, fs float64
	var nP, nQ, nR, bh, ft, fu, fv, fw, k, l, n, o, p, q, r, s float64
	var t, u, nS, i, v, w, x, nT, fx, nU, fy, fz, nV, nW, nX, nY float64
	var nZ, n0, n1, n2, fA, fB, fC, fD float64
	_ = fR
	fE = m.G0
	b = fE - 5536
	m.G0 = b
	if 33030144 <= uint32(b+3472) {
		goto v
	}
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fF-(b+3472)) < 131073 {
		goto v
	}
	Fn1427(m, b+3472)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	nI = *(*float64)(unsafe.Add(a, uint32(l6)))
	al = base.I32_trunc_sat_f64_u(nI)
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if cY != 7 {
		goto aA
	}
	if al == 0 {
		goto aB
	}
aA:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	P = e + l1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3008)))
	bf = *(*float64)(unsafe.Add(a, uint32(P)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.I64_extend_i32_u(am) & 255
	if 1 < uint32((am+-1)&255) {
		goto aC
	}
	fo = float64(0)
	if base.F64_gt(bf, fo)|base.F64_lt(bf, fo) == 1 {
		goto w
	}
b:
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
	m.G0 = b + 5536
	return
a:
	return
x:
	ln = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lo
	Fn3806(m, b+3424, b+2320, 87736, 1242080)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if hG == 7 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 4607182418800017408
aE:
	lp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lq
	Fn3806(m, b+3376, b+2304, 87736, 1244024)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[16]))
	cL = Fn3674(m, hI, 6)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = cL + hK
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hJ + 419
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(cL)
	eQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eQ
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = f
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aj
	eR = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eR
	eS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = f
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eR
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f
	Fn358(m, b+5520, b+2288, l1, b+2272, b+2256, b+2240, b+2224, b+2208, b+2192, b+2176)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
aF:
	lw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lx
	Fn3806(m, b+5520, b+2160, 159616, 1244096)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eT
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ly
	if base.I32_wrap_i64(eT) == 7 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 4607182418800017408
aH:
	lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lA
	Fn3806(m, b+5520, b+2144, 159616, 1244168)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = eV
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ak
	eW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ak
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eU
	lB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	lC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lB
	Fn357(m, b+5520, l1, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(l1)
	lD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lG
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3120)))
	fz = *(*float64)(unsafe.Add(a, uint32(P)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fz
	lH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = base.I64_extend_i32_u(cO) & 255
	cP = 4
	Fn1511(m, b+5520, cP)
	a = m.M
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lK
	nV = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	h = e + base.I32_trunc_sat_f64_u(nV)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fz
	cQ = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4684822508250071040
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cQ)
	nW = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = nW
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(lL)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cP)
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if cR != 0 {
		goto aJ
	}
	hP = Fn3774(m, 162512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(hP)
	eY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eY
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lO
	Fn2020(m, b+5520, b+2064, 1068632, b+2048)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
aK:
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = lQ
	Fn1511(m, b+5520, 2)
	a = m.M
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = lS
	nX = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ad = e + base.I32_trunc_sat_f64_u(nX)
	nY = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(ad)+24)) = nY
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(lT)
	hR = 1
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(hR)
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if cS != 0 {
		goto aL
	}
	hS = Fn3774(m, 162560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(hS)
	eZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eZ
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lW
	Fn2020(m, b+5520, b+2032, 1068704, b+2016)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
aM:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = lY
	cT = 3
	Fn1511(m, b+5520, cT)
	a = m.M
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lZ
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = l7
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	z = e + base.I32_trunc_sat_f64_u(nZ)
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = n0
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(l8)
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = n1
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(l9)
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(z)+40)) = n2
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(ma)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if cU != 0 {
		goto aN
	}
	hU = Fn3774(m, 162584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(hU)
	e0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e0
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = md
	Fn2020(m, b+5520, b+2000, 1068776, b+1984)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
aO:
	me = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(l3))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = mh
	Fn3806(m, b+5520, b+1968, 88496, 1244240)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = e2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e1
	*(*int64)(unsafe.Add(a, uint32(l2))) = e2
	aL = base.I32_wrap_i64(c0)
	if aL < 6 {
		goto c
	}
	if base.B2i32(aL == 7)&base.B2i32(bk == 0) != 0 {
		goto c
	}
	if aL|128 == 195 {
		goto c
	}
	e3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = e3
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = e4
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e4
	Fn1765(m, b+5520, b+1952, b+1936)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ml
aP:
	e5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e5
	e6 = 4684827730930302976
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e5
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mp
	Fn1710(m, l4, b+1920, b+1904)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e7+-1) {
		goto aQ
	}
	fA = *(*float64)(unsafe.Add(a, uint32(l2)))
	fB = float64(0)
	if base.F64_gt(fA, fB)|base.F64_lt(fA, fB) == 1 {
		goto y
	}
z:
	ns = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ns
	nt = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = nt
	Fn3806(m, b+5520, b+1424, 92344, 1244744)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a7
	Fn3806(m, b+5520, b+1408, 140752, 1244816)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = a9
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a9
	nw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nz
	Fn2469(m, b+5520, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = nB
aR:
	nC = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nC
	nD = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nD
	Fn3806(m, b+5520, b+1328, 92344, 1244888)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bb
	Fn3806(m, b+5520, b+1312, 159408, 1244960)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bd
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bd
	nG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = nH
	Fn2464(m, b+5520, b+1296, b+1280, b+1264)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto b
aB:
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[16]))
	bE = Fn3674(m, gw, 6)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = bE + gy
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gx + 233
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(bE)
	df = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = df
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jN
	Fn36(m, b+5520, b+704, l1, b+688, b+672, b+656)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = E
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jO
	d = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	if base.I32_wrap_i64(E) != 7 {
		goto A
	}
	bG = base.I32_trunc_sat_f64_u(d)
	if bG != 0 {
		goto A
	}
	if bG != 0 {
		goto aS
	}
	fp = float64(0)
aT:
	ah = 2
	fq = fp
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ah
	if 1 < uint64(ah+-1) {
		goto aV
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	fs = float64(0)
	if base.F64_gt(fr, fs)|base.F64_lt(fr, fs) == 1 {
		goto B
	}
	goto b
w:
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[16]))
	bi = Fn3674(m, fI, 6)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = bi + fK
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fJ + 233
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(bi)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = A
	cZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = A
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ir
	Fn36(m, b+3456, b+2432, l1, b+2416, b+2400, b+2384)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	bk = base.I32_trunc_sat_f64_u(nJ)
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3464)))
	if c0 != 7 {
		goto aW
	}
	if bk == 0 {
		goto b
	}
aW:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[10]))))
	an = bl * 12
	Q = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[11])))
	fM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[12])))
	if uint32(fM) <= uint32(Q) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[11]))) = Q + bm
	fN = *(*int32)(unsafe.Add(a, _consts[13]))
	fO = 72
	*(*uint8)(unsafe.Add(a, uint32(fN+int32(uint32(Q)>>4)))) = uint8(fO)
	K = Q
aY:
	fQ = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bn + K
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = fQ
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	bo = K + 16
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	base.MemoryFill(m, bn+bo, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(K)
	*(*int32)(unsafe.Add(a, uint32(e+K))) = 0
	S = e + al
	y = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	T = base.I32_wrap_i64(cY)
	fR = base.B2i32(T != 72)
	g = float64(0)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = g
	if T != 72 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(fS)
a0:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if iu != 1 {
		goto D
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iv != 1 {
		goto D
	}
	nK = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	nL = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if base.F64_lt(nK, nL) != 0 {
		goto E
	}
	goto x
aC:
	if am&255 == 0 {
		goto b
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = io
	fH = Fn3680(m, b+2448)
	a = m.M
	if fH == 0 {
		goto b
	}
	goto w
aX:
	fP = Fn3696(m, bm, 72)
	a = m.M
	K = fP
	goto aY
a1:
	Fn3694(m, 42, 87936)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	is = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = it
	Fn2465(m, b+3408, b+2368)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto a0
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = g
	if T != 72 {
		goto a2
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto F
	}
	F = base.I32_trunc_sat_f64_u(g)
a3:
	if 2147483646 < uint32(F) {
		goto G
	}
	if base.F64_ne(g, base.F64_convert_i32_u(F)) != 0 {
		goto G
	}
	fW = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(fW) <= uint32(F) {
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(fX) <= uint32(F) {
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	G = *(*int64)(unsafe.Add(a, uint32(e+fY+F<<3)))
	if G == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(G) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = G
e:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c2
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = iQ
	if base.I32_wrap_i64(c2) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(al)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c3
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iR
	Fn2157(m, b+3344, b+1152, F)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
a5:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iT
f:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iV
	Fn3806(m, b+5520, b+1136, 3152, 1241792)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c4
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ag
	iW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = iW
	if ag == 0 {
		goto H
	}
	nM = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	bq = base.I32_trunc_sat_f64_u(nM)
	if ag != 7 {
		goto a6
	}
	if bq == 0 {
		goto H
	}
a6:
	f4 = 2
	br = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[10]))))
	ao = br * 12
	U = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[12])))
	if uint32(f5) <= uint32(U) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[11]))) = U + bs
	f6 = *(*int32)(unsafe.Add(a, _consts[13]))
	f7 = 72
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(U)>>4)))) = uint8(f7)
	H = U
a8:
	bt = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	V = f9 + H
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(V))) = bt
	bu = e + H
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = -536561674306760
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	ap = base.I32_wrap_i64(c6)
	if ap != 33 {
		goto a9
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iY
	Fn1896(m, b+3072, b+1120)
	a = m.M
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i0
	ga = Fn3786(m, b+1104, 26712, 6)
	a = m.M
	bg = base.F64_convert_i32_s(ga)
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = bg
	if base.F64_eq(bg, float64(0)) != 0 {
		goto g
	}
	if c6&4294967295 != 7 {
		goto bb
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	if base.I32_trunc_sat_f64_u(nN) == 0 {
		goto g
	}
bb:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i2
	Fn3806(m, b+5520, b+1088, 392, 1241864)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c7
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = i3
	if c7&4294967167 != 67 {
		goto g
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i5
	Fn3806(m, b+3328, b+1072, 392, 1241936)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bv = 72
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[10]))))
	aq = y * 12
	W = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11])))
	gd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	if uint32(gd) <= uint32(W) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[11]))) = W + bw
	ge = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(ge+int32(uint32(W)>>4)))) = uint8(bv)
	L = W
bd:
	X = e + L
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = L + 16
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = bx
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i7
	Fn3768(m, L, bx, b+1056)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(L)
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = B
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c8
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ja
	Fn1657(m, b+5520, b+1040, b+1024, b+1008, b+992)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jc
be:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jl
	Fn3771(m, H, 1, b+896)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(H)
	if base.I32_wrap_i64(ag) != 72 {
		goto bf
	}
	gl = *(*int32)(unsafe.Add(a, uint32(e+bq)+12))
	if gl == 0 {
		goto bg
	}
	jm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jp
	Fn3806(m, b+3264, b+816, 88560, 1242008)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = db
	jq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	jr = *(*int64)(unsafe.Add(a, uint32(l5)))
	js = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jq
	Fn2464(m, b+3296, b+800, b+784, b+768)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
bh:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jC
	g = base.F64_add(g, float64(1))
	goto C
D:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iz
	fU = Fn3800(m, b+2352, b+2336)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU != -1 {
		goto x
	}
	goto E
d:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c1
	goto e
a2:
	if T&-129 != 67 {
		goto bi
	}
	iE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iH
	Fn1679(m, b+5520, b+1216, b+1200)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iJ
	goto f
F:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bj
	}
	bp = 0
bk:
	F = bp
	goto a3
bj:
	bp = -1
	goto bk
G:
	iA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iD
	Fn2471(m, b+3360, b+1184, b+1168)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto f
a4:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto e
bi:
	iK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iN
	Fn2471(m, b+5520, b+1248, b+1232)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iP
	goto f
H:
	goto a1
a7:
	f8 = Fn3696(m, bs, 72)
	a = m.M
	H = f8
	goto a8
a9:
	bg = base.F64_convert_i32_u(base.B2i32(2 < uint32(ap&-5)) & base.B2i32(ap&-129 != 67))
	goto ba
g:
	by = 72
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[10]))))
	ar = y * 12
	Y = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	gh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[12])))
	if uint32(gh) <= uint32(Y) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11]))) = Y + bz
	gi = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(gi+int32(uint32(Y)>>4)))) = uint8(by)
	N = Y
bm:
	Z = e + N
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = N + 16
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = je
	Fn3768(m, N, bA, b+976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(N)
	c9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c9
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jh
	Fn1657(m, b+5520, b+960, b+944, b+928, b+912)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jj
	goto be
bc:
	gf = Fn3696(m, bw, bv)
	a = m.M
	L = gf
	goto bd
bl:
	gj = Fn3696(m, bz, by)
	a = m.M
	N = gj
	goto bm
bf:
	jD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jG
	Fn3806(m, b+3216, b+880, 88560, 1678976)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = de
	jH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	jI = *(*int64)(unsafe.Add(a, uint32(l5)))
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jH
	Fn2464(m, b+3312, b+864, b+848, b+832)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto C
bg:
	bB = 72
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[10]))))
	as = y * 12
	aa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	gp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[12])))
	if uint32(gp) <= uint32(aa) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11]))) = aa + bC
	gq = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(aa)>>4)))) = uint8(bB)
	O = aa
bo:
	ab = e + O
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = O + 16
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = bD
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jv
	Fn3768(m, O, bD, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dc
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(O)
	jw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	jx = *(*int64)(unsafe.Add(a, uint32(l5)))
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jw
	Fn1774(m, b+5520, b+736, b+720)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jA
	goto bh
bn:
	gr = Fn3696(m, bC, bB)
	a = m.M
	O = gr
	goto bo
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(l1)
	gA = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = gA + l1
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+3008)))
	nO = *(*float64)(unsafe.Add(a, uint32(bH)+3000))
	ah = jP
	fq = nO
	goto aU
aS:
	fp = float64(1)
	goto aT
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 4607182418800017408
	dg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dg
	jS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if jS != dg {
		goto bp
	}
	nP = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_lt(nP, float64(1)) != 0 {
		goto I
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 4636737291354636288
	dh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dh
	jX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if jX != dh {
		goto br
	}
	nQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_lt(nQ, float64(100)) != 0 {
		goto J
	}
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 4647503709213818880
	di = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = di
	j2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if j2 != di {
		goto bt
	}
	nR = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_lt(nR, float64(500)) == 0 {
		goto K
	}
	bh = float64(159032)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = bh
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dj
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = j7
bu:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = j9
bv:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(l6))) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kd
	Fn3806(m, b+5520, b+528, 88496, 1245032)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ai
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dk
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l2))) = dk
	if 1 < uint64(ai+-1) {
		goto bw
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	fu = float64(0)
	if base.F64_gt(ft, fu)|base.F64_lt(ft, fu) == 1 {
		goto M
	}
N:
	lb = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lb
	lc = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lc
	Fn3806(m, b+5520, b+64, 84560, 1245536)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn3806(m, b+5520, b+48, 135360, 1245608)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = er
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = er
	ld = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = lg
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = ht + l1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+3120)))
	i = *(*float64)(unsafe.Add(a, uint32(ct)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = i
	es = base.I64_extend_i32_u(cu)
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = es
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = et
	eu = E + -1
	if 3 < uint64(eu) {
		goto h
	}
	switch base.I32_wrap_i64(eu) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bx
	}
	ev = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ev) {
		goto by
	}
	ew = ev
bz:
	a2 = ew
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = a2
	v = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	ez = ey + -1
	if 3 < uint64(ez) {
		goto i
	}
	switch base.I32_wrap_i64(ez) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bA
	}
	eA = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(eA) {
		goto bB
	}
	eB = eA
bC:
	a3 = eB
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a3
	w = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	eE = eD + -1
	if 3 < uint64(eE) {
		goto j
	}
	switch base.I32_wrap_i64(eE) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bD
	}
	eF = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(eF) {
		goto bE
	}
	eG = eF
bF:
	a4 = eG
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = a4
	switch cu + -1 {
	case 0:
		goto bG
	default:
	case 3:
		goto bH
	}
bI:
	a5 = es<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a5
	x = *(*float64)(unsafe.Add(a, uint32(l6)))
	eL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eM = eL + -1
	if 3 < uint64(eM) {
		goto k
	}
	switch base.I32_wrap_i64(eM) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bJ
	}
	eN = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(eN) {
		goto bK
	}
	eO = eN
bL:
	a6 = eO
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a6
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lm
	Fn2513(m, b+5520, b+32, b+16, b, 6, b+2464)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	goto b
aV:
	if ah == 0 {
		goto b
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jR
	gB = Fn3680(m, b+640)
	a = m.M
	if gB == 0 {
		goto b
	}
	goto B
I:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 4684705135383805952
	goto bv
bp:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jW
	gC = Fn3800(m, b+624, b+608)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC != 1 {
		goto bq
	}
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = 4684828005808209920
	goto bu
br:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j1
	gE = Fn3800(m, b+592, b+576)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != 1 {
		goto bs
	}
	goto J
K:
	bh = float64(84576)
	goto L
bt:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j6
	gG = Fn3800(m, b+560, b+544)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 1 {
		goto K
	}
	bh = float64(159032)
	goto L
M:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dl
	Fn3806(m, b+5520, b+496, 145608, 1245104)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dn
	kg = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kg
	kh = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kh
	Fn3806(m, b+5520, b+480, 84560, 1245176)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dp
	Fn3806(m, b+3280, b+464, 135360, 1245248)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if gN != 6 {
		goto bM
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kj
	Fn1927(m, b+2688, b+368)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(dr+-1) {
		goto bN
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	fw = float64(0)
	if base.F64_gt(fv, fw)|base.F64_lt(fv, fw) == 1 {
		goto T
	}
U:
	kJ = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kJ
	kK = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kK
	Fn3806(m, b+5520, b+256, 84560, 1245464)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eo
	kL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kM
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = cm + l1
	kN = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kN
	nS = *(*float64)(unsafe.Add(a, uint32(cn)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = nS
	co = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	cp = 72
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[10]))))
	aF = co * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[11])))
	hm = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	if uint32(hm) <= uint32(ac) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[11]))) = ac + cq
	hn = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(ac)>>4)))) = uint8(cp)
	j = ac
bP:
	I = cm + j
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j + 16
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kP
	Fn3768(m, j, cr, b+240)
	a = m.M
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kR
	Fn3768(m, j, 1, b+224)
	a = m.M
	kS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kT
	Fn3768(m, j, 2, b+208)
	a = m.M
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kV
	Fn3768(m, j, 3, b+192)
	a = m.M
	cs = 5
	*(*int32)(unsafe.Add(a, uint32(I))) = cs
	*(*int64)(unsafe.Add(a, uint32(I)+48)) = -2251799813685248
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kX
	Fn3768(m, j, cs, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2600)) = base.F64_convert_i32_u(j)
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ep
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k2
	Fn1776(m, b+3248, b+160, b+144, b+128)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
bQ:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k4
bR:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = la
	Fn2464(m, b+5520, b+112, b+96, b+80)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto b
bw:
	if ai == 0 {
		goto N
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kf
	gJ = Fn3680(m, b+512)
	a = m.M
	if gJ == 0 {
		goto N
	}
	goto M
bM:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ky
	Fn3806(m, b+3136, b+448, 86128, 1679912)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kz
	kA = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kA
	Fn3806(m, b+5520, b+432, 84560, 1679984)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dV
	q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	g7 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = g7 + l1
	r = *(*float64)(unsafe.Add(a, uint32(b2)+3112))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+3120)))
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	dZ = dY + -1
	if 3 < uint64(dZ) {
		goto l
	}
	switch base.I32_wrap_i64(dZ) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bS
	}
	d0 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(d0) {
		goto bT
	}
	d1 = d0
bU:
	aU = d1
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aU
	d3 = E + -1
	if 3 < uint64(d3) {
		goto m
	}
	switch base.I32_wrap_i64(d3) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bV
	}
	d4 = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(d4) {
		goto bW
	}
	d5 = d4
bX:
	aV = d5
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aV
	d7 = dX + -1
	if 3 < uint64(d7) {
		goto n
	}
	switch base.I32_wrap_i64(d7) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bY
	}
	d8 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(d8) {
		goto bZ
	}
	d9 = d8
b0:
	aW = d9
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aW
	eb = dW + -1
	if 3 < uint64(eb) {
		goto o
	}
	switch base.I32_wrap_i64(eb) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto b1
	}
	ec = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(ec) {
		goto b2
	}
	ed = ec
b3:
	aX = ed
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aX
	switch b3 + -1 {
	case 0:
		goto b4
	default:
	case 3:
		goto b5
	}
b6:
	aY = base.I64_extend_i32_u(b3)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aY
	u = *(*float64)(unsafe.Add(a, uint32(l6)))
	ei = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ej = ei + -1
	if 3 < uint64(ej) {
		goto p
	}
	switch base.I32_wrap_i64(ej) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto b7
	}
	ek = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(ek) {
		goto b8
	}
	el = ek
b9:
	aZ = el
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aZ
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kG
	Fn2513(m, b+5520, b+416, b+400, b+384, 7, b+2528)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kI
	goto bR
T:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ds
	Fn3806(m, b+3200, b+336, 86128, 1245320)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = km
	kn = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kn
	Fn3806(m, b+3168, b+320, 84560, 1245392)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ko
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aN
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kq
	du = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = du
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = gR + l1
	k = *(*float64)(unsafe.Add(a, uint32(bI)+3112))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+3120)))
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	dw = aN + -1
	if 3 < uint64(dw) {
		goto q
	}
	switch base.I32_wrap_i64(dw) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto ca
	}
	dx = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dx) {
		goto cb
	}
	dy = dx
cc:
	aO = dy
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aO
	dA = E + -1
	if 3 < uint64(dA) {
		goto r
	}
	switch base.I32_wrap_i64(dA) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cd
	}
	dB = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(dB) {
		goto ce
	}
	dC = dB
cf:
	aP = dC
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aP
	o = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	dF = dE + -1
	if 3 < uint64(dF) {
		goto s
	}
	switch base.I32_wrap_i64(dF) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cg
	}
	dG = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(dG) {
		goto ch
	}
	dH = dG
ci:
	aQ = dH
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aQ
	dJ = dv + -1
	if 3 < uint64(dJ) {
		goto t
	}
	switch base.I32_wrap_i64(dJ) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto cj
	}
	dK = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dK) {
		goto ck
	}
	dL = dK
cl:
	aR = dL
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aR
	switch bJ + -1 {
	case 0:
		goto cm
	default:
	case 3:
		goto cn
	}
co:
	aS = base.I64_extend_i32_u(bJ)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aS
	p = *(*float64)(unsafe.Add(a, uint32(l6)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dR = dQ + -1
	if 3 < uint64(dR) {
		goto u
	}
	switch base.I32_wrap_i64(dR) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto cp
	}
	dS = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(dS) {
		goto cq
	}
	dT = dS
cr:
	aT = dT
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aT
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kw
	Fn2513(m, b+3248, b+304, b+288, b+272, 7, b+2616)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bQ
bN:
	if dr == 0 {
		goto U
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kl
	gO = Fn3680(m, b+352)
	a = m.M
	if gO == 0 {
		goto U
	}
	goto T
q:
	aO = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto ab
ca:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cs
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto q
	}
cs:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ah
	}
	bM = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ct:
	aO = base.I64_extend_i32_u(bM) | -2212217395085312
	goto ab
cb:
	dy = 9221120237041090560
	goto cc
ah:
	gS = 0
	bK = Fn3674(m, gS, 4)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	at = bK + gT
	dz = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(at))) = base.F64_lt(n, float64(0))
	if uint64(dz) < 4294967296 {
		goto cu
	}
	bL = 2
cv:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bL
	bM = bK
	goto ct
cu:
	bL = 1
	goto cv
r:
	aP = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto ac
cd:
	if base.F64_ge(d, float64(0)) == 0 {
		goto cw
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto r
	}
cw:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
cx:
	aP = base.I64_extend_i32_u(bP) | -2212217395085312
	goto ac
ce:
	dC = 9221120237041090560
	goto cf
ai:
	gU = 0
	bN = Fn3674(m, gU, 4)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	au = bN + gV
	dD = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(d, float64(0))
	if uint64(dD) < 4294967296 {
		goto cy
	}
	bO = 2
cz:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bO
	bP = bN
	goto cx
cy:
	bO = 1
	goto cz
s:
	aQ = dE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto ad
cg:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cA
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto s
	}
cA:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	bS = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cB:
	aQ = base.I64_extend_i32_u(bS) | -2212217395085312
	goto ad
ch:
	dH = 9221120237041090560
	goto ci
aj:
	gW = 0
	bQ = Fn3674(m, gW, 4)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	av = bQ + gX
	dI = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(o, float64(0))
	if uint64(dI) < 4294967296 {
		goto cC
	}
	bR = 2
cD:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bR
	bS = bQ
	goto cB
cC:
	bR = 1
	goto cD
t:
	aR = dv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto ae
cj:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cE
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto t
	}
cE:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	bV = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cF:
	aR = base.I64_extend_i32_u(bV) | -2212217395085312
	goto ae
ck:
	dL = 9221120237041090560
	goto cl
ak:
	gY = 0
	bT = Fn3674(m, gY, 4)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = bT + gZ
	dM = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(l, float64(0))
	if uint64(dM) < 4294967296 {
		goto cG
	}
	bU = 2
cH:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bU
	bV = bT
	goto cF
cG:
	bU = 1
	goto cH
cn:
	if base.F64_ge(k, float64(0)) == 0 {
		goto cI
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto co
	}
cI:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cJ:
	aS = base.I64_extend_i32_u(bY) | -2212217395085312
	goto af
cm:
	dN = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dN) {
		goto cK
	}
	dO = dN
cL:
	aS = dO
	goto af
cK:
	dO = 9221120237041090560
	goto cL
al:
	g0 = 0
	bW = Fn3674(m, g0, 4)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bW + g1
	dP = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(k, float64(0))
	if uint64(dP) < 4294967296 {
		goto cM
	}
	bX = 2
cN:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bX
	bY = bW
	goto cJ
cM:
	bX = 1
	goto cN
u:
	aT = dQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto ag
cp:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cO
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto u
	}
cO:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto am
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto am
	}
	b1 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cP:
	aT = base.I64_extend_i32_u(b1) | -2212217395085312
	goto ag
cq:
	dT = 9221120237041090560
	goto cr
am:
	g2 = 0
	bZ = Fn3674(m, g2, 4)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = bZ + g3
	dU = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(p, float64(0))
	if uint64(dU) < 4294967296 {
		goto cQ
	}
	b0 = 2
cR:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = b0
	b1 = bZ
	goto cP
cQ:
	b0 = 1
	goto cR
l:
	aU = dY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto V
bS:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cS
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto l
	}
cS:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	b6 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cT:
	aU = base.I64_extend_i32_u(b6) | -2212217395085312
	goto V
bT:
	d1 = 9221120237041090560
	goto bU
an:
	g8 = 0
	b4 = Fn3674(m, g8, 4)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, _consts[1]))
	az = b4 + g9
	d2 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(q, float64(0))
	if uint64(d2) < 4294967296 {
		goto cU
	}
	b5 = 2
cV:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b5
	b6 = b4
	goto cT
cU:
	b5 = 1
	goto cV
m:
	aV = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto W
bV:
	if base.F64_ge(d, float64(0)) == 0 {
		goto cW
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto m
	}
cW:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto ao
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto ao
	}
	b9 = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
cX:
	aV = base.I64_extend_i32_u(b9) | -2212217395085312
	goto W
bW:
	d5 = 9221120237041090560
	goto bX
ao:
	ha = 0
	b7 = Fn3674(m, ha, 4)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = b7 + hb
	d6 = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(d, float64(0))
	if uint64(d6) < 4294967296 {
		goto cY
	}
	b8 = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = b8
	b9 = b7
	goto cX
cY:
	b8 = 1
	goto cZ
n:
	aW = dX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto X
bY:
	if base.F64_ge(t, float64(0)) == 0 {
		goto c0
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto n
	}
c0:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	cc = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
c1:
	aW = base.I64_extend_i32_u(cc) | -2212217395085312
	goto X
bZ:
	d9 = 9221120237041090560
	goto b0
ap:
	hc = 0
	ca = Fn3674(m, hc, 4)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = ca + hd
	ea = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(t, float64(0))
	if uint64(ea) < 4294967296 {
		goto c2
	}
	cb = 2
c3:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cb
	cc = ca
	goto c1
c2:
	cb = 1
	goto c3
o:
	aX = dW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto Y
b1:
	if base.F64_ge(s, float64(0)) == 0 {
		goto c4
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto o
	}
c4:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	cf = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
c5:
	aX = base.I64_extend_i32_u(cf) | -2212217395085312
	goto Y
b2:
	ed = 9221120237041090560
	goto b3
aq:
	he = 0
	cd = Fn3674(m, he, 4)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = cd + hf
	ee = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(s, float64(0))
	if uint64(ee) < 4294967296 {
		goto c6
	}
	ce = 2
c7:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ce
	cf = cd
	goto c5
c6:
	ce = 1
	goto c7
b5:
	if base.F64_ge(r, float64(0)) == 0 {
		goto c8
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto b6
	}
c8:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto ar
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto ar
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
c9:
	aY = base.I64_extend_i32_u(ci) | -2212217395085312
	goto Z
b4:
	ef = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ef) {
		goto da
	}
	eg = ef
db:
	aY = eg
	goto Z
da:
	eg = 9221120237041090560
	goto db
ar:
	hg = 0
	cg = Fn3674(m, hg, 4)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = cg + hh
	eh = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(r, float64(0))
	if uint64(eh) < 4294967296 {
		goto dc
	}
	ch = 2
dd:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ch
	ci = cg
	goto c9
dc:
	ch = 1
	goto dd
p:
	aZ = ei<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aa
b7:
	if base.F64_ge(u, float64(0)) == 0 {
		goto de
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
de:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto as
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto as
	}
	cl = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
df:
	aZ = base.I64_extend_i32_u(cl) | -2212217395085312
	goto aa
b8:
	el = 9221120237041090560
	goto b9
as:
	hi = 0
	cj = Fn3674(m, hi, 4)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = cj + hj
	em = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(u, float64(0))
	if uint64(em) < 4294967296 {
		goto dg
	}
	ck = 2
dh:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ck
	cl = cj
	goto df
dg:
	ck = 1
	goto dh
bO:
	ho = Fn3696(m, cq, cp)
	a = m.M
	j = ho
	goto bP
h:
	a2 = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto O
bx:
	if base.F64_ge(d, float64(0)) == 0 {
		goto di
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto h
	}
di:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto at
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto at
	}
	cx = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
dj:
	a2 = base.I64_extend_i32_u(cx) | -2212217395085312
	goto O
by:
	ew = 9221120237041090560
	goto bz
at:
	hu = 0
	cv = Fn3674(m, hu, 4)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = cv + hv
	ex = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(d, float64(0))
	if uint64(ex) < 4294967296 {
		goto dk
	}
	cw = 2
dl:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cw
	cx = cv
	goto dj
dk:
	cw = 1
	goto dl
i:
	a3 = ey<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto P
bA:
	if base.F64_ge(v, float64(0)) == 0 {
		goto dm
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto i
	}
dm:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto au
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto au
	}
	cA = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
dn:
	a3 = base.I64_extend_i32_u(cA) | -2212217395085312
	goto P
bB:
	eB = 9221120237041090560
	goto bC
au:
	hw = 0
	cy = Fn3674(m, hw, 4)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = cy + hx
	eC = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(v, float64(0))
	if uint64(eC) < 4294967296 {
		goto do
	}
	cz = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cz
	cA = cy
	goto dn
do:
	cz = 1
	goto dp
j:
	a4 = eD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto Q
bD:
	if base.F64_ge(w, float64(0)) == 0 {
		goto dq
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto j
	}
dq:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto av
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto av
	}
	cD = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
dr:
	a4 = base.I64_extend_i32_u(cD) | -2212217395085312
	goto Q
bE:
	eG = 9221120237041090560
	goto bF
av:
	hy = 0
	cB = Fn3674(m, hy, 4)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = cB + hz
	eH = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(w, float64(0))
	if uint64(eH) < 4294967296 {
		goto ds
	}
	cC = 2
dt:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cC
	cD = cB
	goto dr
ds:
	cC = 1
	goto dt
bH:
	if base.F64_ge(i, float64(0)) == 0 {
		goto du
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto bI
	}
du:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto aw
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto aw
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
dv:
	a5 = base.I64_extend_i32_u(cG) | -2212217395085312
	goto R
bG:
	eI = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(eI) {
		goto dw
	}
	eJ = eI
dx:
	a5 = eJ
	goto R
dw:
	eJ = 9221120237041090560
	goto dx
aw:
	hA = 0
	cE = Fn3674(m, hA, 4)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = cE + hB
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(i, float64(0))
	if uint64(eK) < 4294967296 {
		goto dy
	}
	cF = 2
dz:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cF
	cG = cE
	goto dv
dy:
	cF = 1
	goto dz
k:
	a6 = eL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto S
bJ:
	if base.F64_ge(x, float64(0)) == 0 {
		goto dA
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto k
	}
dA:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto ax
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto ax
	}
	cJ = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
dB:
	a6 = base.I64_extend_i32_u(cJ) | -2212217395085312
	goto S
bK:
	eO = 9221120237041090560
	goto bL
ax:
	hC = 0
	cH = Fn3674(m, hC, 4)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = cH + hD
	eP = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(x, float64(0))
	if uint64(eP) < 4294967296 {
		goto dC
	}
	cI = 2
dD:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cI
	cJ = cH
	goto dB
dC:
	cI = 1
	goto dD
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	nT = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	cK = base.I32_trunc_sat_f64_u(nT)
	if cK != 0 {
		goto dE
	}
	fx = float64(0)
dF:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = fx
	if cK == 0 {
		goto aF
	}
	goto aE
dE:
	fx = float64(1)
	goto dF
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	nU = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	cN = base.I32_trunc_sat_f64_u(nU)
	if cN != 0 {
		goto dG
	}
	fy = float64(0)
dH:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = fy
	if cN == 0 {
		goto aI
	}
	goto aH
dG:
	fy = float64(1)
	goto dH
aJ:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(cR)
	goto aK
aL:
	*(*uint16)(unsafe.Add(a, uint32(ad)+6)) = uint16(cS)
	goto aM
aN:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(cU)
	goto aO
c:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = mn
	goto aP
y:
	ms = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mv
	Fn3806(m, b+5520, b+1872, 145608, 1244312)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = e8
	mw = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mw
	mx = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mx
	Fn3806(m, b+5520, b+1856, 92344, 1244384)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fa
	Fn3806(m, b+5520, b+1840, 140752, 1244456)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fc
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = my
	if base.I32_wrap_i64(fc) != 6 {
		goto dI
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mA
	Fn1927(m, b+2752, b+1712)
	a = m.M
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(fd+-1) {
		goto dJ
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	fD = float64(0)
	if base.F64_gt(fC, fD)|base.F64_lt(fC, fD) == 1 {
		goto ay
	}
az:
	m5 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = m5
	m6 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = m6
	Fn3806(m, b+3280, b+1568, 92344, 1244672)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	cV = 72
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[10]))))
	aM = y * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[11])))
	ib = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	if uint32(ib) <= uint32(ae) {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[11]))) = ae + cW
	ic = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(ae)>>4)))) = uint8(cV)
	J = ae
dL:
	af = e + J
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = J + 16
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	m7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = m8
	Fn3768(m, J, cX, b+1552)
	a = m.M
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = na
	Fn3768(m, J, 1, b+1536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(J)
	fm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fm
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nf
	Fn1776(m, b+5520, b+1520, b+1504, b+1488)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = nh
dM:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = nj
dN:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = np
	Fn2464(m, b+5520, b+1472, b+1456, b+1440)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = nr
	goto aR
aQ:
	if e7 == 0 {
		goto z
	}
	mq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mr
	hZ = Fn3680(m, b+1888)
	a = m.M
	if hZ == 0 {
		goto z
	}
	goto y
dI:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fk
	Fn3806(m, b+3184, b+1824, 86128, 1679768)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = mQ
	mR = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mR
	mS = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mS
	Fn3806(m, b+3152, b+1808, 92344, 1679840)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = m2
	Fn3633(m, b+5520, b+1792, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = m4
	goto dN
ay:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fe
	Fn3806(m, b+5520, b+1680, 86128, 1244528)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fg
	mD = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mD
	mE = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mE
	Fn3806(m, b+5520, b+1664, 92344, 1244600)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fj
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mM
	Fn3633(m, b+5520, b+1648, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mO
	goto dM
dJ:
	if fd == 0 {
		goto az
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mC
	h3 = Fn3680(m, b+1696)
	a = m.M
	if h3 == 0 {
		goto az
	}
	goto ay
dK:
	id = Fn3696(m, cW, cV)
	a = m.M
	J = id
	goto dL
}
func Fn959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, cT, b, S, T, a2, x, u, y, z, A, B, H, U, af, ag int32
	var ah, ai, V, aC, cU, cV, cW, cX, F, v, cY, aD, J, K, cZ, c0 int32
	var aj, c1, a3, c2, c3, aE, c4, c5, a4, a5, c6, c7, a6, aF, aG, W int32
	var a7, c8, c9, a8, da, a9, db, ba, bb, L, I, N, O, t, P, aH int32
	var X, dc, aI, dd, de, df, dg, dh, di, bc, bd, be, bf, bg, bh, bi int32
	var dj, dk, bj, aJ, aK, Y, bk, dl, dm, bl, dn, bm, do, bn, bo, g int32
	var h, i, j, k, l, e, o, p, c, f, ak, bp, q, dp, bq, dq int32
	var dr, ds, dt, br, du, bs, aL, r, dv, dw, dx, dy, dz, dA, bt, dB int32
	var dC, dD, dE, dF, dG, dH, bu, dI, bv, bw, dJ, dK, bx, dL, dM, dN int32
	var dO, by, dP, dQ, dR, dS, bz, dT, bA, bB, bC, al, Z, dU, am, dV int32
	var dW, G, bD, dX, dY, dZ, d0, bE, d1, aM, d2, d3, d4, d5, d6, C int32
	var bF, bG, d7, d8, d9, ea, bH, eb, ec, ed, bI, ee, ef, aN, eg, eh int32
	var aa, ei, aO, ej, ek, el, em, en, eo, an, ao, ap, aq, ar, as, at int32
	var ab, ac, ad, Q, au, av, ep, eq, er, es, et, bJ, eu, ev, bK, bL int32
	var aP, bM, bN, ew, aQ, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL int32
	var bO, D, aw, aR, R, bP, eM, eN, eO, E, aS, bQ, eP, eQ, bR, n float64
	var d, bS, eR, bT, eS, bU, aT, eT, eU, eV, bV, bW, eW, bX, bY, eX float64
	var eY, eZ, e0, e1, e2, e3, bZ, b0, e4, e5, e6, b1, e7, b2, b3, b4 float64
	var e8, e9, b5, fa, b6, fb, aU, fc, fd, b7, fe, b8, ff, fg, fh, fi float64
	var fj, b9, ca, fk, fl, ax, ay, aV, cb, fm, fn, fo float64
	var s, fp, fq, cc, fr, fs, ft, fu, fv, fw, fx, fy, cd, fz, fA, aW int64
	var ae, ce, cf, fB, fC, fD, fE, cg, fF, fG, fH, ch, ci, fI, fJ, fK int64
	var aX, fL, fM, cj, fN, fO, fP, fQ, fR, fS, az, ck, fT, cl, fU, fV int64
	var fW, fX, fY, aY, cm, fZ, f0, f1, f2, cn, co, cp, f3, f4, cq, f5 int64
	var cr, f6, f7, cs, f8, ct, f9, ga, gb, gc, gd, ge, cu, aA, gf, gg int64
	var gh, cv, gi, cw, cx, gj, gk, gl, gm, gn, gp, gq, gr, cy, gs, gt int64
	var gu, gv, gw, gx, gy, gz, cz, cA, gA, cB, gB, gC, gD, cC, cD, gE int64
	var gF, cE, cF, gG, gH, gI, gJ, cG, gK, gL, gM, cH, gN, cI, gO, gP int64
	var gQ, cJ, cK, gR, gS, gT, aZ, gU, gV, gW, gX, cL, cM, gY, gZ, g0 int64
	var cN, cO, g1, g2, g3, cP, g4, g5, g6, cQ, g7, g8, g9, ha, hb, hc int64
	var hd, he, cR, hf, hg, a0, a1, hh, hi, hj, aB, hk, hl, hm, hn, ho int64
	var hp, hq, cS int64
	_, _, _, _, _, _, _, _, _ = c5, c7, c8, dk, dl, d2, d4, eg, en
	w = 0
	bO = float64(0)
	cT = m.G0
	b = cT - 12192
	m.G0 = b
	S = 33030144
	T = b + 1672
	a2 = -1
	x = w
	u = w
	y = w
	D = bO
	z = w
	A = w
	B = w
	H = w
	U = w
	af = w
	ag = w
	ah = w
	ai = w
	aw = bO
	V = w
	aC = w
K:
	switch a2 + -1 {
	case 0:
		L = H
		I = U
		N = af
		O = ag
		t = ah
		P = ai
		E = aw
		aH = aC
		goto h
	case 1:
		g = x
		h = y
		n = D
		i = z
		j = A
		k = B
		l = H
		e = U
		o = af
		p = ag
		c = ah
		f = ai
		d = aw
		ak = V
		bp = aC
		goto i
	default:
	}
	if uint32(S) <= uint32(b+1696) {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cU-(b+1696)) < 131073 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aw
	cV = V & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(cV)
	Fn1427(m, b+1696)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
j:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = s
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1564)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = s
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	v = F + l1
	cY = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = s
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	aR = *(*float64)(unsafe.Add(a, uint32(v)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = base.I64_extend_i32_u(aD) & 255
	J = v + 32
	K = v + 24
	R = base.F64_convert_i32_u(l1)
	if 1 < uint32((aD+-1)&255) {
		goto L
	}
	bP = float64(0)
	if base.F64_gt(aR, bP)|base.F64_lt(aR, bP) == 1 {
		goto k
	}
d:
	eL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eL == 0 {
		goto M
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hq
N:
	m.G0 = b + 12192
	return
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto O
b:
	goto P
a:
	ev = int32(m.ExcTag)
	ho = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ev == 0 {
		goto Q
	}
	m.ExcPending = 1
R:
	return
l:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aV
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a1
	if 1 < uint64(a1+-1) {
		goto S
	}
	cb = float64(0)
	if base.F64_gt(aV, cb)|base.F64_lt(aV, cb) == 1 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	et = 2
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(et)
T:
	bJ = av & 1
	if bJ != 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(bJ)
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hn
	Fn3692(m, b+16)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
o:
	ei = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(ei)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aa
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	aO = ak & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(aO)
	Fn3723(m, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i))) = n
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if uint32(g&255) < 3 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(aO)
	Fn3723(m, l1)
	a = m.M
U:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ej = 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(b)+1564))
	if ek != 1 {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(aO)
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b))) = hg
	Fn3692(m, b)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto b
e:
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = eh + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1564)) = 3
	aa = aN
	goto o
W:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(bG) & 255
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = b7
	if uint32(S) <= uint32(b+10048) {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d7-(b+10048)) < 131073 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn1427(m, b+10048)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
p:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cM
	if bG&255 != 72 {
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(b7))))
	bH = 0
	b8 = base.F64_convert_i32_u(d9)
Y:
	if bH != 0 {
		goto q
	}
	if base.F64_ne(b8, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 0
Z:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g3
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cP
	if base.I32_wrap_i64(cP) != 7 {
		goto aa
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1480))
	if base.I32_trunc_sat_f64_u(ff) == 0 {
		goto ab
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	fg = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = fg
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g6
	Fn3806(m, b+1080, b+128, 95400, 1126160)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cQ
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g7
	if cQ != 1 {
		goto ac
	}
	bI = b + 1600
ad:
	fh = *(*float64)(unsafe.Add(a, uint32(bI)))
	ha = *(*int64)(unsafe.Add(a, uint32(l)))
	if ha != 1 {
		goto ae
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	b9 = fi
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	ca = base.F64_sub(fh, b9)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = he
	Fn962(m, b+1032, l1, b+80, ca)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	cR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cR
	fk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cR
	aN = C
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = 4607182418800017408
	cL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cL
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cL
	aN = bF
	goto e
f:
	fc = *(*float64)(unsafe.Add(a, uint32(c)+152))
	if base.I32_trunc_sat_f64_u(fc) == 0 {
		goto W
	}
	bF = C
	goto r
s:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if d6 != 7 {
		bF = r
		goto r
	}
	C = r
	goto f
ag:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = d5 + -1
	gW = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gW
	gX = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gX
	an = x
	ao = u
	ap = y
	ax = D
	aq = z
	ar = A
	as = B
	at = L
	ab = I
	ac = N
	ad = O
	Q = t
	au = P
	ay = E
	av = X
	goto l
i:
	if bp != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	q = ak & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fE
	Fn960(m, b+1416, l1, b+832)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(bq) & 255
	bS = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bS
	if uint32(S) <= uint32(b+3808) {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dq-(b+3808)) < 131073 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn1427(m, b+3808)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
t:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cg
	if bq&255 != 72 {
		goto ai
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bS))))
	br = 0
	bT = base.F64_convert_i32_u(ds)
aj:
	if br != 0 {
		goto u
	}
	if base.F64_ne(bT, float64(0)) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 0
ak:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fK
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aX
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = eS
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto al
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn3723(m, l1)
	a = m.M
al:
	bU = *(*float64)(unsafe.Add(a, uint32(c)+152))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if bs != 7 {
		goto am
	}
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		C = u
		goto f
	}
am:
	aL = bs
	r = u
	aT = bU
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aL) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fM
	Fn3806(m, b+1384, b+768, 95416, 1125440)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cj
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fN
	if cj != 1 {
		goto w
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if fO != 1 {
		goto w
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_gt(eT, eU) != 0 {
		goto x
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(e))) = fW
	eW = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fY
	Fn3806(m, b+1336, b+672, 95360, 1125584)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aY
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aY
	bt = base.I32_wrap_i64(aY)
	if bt != 33 {
		goto an
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f0
	Fn1896(m, b+1320, b+656)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f2
	dB = Fn3786(m, b+640, 26696, 8)
	a = m.M
	bY = base.F64_convert_i32_s(dB)
ao:
	if base.F64_eq(bY, float64(0)) != 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	eX = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = eX
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cn
	if cn != 0 {
		goto aq
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn3694(m, 42, 85048)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
h:
	X = base.B2i32(aH == 0)
	if aH != 0 {
		goto ag
	}
	dc = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+64)) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+80)))
	aS = *(*float64)(unsafe.Add(a, uint32(t)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = base.I64_extend_i32_u(aI) & 255
	if 1 < uint32((aI+-1)&255) {
		goto ar
	}
	bQ = float64(0)
	if base.F64_gt(aS, bQ)|base.F64_lt(aS, bQ) == 1 {
		goto y
	}
g:
	dh = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+128)) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(t)+120)) = 4607182418800017408
	di = 0
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = bc + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+1564)) = di
	be = t + 144
	bf = t + 136
	bg = t + 128
	bh = t + 120
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t)+144)))
	bR = *(*float64)(unsafe.Add(a, uint32(t)+136))
	dj = *(*int32)(unsafe.Add(a, _consts[43]))
	if bc < dj {
		bm = bd
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = be
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bh
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = E
	dk = 0
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	aJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if bj <= aJ {
		bk = aJ
		goto as
	}
	aK = aJ
at:
	if aK != 0 {
		goto au
	}
	Y = 8
av:
	if Y < bj {
		aK = Y
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = Y
	bk = Y
as:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[44]))
	bl = Fn1423(m, dm, bk*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = bl
	if bl != 0 {
		goto aw
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	aj = V & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = F + c1
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cc
	eM = *(*float64)(unsafe.Add(a, uint32(a3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cc
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fr
	Fn3806(m, b+1648, b+944, 95312, 1124720)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(aj)
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fv
	Fn2475(m, b+1464, b+928, b+912)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fx
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = eN
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(v)+48)) = uint8(fy)
	aE = b + 1688
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if uint32(c4) < 3 {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(aj)
	Fn3723(m, l1)
	a = m.M
ax:
	c5 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[39]))
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 4607182418800017408
	cd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cd
	eO = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cd
	c6 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a4 < c6 {
		a9 = a5
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(aj)
	c7 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[39]))
	aF = *(*int32)(unsafe.Add(a, _consts[43]))
	if a6 <= aF {
		a7 = aF
		goto ay
	}
	aG = aF
az:
	if aG != 0 {
		goto aA
	}
	W = 8
aB:
	if W < a6 {
		aG = W
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = W
	a7 = W
ay:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[44]))
	a8 = Fn1423(m, c9, a7*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = a8
	if a8 != 0 {
		goto aC
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if aD&255 == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = F
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = R
	cZ = V & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(cZ)
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fq
	c0 = Fn3680(m, b+960)
	a = m.M
	if c0 == 0 {
		goto d
	}
	goto k
A:
	db = *(*int32)(unsafe.Add(a, _consts[44]))
	ba = db + a9*164 + -164
	bb = b + 980
	if bb == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	L = aE
	I = T
	N = J
	O = K
	t = v
	P = F
	E = R
	aH = 0
	goto h
aC:
	da = *(*int32)(unsafe.Add(a, _consts[39]))
	a9 = da
	goto A
aA:
	W = aG << 1
	goto aB
aD:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = 37
	*(*int64)(unsafe.Add(a, uint32(I))) = aW
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(t)+72)) = ae
	de = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+80)) = uint8(de)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aW
	eP = *(*float64)(unsafe.Add(a, uint32(t)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eP
	eQ = *(*float64)(unsafe.Add(a, uint32(t)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = eQ
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(t)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ce
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(t)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cf
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	Fn2464(m, b+1432, b+880, b+864, b+848)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+112)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(t)+104)) = -4616189618054758400
	goto g
ar:
	if aI&255 == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = E
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fA
	dd = Fn3680(m, b+896)
	a = m.M
	if dd == 0 {
		goto g
	}
	goto y
z:
	do = *(*int32)(unsafe.Add(a, _consts[44]))
	bn = do + bm*164 + -164
	bo = b + 980
	if bo == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	g = bi
	h = be
	n = bR
	i = bf
	j = bg
	k = bh
	l = L
	e = I
	o = N
	p = O
	c = t
	f = P
	d = E
	ak = X
	bp = 0
	goto i
aw:
	dn = *(*int32)(unsafe.Add(a, _consts[39]))
	bm = dn
	goto z
au:
	Y = aK << 1
	goto av
aE:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1564)) = 1
	gU = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gV
	aa = u
	goto o
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fG
	Fn2465(m, b+3792, b+816)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	eR = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	br = base.B2i32(fH != 1)
	bT = eR
	goto aj
u:
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ch
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ch
	Fn2471(m, b+1400, b+800, b+784)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto ak
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ck
	eV = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = eV
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	Fn2475(m, b+1368, b+720, b+704)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	if 1 < uint64(cl+-1) {
		goto aF
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1368))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		goto c
	}
	goto s
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fS
	dw = Fn3800(m, b+752, b+736)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 1 {
		goto c
	}
	goto x
aF:
	if cl == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fV
	dz = Fn3680(m, b+688)
	a = m.M
	if dz != 0 {
		goto s
	}
	goto c
an:
	if bt == 6 {
		goto aG
	}
	bX = float64(0)
aH:
	bY = bX
	goto ao
aG:
	bX = float64(1)
	goto aH
B:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = b5
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = base.I64_extend_i32_u(bD) & 255
	if uint32(S) <= uint32(b+7968) {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dX-(b+7968)) < 131073 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn1427(m, b+7968)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
C:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cI
	if bD&255 != 72 {
		goto aI
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(b5))))
	bE = 0
	b6 = base.F64_convert_i32_u(dZ)
aJ:
	if bE != 0 {
		goto D
	}
	if base.F64_ne(b6, float64(0)) != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
aK:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gT
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aZ
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = fb
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aZ)
	if uint32(base.I32_wrap_i64(aZ)) < 3 {
		goto aL
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn3723(m, l1)
	a = m.M
aL:
	aU = *(*float64)(unsafe.Add(a, uint32(c)+152))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if aM != 7 {
		aL = aM
		r = G
		aT = aU
		goto v
	}
	if base.I32_trunc_sat_f64_u(aU) != 0 {
		aL = aM
		r = G
		aT = aU
		goto v
	}
	C = G
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cH
	e9 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gN
	Fn961(m, b+1128, b, b+624)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	G = r
	goto B
aq:
	co = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = co
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = co
	Fn1559(m, b+1600, b+608, 95360, b+592, 1125656, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cq
	eY = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eY
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cq
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f5
	Fn3806(m, b+1584, b+576, 95440, 1125728)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(i))) = eZ
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cr)
	if uint32(base.I32_wrap_i64(cr)) < 3 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn3723(m, l1)
	a = m.M
aM:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cs
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cs
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f8
	Fn3806(m, b+1288, b+560, 95416, 1125800)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ct
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f9
	if ct != 1 {
		goto E
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if ga != 1 {
		goto E
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bu = base.F64_le(e1, e2)
aN:
	cu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cu
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bu)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cu
	Fn2464(m, b+1512, b+512, b+496, b+480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bv)
	bw = f + bv
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(bw)+16)))
	e3 = *(*float64)(unsafe.Add(a, uint32(bw)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cv
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gi
	Fn3806(m, b+1256, b+464, 95312, 1125872)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gk
	Fn2475(m, b+1240, b+448, b+432)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gm
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1520))
	if bx != 33 {
		goto aO
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gp
	Fn1896(m, b+1224, b+416)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gr
	dL = Fn3786(m, b+400, 26696, 8)
	a = m.M
	b0 = base.F64_convert_i32_s(dL)
aP:
	if base.F64_eq(b0, float64(0)) != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = d
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cy
	e4 = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = e4
	if cy != 0 {
		goto aR
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn3694(m, 42, 85048)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ge
	dG = Fn3800(m, b+544, b+528)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bu = base.B2i32(dG < 1)
	goto aN
aO:
	if bx == 6 {
		goto aS
	}
	bZ = float64(0)
aT:
	b0 = bZ
	goto aP
aS:
	bZ = float64(1)
	goto aT
aQ:
	cA = 37
	*(*int64)(unsafe.Add(a, uint32(e))) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cA
	e6 = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = e6
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = b1
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gA
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = base.I64_extend_i32_u(by) & 255
	if uint32(S) <= uint32(b+5888) {
		goto F
	}
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dP-(b+5888)) < 131073 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	Fn1427(m, b+5888)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
F:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cB
	if by&255 != 72 {
		goto aU
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(b1))))
	bz = 0
	b2 = base.F64_convert_i32_u(dR)
aV:
	if bz != 0 {
		goto G
	}
	if base.F64_ne(b2, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 0
aW:
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1176))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if cF != 1 {
		goto aX
	}
	al = base.B2i32(cE == 1) & base.F64_eq(b3, b4)
	Z = r
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_s(al)
	if al == 0 {
		am = Z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cG
	e8 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1496)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cG
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gK
	Fn961(m, b+1160, b, b+304)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	am = Z
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = am
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gM
	Fn960(m, b+1144, l1, b+288)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	G = am
	goto B
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gv
	Fn1559(m, b+1208, b+224, 95360, b+208, 1125944, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gz
	Fn960(m, b+1192, l1, b+192)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = 4607182418800017408
	cz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = cz
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cz
	aN = r
	goto e
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gC
	Fn2465(m, b+5872, b+384)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	bz = base.B2i32(gD != 1)
	b2 = e7
	goto aV
G:
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cC
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cC
	Fn2471(m, b+1176, b+368, b+352)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aW
aX:
	bA = base.I32_wrap_i64(cE)
	bB = base.I32_wrap_i64(cF)
	if bB&-129 != 67 {
		goto aY
	}
	if bA&-129 == 67 {
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
		gG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = gG
		gH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = gI
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = gJ
		bC = Fn3787(m, b+336, b+320)
		a = m.M
		al = bC
		Z = bC
		goto H
	}
aY:
	if bB != bA {
		*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 0
		am = r
		goto I
	}
	al = base.B2i32(base.I32_trunc_sat_f64_u(b3) == base.I32_trunc_sat_f64_u(b4))
	Z = r
	goto H
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gP
	Fn2465(m, b+7952, b+272)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	bE = base.B2i32(gQ != 1)
	b6 = fa
	goto aJ
D:
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cJ
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cJ
	Fn2471(m, b+1112, b+256, b+240)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aK
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gZ
	Fn2465(m, b+10032, b+176)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	bH = base.B2i32(g0 != 1)
	b8 = fe
	goto Y
q:
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = cN
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	Fn2471(m, b+1096, b+160, b+144)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto Z
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g9
	Fn1523(m, b+1064, b+112)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bI = b + 1064
	goto ad
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(q)
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hc
	Fn1523(m, b+1048, b+96)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1048))
	b9 = fj
	goto af
V:
	em = *(*int32)(unsafe.Add(a, uint32(b)+1564))
	if em == 3 {
		goto aZ
	}
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a0
aZ:
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = eo + -1
	an = g
	ao = aa
	ap = h
	ax = n
	aq = i
	ar = j
	as = k
	at = l
	ab = e
	ac = o
	ad = p
	Q = c
	au = f
	ay = d
	av = ak
	goto l
m:
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+240)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = hj
	fm = *(*float64)(unsafe.Add(a, uint32(Q)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ao
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ab
	er = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(er)
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = au
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn2475(m, b+1000, b+48, b+32)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto T
S:
	if a1 == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ay
	ep = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = uint8(ep)
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hi
	eq = Fn3680(m, b+64)
	a = m.M
	if eq == 0 {
		goto n
	}
	goto m
Q:
	bK = int32(ho)
	m.G0 = b
	bL = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = b + 980
	bN = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if bN == 0 {
		goto J
	}
	if bM == 0 {
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ew == bM {
		goto a0
	}
	aQ = 0
a1:
	if aQ != 0 {
		fn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		ex = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		ey = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		ez = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		eA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		eB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		eC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))))
		eE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		eF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		eG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		eH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))))
		eJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		a2 = aQ
		x = eI
		u = eJ
		y = eH
		D = fo
		z = eG
		A = eF
		B = eE
		H = eC
		U = eB
		af = eA
		ag = ez
		ah = ey
		ai = ex
		aw = fn
		V = eD
		aC = bL
		goto K
	}
	Fn21(m, aP, bL)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aQ = bN
	goto a1
M:
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
	goto N
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eE, b, eF, eG, eH, eI, eJ, i, eK, q, aT, x, aU, eL, eM, eN int32
	var eO, aV, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, r, d, e0 int32
	var e1, e2, aW, e3, e4, aX, e5, e6, e7, aY, e8, e9, fa, fb, aZ, fc int32
	var fd, fe, ff, fg, fh, P, fi, fj, fk, fl, fm, fn, fo, fp, a0, fq int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, a1, a2, Q, y, fB, fC int32
	var fD, fE, s, fF, a3, z, a4, p, fG, fH, fI, fJ, fK, a5, a6, a7 int32
	var R, A, fL, fM, fN, t, B, a8, fO, a9, fP, S, ba, bb, fQ, fR int32
	var bc, fS, j, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, bd, be, bf, T, C, gd, ge, gf, u int32
	var D, bg, gg, bh, gh, U, bi, bj, gi, gj, bk, gk, bl, gl, gm, gn int32
	var bm, bn, bo, V, E, gp, gq, gr, v, F, bp, gs, bq, gt, W, br int32
	var bs, gu, gv, bt, gw, gx, gy, gz, gA, k, gB, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, X, gR, gS, l, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, Y, g9 int32
	var ha, bu, hb, hc, n, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, Z, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, bv, hK, bw, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, G, ij, ik, il, im int32
	var c, in, io, ip, iq, bx, ir, is, it, iu, aa, iv, iw, ix, iy, iz int64
	var iA, iB, by, iC, iD, bz, ab, iE, iF, iG, iH, iI, iJ, iK, ac, iL int64
	var iM, iN, iO, iP, ad, iQ, iR, iS, iT, iU, ae, iV, iW, iX, iY, iZ int64
	var i0, i1, af, i2, i3, i4, i5, i6, bA, bB, bC, bD, i7, i8, i9, ja int64
	var jb, jc, jd, je, bE, bF, jf, jg, bG, bH, jh, ji, jj, jk, H, bI int64
	var bJ, bK, jl, jm, bL, bM, jn, jo, bN, bO, jp, jq, jr, js, bP, jt int64
	var ju, jv, bQ, jw, jx, jy, bR, bS, jz, jA, ag, ah, bT, bU, bV, bW int64
	var jB, jC, bX, bY, jD, jE, jF, jG, bZ, jH, jI, jJ, b0, jK, jL, jM int64
	var b1, b2, jN, jO, ai, jP, jQ, jR, jS, jT, aj, jU, jV, jW, jX, jY int64
	var b3, b4, jZ, j0, b5, j1, j2, j3, b6, b7, j4, j5, b8, b9, j6, j7 int64
	var ca, cb, j8, j9, I, cc, ka, kb, cd, ce, kc, kd, ke, kf, cf, cg int64
	var kg, kh, ki, kj, ch, ci, cj, ck, cl, cm, cn, J, co, cp, kk, kl int64
	var km, kn, ko, K, kp, kq, cq, cr, kr, ks, kt, ku, cs, ct, kv, kw int64
	var kx, ky, kz, kA, cu, cv, cw, cx, cy, cz, cA, L, cB, cC, kB, kC int64
	var kD, kE, kF, cD, kG, kH, cE, cF, kI, kJ, cG, cH, cI, cJ, kK, kL int64
	var kM, kN, cK, cL, cM, cN, cO, cP, cQ, N, cR, cS, kO, kP, kQ, kR int64
	var kS, cT, cU, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, k7, e, k8, cV, cW, cX, k9, la, lb, lc, ld, le, cY, cZ, lf int64
	var lg, lh, li, c0, c1, lj, lk, ll, lm, ln, lo, c2, c3, lp, lq, lr int64
	var ls, lt, lu, lv, lw, ak, al, c4, c5, c6, c7, lx, ly, lz, lA, lB int64
	var lC, lD, lE, lF, lG, lH, c8, lI, lJ, lK, c9, lL, lM, lN, da, db int64
	var lO, lP, am, an, ao, ap, dc, dd, lQ, lR, lS, lT, O, de, lU, lV int64
	var lW, lX, df, dg, aq, lY, lZ, l5, l6, l7, l8, l9, dh, di, ma, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, dj, mk, ml, mm, mn, mo, dk, mp int64
	var ar, mq, mr, ms, mt, mu, dl, mv, as, mw, mx, my, mz, mA, at, mB int64
	var mC, mD, mE, mF, au, mG, mH, mI, mJ, mK, av, mL, mM, mN, mO, mP int64
	var dm, mQ, dn, mR, mS, mT, mU, aw, mV, mW, mX, mY, mZ, ax, m0, m1 int64
	var m2, m3, m4, ay, az, aA, aB, do, dp, m5, m6, m7, m8, dq, dr, m9 int64
	var na, nb, nc, aC, aD, aE, aF, ds, dt, nd, ne, nf, ng, nh, ni, aG int64
	var aH, aI, aJ, du, dv, nj, nk, nl, nm, nn, no, aK, aL, aM, aN, dw int64
	var dx, np, nq, nr, ns, dy, dz, nt, nu, dA, dB, nv, nw, dC, dD, aO int64
	var nx, ny, nz, nA, nB, aP, aQ, dE, dF, nC, nD, nE, nF, dG, nG, nH int64
	var dH, dI, aR, dJ, nI, aS, dK, nJ, dL, dM, dN, dO, dP, dQ, dR, dS float64
	var dT, dU, dV, dW, dX, dY, dZ, d0, w, nK, d1, d2, d3, d4, d5, d6 float64
	var d7, d8, f, d9, ea, eb, g, nL, h, ec, o, ed, ee, ef, eg, eh float64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex float64
	var ey, ez, eA, eB, eC, nM, eD float64
	eE = m.G0
	b = eE - 5680
	m.G0 = b
	if 33030144 <= uint32(b+3616) {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eF-(b+3616)) < 131073 {
		goto H
	}
	Fn1427(m, b+3616)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
H:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = io
	Fn3806(m, b+3600, b+2864, 180120, 1361456)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iq
	Fn3806(m, b+3584, b+2848, 103144, 1361528)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(bx+-1) {
		goto an
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	dI = float64(0)
	i = base.F64_gt(dH, dI) | base.F64_lt(dH, dI) ^ 1
I:
	it = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iu
	Fn3806(m, b+5664, b+2816, 85088, 1361600)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aa
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iv
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 37
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = q + l1
	aR = *(*float64)(unsafe.Add(a, uint32(aT)+616))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aR
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if aa != 1 {
		goto ao
	}
	if x != 1 {
		goto f
	}
	if base.F64_ne(dJ, aR) != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 2
	aS = base.F64_convert_i32_u(i ^ 1)
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = aS
	dK = float64(0)
	if base.F64_gt(aS, dK)|base.F64_lt(aS, dK) != 0 {
		goto ap
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iD
	Fn3806(m, b+3552, b+2752, 121184, 1361744)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if base.B2i32(bz == 0) == 0 {
		goto aq
	}
	dL = float64(1)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = dL
ap:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ab
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iE
	if 1 < uint64(ab+-1) {
		goto as
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	dN = float64(0)
	if base.F64_gt(dM, dN)|base.F64_lt(dM, dN) != 1 {
		goto k
	}
J:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = af
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = i2
	if 1 < uint64(af+-1) {
		goto at
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) != 1 {
		goto l
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 5680
	return
a:
	return
an:
	if base.B2i32(bx == 0) != 0 {
		i = 1
		goto I
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = is
	eJ = Fn3680(m, b+2832)
	a = m.M
	i = base.B2i32(eJ == 0)
	goto I
L:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r|128 != 195 {
		goto b
	}
	w = base.F64_convert_i32_u(i)
	nK = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = q + base.I32_trunc_sat_f64_u(nK)
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch e0 + -4 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	default:
	case 4:
		goto ax
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
f:
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iB
	Fn3806(m, b+3568, b+2768, 121184, 1361672)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if by == 0 {
		goto L
	}
	if by != 7 {
		goto g
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(nI) == 0 {
		goto L
	}
	goto g
ao:
	aU = base.I32_wrap_i64(aa)
	if aU&-129 != 67 {
		goto ay
	}
	if x&127 == 67 {
		goto az
	}
ay:
	if aU != x {
		goto f
	}
	if base.I32_trunc_sat_f64_u(dJ) != base.I32_trunc_sat_f64_u(aR) {
		goto f
	}
	goto g
az:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iz
	eL = Fn3787(m, b+2800, b+2784)
	a = m.M
	if eL != 0 {
		goto g
	}
	goto f
aq:
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	dL = base.F64_convert_i32_u(base.B2i32(bz == 7) & base.B2i32(base.I32_trunc_sat_f64_u(nJ) == 0))
	goto ar
k:
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iI
	aV = Fn3786(m, b+2720, 149856, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 2
	if aV != 0 {
		goto aA
	}
	dO = float64(1)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = dO
	if aV != 0 {
		goto aC
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iK
	eP = Fn3786(m, b+2704, 121968, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 2
	if eP != 0 {
		goto aD
	}
	dP = float64(1)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = dP
aC:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ac
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = iL
	if 1 < uint64(ac+-1) {
		goto aF
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto M
	}
m:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ad
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iQ
	if 1 < uint64(ad+-1) {
		goto aG
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto N
	}
n:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ae
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iV
	if 1 < uint64(ae+-1) {
		goto aH
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) == 1 {
		goto O
	}
o:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = i1
	goto J
as:
	if ab == 0 {
		goto k
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iG
	eO = Fn3680(m, b+2736)
	a = m.M
	if eO != 0 {
		goto J
	}
	goto k
aA:
	dO = float64(0)
	goto aB
aD:
	dP = float64(0)
	goto aE
M:
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iP
	eR = Fn3786(m, b+2672, 99032, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 2
	if eR != 0 {
		goto aI
	}
	dS = float64(1)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = dS
	goto m
aF:
	if ac == 0 {
		goto m
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iN
	eQ = Fn3680(m, b+2688)
	a = m.M
	if eQ == 0 {
		goto m
	}
	goto M
aI:
	dS = float64(0)
	goto aJ
N:
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iU
	eT = Fn3786(m, b+2640, 149848, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 2
	if eT != 0 {
		goto aK
	}
	dV = float64(1)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = dV
	goto n
aG:
	if ad == 0 {
		goto n
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iS
	eS = Fn3680(m, b+2656)
	a = m.M
	if eS == 0 {
		goto n
	}
	goto N
aK:
	dV = float64(0)
	goto aL
O:
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iZ
	eV = Fn3786(m, b+2608, 99048, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 2
	if eV != 0 {
		goto aM
	}
	dY = float64(1)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = dY
	goto o
aH:
	if ae == 0 {
		goto o
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iX
	eU = Fn3680(m, b+2624)
	a = m.M
	if eU == 0 {
		goto o
	}
	goto O
aM:
	dY = float64(0)
	goto aN
l:
	i5 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i6
	Fn3806(m, b+3520, b+2576, 84560, 1361816)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bA
	Fn3806(m, b+3488, b+2560, 84576, 1361888)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bC
	bD = 4685429438668603392
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bD
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = je
	Fn3633(m, b+3536, b+2544, b+2528, b+2512, b+2496, b+2480)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto K
at:
	if af == 0 {
		goto l
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = i4
	eW = Fn3680(m, b+2592)
	a = m.M
	if eW != 0 {
		goto K
	}
	goto l
p:
	nr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ns
	Fn3806(m, b+5664, b+176, 121632, 1363904)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dy
	ie = Fn3786(m, b+160, 162120, 10)
	a = m.M
	if ie == 0 {
		goto aO
	}
	nt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nu
	Fn3806(m, b+5664, b+144, 99472, 1363976)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dB
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(l2))) = dB
	nv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nw
	Fn3806(m, b+5664, b+128, 120784, 1364048)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dD
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(l3))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 2
	ii = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = ii & -129
	if G != 67 {
		goto aP
	}
	ey = float64(0)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = ey
	if G == 67 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = w
aR:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aO
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = nx
	if 1 < uint64(aO+-1) {
		goto aS
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	eA = float64(0)
	if base.F64_gt(ez, eA)|base.F64_lt(ez, eA) == 1 {
		goto P
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 2
	eB = float64(1)
	if G == 67 {
		goto aT
	}
	eC = float64(0)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = eC
	if G != 67 {
		goto aV
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dG == 0 {
		eD = eB
		goto aW
	}
	nM = *(*float64)(unsafe.Add(a, uint32(l3)))
	eD = base.F64_convert_i32_u(base.B2i32(dG == 7) & base.B2i32(base.I32_trunc_sat_f64_u(nM) == 0))
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = eD
aV:
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nH
	goto d
r:
	nn = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = nn
	no = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = no
	Fn3806(m, b+5664, b+1792, 84560, 1365200)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aK
	Fn3806(m, b+5664, b+1776, 84576, 1365272)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aM
	dw = 4685515200575569920
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aM
	np = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = nq
	Fn2464(m, b+5664, b+1760, b+1744, b+1728)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto b
s:
	nh = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = nh
	ni = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ni
	Fn3806(m, b+5664, b+1872, 84560, 1365056)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aG
	Fn3806(m, b+5664, b+1856, 84576, 1365128)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aI
	du = 4685507229116268544
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = du
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aI
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nk
	Fn2464(m, b+5664, b+1840, b+1824, b+1808)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = nm
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = w
	if i == 0 {
		goto b
	}
	nb = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = nb
	nc = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = nc
	Fn3806(m, b+5664, b+2400, 84560, 1365344)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aC
	Fn3806(m, b+5664, b+2384, 84576, 1365416)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aF
	ds = 4685520698133708800
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aE
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ds
	nf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ng
	Fn2469(m, b+5664, b+2368, b+2352, b+2336, b+2320)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto b
aX:
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dq
	dr = 4684389300668727296
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dr
	m9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dq
	h3 = Fn3787(m, b+2432, b+2416)
	a = m.M
	if h3 == 0 {
		goto b
	}
	goto Q
h:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ar
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mq
	if 1 < uint64(ar+-1) {
		goto aY
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) == 1 {
		goto R
	}
t:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = as
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(l2))) = mw
	if 1 < uint64(as+-1) {
		goto aZ
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto S
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = w
	if i == 0 {
		goto b
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if 1 < uint64(dn+-1) {
		goto a0
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto T
	}
	goto r
U:
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = mj
	Fn3806(m, b+5664, b+2240, 120280, 1364336)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mk
	bv = base.I32_wrap_i64(dj)
	if bv != 33 {
		goto a1
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mm
	Fn1896(m, b+2944, b+2224)
	a = m.M
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mo
	hK = Fn3786(m, b+2208, 26696, 8)
	a = m.M
	bw = base.B2i32(hK == 0)
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(bw)
	dk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dk
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = mp
	goto h
a3:
	if H == 0 {
		goto h
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = mh
	hI = Fn3680(m, b+2256)
	a = m.M
	if hI == 0 {
		goto h
	}
	goto U
a4:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bX
	bY = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bY
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bX
	fm = Fn3787(m, b+1504, b+1488)
	a = m.M
	if fm == 0 {
		goto b
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jG
	Fn3806(m, b+5664, b+1472, 121632, 1362320)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bZ
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jH
	if bZ&4294967167 != 67 {
		goto e
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jJ
	Fn3806(m, b+5664, b+1456, 121080, 1362392)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b0
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = jK
	if b0&4294967167 != 67 {
		goto e
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jM
	Fn3806(m, b+5664, b+1440, 121080, 1362464)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b1
	a0 = 0
	fq = Fn3786(m, b+1424, a0, a0)
	a = m.M
	if fq != 0 {
		goto e
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jO
	Fn3806(m, b+5664, b+1408, 181032, 1362536)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ai
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = jP
	if 1 < uint64(ai+-1) {
		goto a5
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) != 1 {
		goto u
	}
e:
	jX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jY
	Fn3806(m, b+5664, b+1344, 121632, 1362680)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b3
	fw = Fn3786(m, b+1328, 162120, 10)
	a = m.M
	if fw == 0 {
		goto v
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j0
	Fn3806(m, b+5664, b+1312, 99472, 1362752)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = b5
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = j1
	if b5&4294967167 != 67 {
		goto v
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j3
	Fn3806(m, b+5664, b+1296, 121080, 1362824)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = b7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l2))) = b7
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j5
	Fn3806(m, b+5664, b+1280, 181048, 1362896)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = b8
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j7
	Fn3806(m, b+5664, b+1264, 120784, 1362968)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ca
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[10]))))
	Q = a1 * 12
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	if uint32(fB) <= uint32(y) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11]))) = y + a2
	fC = *(*int32)(unsafe.Add(a, _consts[13]))
	fD = 72
	*(*uint8)(unsafe.Add(a, uint32(fC+int32(uint32(y)>>4)))) = uint8(fD)
	s = y
a7:
	fF = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = a3 + s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	a4 = s + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(s)
	p = q + s
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	j8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j9
	Fn3806(m, b+5664, b+1248, 181032, 1363040)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = I
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = I
	if 1 < uint64(I+-1) {
		goto a8
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) == 1 {
		goto V
	}
i:
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	K = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if K&-129 != 67 {
		goto W
	}
	j = base.I32_trunc_sat_f64_u(d9)
	fT = *(*int32)(unsafe.Add(a, _consts[59]))
	if fT != j {
		goto a9
	}
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = fU
a9:
	fV = *(*int32)(unsafe.Add(a, _consts[61]))
	if fV != j {
		goto ba
	}
	fW = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = fW
ba:
	fX = *(*int32)(unsafe.Add(a, _consts[63]))
	if fX != j {
		goto bb
	}
	fY = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = fY
bb:
	fZ = *(*int32)(unsafe.Add(a, _consts[65]))
	if fZ != j {
		goto bc
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = f0
bc:
	f1 = *(*int32)(unsafe.Add(a, _consts[67]))
	if f1 != j {
		goto bd
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = f2
bd:
	f3 = *(*int32)(unsafe.Add(a, _consts[69]))
	if f3 != j {
		goto be
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = f4
be:
	f5 = *(*int32)(unsafe.Add(a, _consts[71]))
	if f5 != j {
		goto bf
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = f6
bf:
	f7 = *(*int32)(unsafe.Add(a, _consts[73]))
	if f7 != j {
		goto W
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = f8
W:
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = K
	if 1 < uint64(K+-1) {
		goto bg
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) == 1 {
		goto X
	}
j:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if cD != 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = 0
w:
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cT
	cU = 4685462973773250560
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cU
	kT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cT
	Fn1140(m, b+3472, b+816, b+800)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 195
	gy = *(*int32)(unsafe.Add(a, uint32(p)))
	if gy == 1 {
		goto bi
	}
	ec = float64(181136)
bj:
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = ec
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if kV&4294967167 != 67 {
		goto bk
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kZ
	Fn3780(m, b+5664, b+752, b+736)
	a = m.M
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = k1
bl:
	e = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = k8
	cV = e & -129
	o = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	gA = *(*int32)(unsafe.Add(a, uint32(p)))
	if gA != 1 {
		goto bm
	}
	if cV != 67 {
		goto Y
	}
	k = base.I32_trunc_sat_f64_u(o)
	gB = *(*int32)(unsafe.Add(a, _consts[59]))
	if gB != k {
		goto bn
	}
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = gC
bn:
	gD = *(*int32)(unsafe.Add(a, _consts[61]))
	if gD != k {
		goto bo
	}
	gE = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = gE
bo:
	gF = *(*int32)(unsafe.Add(a, _consts[63]))
	if gF != k {
		goto bp
	}
	gG = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = gG
bp:
	gH = *(*int32)(unsafe.Add(a, _consts[65]))
	if gH != k {
		goto bq
	}
	gI = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = gI
bq:
	gJ = *(*int32)(unsafe.Add(a, _consts[67]))
	if gJ != k {
		goto br
	}
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = gK
br:
	gL = *(*int32)(unsafe.Add(a, _consts[69]))
	if gL != k {
		goto bs
	}
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = gM
bs:
	gN = *(*int32)(unsafe.Add(a, _consts[71]))
	if gN != k {
		goto bt
	}
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = gO
bt:
	gP = *(*int32)(unsafe.Add(a, _consts[73]))
	if gP != k {
		goto Y
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = gQ
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = e
	X = base.I32_wrap_i64(e)
	if X < 6 {
		goto x
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(o) == 0)&base.B2i32(X == 7) != 0 {
		goto x
	}
	if X|128 == 195 {
		goto x
	}
	cW = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cX
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cX
	Fn1765(m, b+5664, b+656, b+640)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lc
bu:
	cY = 4685464348162785280
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cY
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cZ
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lg
	Fn1710(m, b+5664, b+624, b+608)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = li
bv:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(bu)
	if bu == 0 {
		goto v
	}
	lv = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lv
	lw = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lw
	Fn3806(m, b+5664, b+592, 84560, 1363112)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ak
	Fn3806(m, b+5664, b+576, 84576, 1363184)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c4
	if e&-129 != 67 {
		goto Z
	}
	n = base.I32_trunc_sat_f64_u(o)
	hd = *(*int32)(unsafe.Add(a, _consts[59]))
	if hd != n {
		goto bw
	}
	he = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = he
bw:
	hf = *(*int32)(unsafe.Add(a, _consts[61]))
	if hf != n {
		goto bx
	}
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = hg
bx:
	hh = *(*int32)(unsafe.Add(a, _consts[63]))
	if hh != n {
		goto by
	}
	hi = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = hi
by:
	hj = *(*int32)(unsafe.Add(a, _consts[65]))
	if hj != n {
		goto bz
	}
	hk = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = hk
bz:
	hl = *(*int32)(unsafe.Add(a, _consts[67]))
	if hl != n {
		goto bA
	}
	hm = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = hm
bA:
	hn = *(*int32)(unsafe.Add(a, _consts[69]))
	if hn != n {
		goto bB
	}
	ho = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = ho
bB:
	hp = *(*int32)(unsafe.Add(a, _consts[71]))
	if hp != n {
		goto bC
	}
	hq = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = hq
bC:
	hr = *(*int32)(unsafe.Add(a, _consts[73]))
	if hr != n {
		goto Z
	}
	hs = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = hs
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = o
	c6 = 4685464897918599168
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c6
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c6
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	Fn2507(m, b+5664, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = w
	if i == 0 {
		goto b
	}
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lH
	Fn3806(m, b+5664, b+464, 121632, 1363256)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c8
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lI
	if c8&4294967167 != 67 {
		goto aa
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lK
	Fn3806(m, b+5664, b+448, 121080, 1363328)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c9
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lL
	if c9&4294967167 != 67 {
		goto aa
	}
	lM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lN
	Fn3806(m, b+5664, b+432, 121080, 1363400)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = da
	Z = 0
	hx = Fn3786(m, b+416, Z, Z)
	a = m.M
	if hx == Z {
		goto bD
	}
aa:
	lO = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lO
	lP = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lP
	Fn3806(m, b+5664, b+400, 84560, 1363472)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	Fn3806(m, b+5664, b+384, 84576, 1363544)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ao
	dc = 4685480840837201920
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lR
	Fn2464(m, b+5664, b+368, b+352, b+336)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto b
bE:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bN
	bO = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bO
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bN
	fe = Fn3787(m, b+1712, b+1696)
	a = m.M
	if fe == 0 {
		goto b
	}
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = js
	Fn3806(m, b+5664, b+1680, 99472, 1361960)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bP
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jt
	if bP&4294967167 != 67 {
		goto ab
	}
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jv
	Fn3806(m, b+5664, b+1664, 121080, 1362032)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bQ
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = jw
	if bQ&4294967167 != 67 {
		goto ab
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jy
	Fn3806(m, b+5664, b+1648, 121080, 1362104)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bR
	P = 0
	fi = Fn3786(m, b+1632, P, P)
	a = m.M
	if fi == P {
		goto bF
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = w
	if i == 0 {
		goto b
	}
	jz = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jz
	jA = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jA
	Fn3806(m, b+5664, b+1616, 84560, 1362176)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ag
	Fn3806(m, b+3536, b+1600, 84576, 1362248)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bT = 4685440708662788096
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bV
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jC
	Fn2464(m, b+5664, b+1584, b+1568, b+1552)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
bG:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bL
	bM = 4684389025790820352
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bM
	jn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jo
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	fd = Fn3787(m, b+16, b)
	a = m.M
	if fd == 0 {
		goto b
	}
	goto ac
ax:
	if r != 195 {
		goto bH
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aZ = fa
bI:
	switch aZ&65535 + -110 {
	case 0:
		goto aX
	default:
		goto b
	case 6:
		goto bJ
	}
aw:
	if r != 195 {
		goto bK
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aY = e6
bL:
	if aY != 115 {
		goto b
	}
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bG
	bH = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bH
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bG
	e8 = Fn3787(m, b+2304, b+2288)
	a = m.M
	if e8 == 0 {
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jk
	Fn3806(m, b+5664, b+2272, 120280, 1364264)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = H
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = H
	if 1 < uint64(H+-1) {
		goto a3
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) == 1 {
		goto U
	}
	goto h
av:
	if r != 195 {
		goto bM
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aX = e3
bN:
	switch aX&65535 + -115 {
	case 0:
		goto bE
	case 1:
		goto bO
	default:
		goto b
	}
au:
	if r != 195 {
		goto bP
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aW = e1
bQ:
	switch aW&65535 + -108 {
	case 0:
		goto a4
	case 1:
		goto bG
	default:
		goto b
	}
bP:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aW = e2
	goto bQ
bM:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aX = e4
	goto bN
bO:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bE
	bF = 4683117990349111296
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bF
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bE
	e5 = Fn3787(m, b+1536, b+1520)
	a = m.M
	if e5 != 0 {
		goto ac
	}
	goto b
bK:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aY = e7
	goto bL
bH:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aZ = fb
	goto bI
bJ:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bJ
	bK = 4684386002133843968
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bK
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bJ
	fc = Fn3787(m, b+2464, b+2448)
	a = m.M
	if fc != 0 {
		goto Q
	}
	goto b
bF:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
u:
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jT
	Fn3806(m, b+5664, b+1376, 181048, 1362608)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aj
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = jU
	if 1 < uint64(aj+-1) {
		goto bR
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) == 1 {
		goto e
	}
	goto p
a5:
	if ai == 0 {
		goto u
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jR
	fs = Fn3680(m, b+1392)
	a = m.M
	if fs != 0 {
		goto e
	}
	goto u
bR:
	if aj == 0 {
		goto p
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jW
	fu = Fn3680(m, b+1360)
	a = m.M
	if fu == 0 {
		goto p
	}
	goto e
a6:
	fE = Fn3696(m, a2, 72)
	a = m.M
	s = fE
	goto a7
V:
	fI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if fI == 0 {
		goto bS
	}
	cd = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ce
	kc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ce
	Fn1777(m, b+3504, b+1216, b+1200, -378767545)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cf
	cg = 4685461324505808896
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cg
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ki
	Fn2464(m, b+3536, b+1184, b+1168, b+1152)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto i
a8:
	if I == 0 {
		goto i
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kb
	fH = Fn3680(m, b+1232)
	a = m.M
	if fH == 0 {
		goto i
	}
	goto V
bS:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	a6 = 72
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[10]))))
	R = a5 * 12
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	if uint32(fL) <= uint32(A) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11]))) = A + a7
	fM = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(fM+int32(uint32(A)>>4)))) = uint8(a6)
	t = A
bU:
	B = q + t
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	ch = 4685461324505808896
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ch
	a8 = b + 1136
	f = *(*float64)(unsafe.Add(a, uint32(a8)))
	cj = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	ck = cj + -1
	if 3 < uint64(ck) {
		goto y
	}
	switch base.I32_wrap_i64(ck) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto bV
	}
	cl = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cl) {
		goto bW
	}
	cm = cl
bX:
	J = cm
ad:
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = fR + t
	*(*int32)(unsafe.Add(a, uint32(bc))) = 1
	if J == 0 {
		goto bY
	}
	co = J
bZ:
	*(*int64)(unsafe.Add(a, uint32(bc+fQ)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(t)
	kk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kl = *(*int64)(unsafe.Add(a, uint32(l4)))
	km = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kk
	Fn1774(m, b+5664, b+1120, b+1104)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ko
	goto i
bT:
	fN = Fn3696(m, a7, a6)
	a = m.M
	t = fN
	goto bU
y:
	J = cj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto ad
bV:
	if base.F64_ge(f, float64(0)) == 0 {
		goto b0
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto y
	}
b0:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto ae
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto ae
	}
	bb = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
b1:
	J = base.I64_extend_i32_u(bb) | -2212217395085312
	goto ad
bW:
	cm = 9221120237041090560
	goto bX
ae:
	fO = 0
	a9 = Fn3674(m, fO, 4)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, _consts[1]))
	S = a9 + fP
	cn = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(f, float64(0))
	if uint64(cn) < 4294967296 {
		goto b2
	}
	ba = 2
b3:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ba
	bb = a9
	goto b1
b2:
	ba = 1
	goto b3
bY:
	co = -2243003720663040
	goto bZ
X:
	ga = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ga == 0 {
		goto b4
	}
	cq = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cr
	kr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cr
	Fn1777(m, b+3520, b+1072, b+1056, -378767545)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cs
	ct = 4685461874261622784
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ct
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ky = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kx
	Fn2464(m, b+5664, b+1040, b+1024, b+1008)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kA
	goto j
bg:
	if K == 0 {
		goto j
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kq
	f9 = Fn3680(m, b+1088)
	a = m.M
	if f9 == 0 {
		goto j
	}
	goto X
b4:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	be = 72
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[10]))))
	T = bd * 12
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	gd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	if uint32(gd) <= uint32(C) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11]))) = C + bf
	ge = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(ge+int32(uint32(C)>>4)))) = uint8(be)
	u = C
b6:
	D = q + u
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	cu = 4685461874261622784
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cu
	bg = b + 992
	g = *(*float64)(unsafe.Add(a, uint32(bg)))
	cw = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto z
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto b7
	}
	cy = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cy) {
		goto b8
	}
	cz = cy
b9:
	L = cz
af:
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = gj + u
	*(*int32)(unsafe.Add(a, uint32(bk))) = 1
	if L == 0 {
		goto ca
	}
	cB = L
cb:
	*(*int64)(unsafe.Add(a, uint32(bk+gi)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(u)
	kB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kC = *(*int64)(unsafe.Add(a, uint32(l4)))
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kB
	Fn1774(m, b+5664, b+976, b+960)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kF
	goto j
b5:
	gf = Fn3696(m, bf, be)
	a = m.M
	u = gf
	goto b6
z:
	L = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto af
b7:
	if base.F64_ge(g, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto z
	}
cc:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto ag
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto ag
	}
	bj = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
cd:
	L = base.I64_extend_i32_u(bj) | -2212217395085312
	goto af
b8:
	cz = 9221120237041090560
	goto b9
ag:
	gg = 0
	bh = Fn3674(m, gg, 4)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bh + gh
	cA = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(g, float64(0))
	if uint64(cA) < 4294967296 {
		goto ce
	}
	bi = 2
cf:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bi
	bj = bh
	goto cd
ce:
	bi = 1
	goto cf
ca:
	cB = -2243003720663040
	goto cb
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 2
	nL = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	bl = base.B2i32(cD != 7) | base.B2i32(base.I32_trunc_sat_f64_u(nL) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(bl)
	if bl != 1 {
		goto w
	}
	gl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gl == 0 {
		goto cg
	}
	kG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = kH
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cE
	cF = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cF
	kI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kI
	Fn1777(m, b+5664, b+944, b+928, -378767545)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cI
	cJ = 4685462424017436672
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cG
	kK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kK
	Fn2464(m, b+5664, b+912, b+896, b+880)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kN
	goto w
cg:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bn = 72
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[10]))))
	V = bm * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	gp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	if uint32(gp) <= uint32(E) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11]))) = E + bo
	gq = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(E)>>4)))) = uint8(bn)
	v = E
ci:
	F = q + v
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cK = 4685462424017436672
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	bp = b + 864
	h = *(*float64)(unsafe.Add(a, uint32(bp)))
	cM = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	cN = cM + -1
	if 3 < uint64(cN) {
		goto A
	}
	switch base.I32_wrap_i64(cN) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto cj
	}
	cO = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cO) {
		goto ck
	}
	cP = cO
cl:
	N = cP
ah:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = gv + v
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	if N == 0 {
		goto cm
	}
	cR = N
cn:
	*(*int64)(unsafe.Add(a, uint32(bt+gu)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(v)
	kO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kP = *(*int64)(unsafe.Add(a, uint32(l4)))
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kO
	Fn1774(m, b+5664, b+848, b+832)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kS
	goto w
ch:
	gr = Fn3696(m, bo, bn)
	a = m.M
	v = gr
	goto ci
A:
	N = cM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto ah
cj:
	if base.F64_ge(h, float64(0)) == 0 {
		goto co
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto A
	}
co:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	bs = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
cp:
	N = base.I64_extend_i32_u(bs) | -2212217395085312
	goto ah
ck:
	cP = 9221120237041090560
	goto cl
ai:
	gs = 0
	bq = Fn3674(m, gs, 4)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	W = bq + gt
	cQ = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(h, float64(0))
	if uint64(cQ) < 4294967296 {
		goto cq
	}
	br = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = br
	bs = bq
	goto cp
cq:
	br = 1
	goto cr
cm:
	cR = -2243003720663040
	goto cn
bi:
	ec = float64(181120)
	goto bj
bk:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k5
	Fn1593(m, b+5664, b+784, b+768)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = k7
	goto bl
bm:
	if cV != 67 {
		goto aj
	}
	l = base.I32_trunc_sat_f64_u(o)
	gT = *(*int32)(unsafe.Add(a, _consts[59]))
	if gT != l {
		goto cs
	}
	gU = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = gU
cs:
	gV = *(*int32)(unsafe.Add(a, _consts[61]))
	if gV != l {
		goto ct
	}
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = gW
ct:
	gX = *(*int32)(unsafe.Add(a, _consts[63]))
	if gX != l {
		goto cu
	}
	gY = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = gY
cu:
	gZ = *(*int32)(unsafe.Add(a, _consts[65]))
	if gZ != l {
		goto cv
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = g0
cv:
	g1 = *(*int32)(unsafe.Add(a, _consts[67]))
	if g1 != l {
		goto cw
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = g2
cw:
	g3 = *(*int32)(unsafe.Add(a, _consts[69]))
	if g3 != l {
		goto cx
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = g4
cx:
	g5 = *(*int32)(unsafe.Add(a, _consts[71]))
	if g5 != l {
		goto cy
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = g6
cy:
	g7 = *(*int32)(unsafe.Add(a, _consts[73]))
	if g7 != l {
		goto aj
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = g8
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = e
	Y = base.I32_wrap_i64(e)
	if Y < 6 {
		goto B
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(o) == 0)&base.B2i32(Y == 7) != 0 {
		goto B
	}
	if Y|128 == 195 {
		goto B
	}
	c0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c1
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c1
	Fn1765(m, b+5664, b+720, b+704)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lm
cz:
	c2 = 4685464623040692224
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c3
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lq
	Fn1710(m, b+5664, b+688, b+672)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ls
	goto bv
x:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = le
	goto bu
B:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lo
	goto cz
bD:
	lS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lT
	Fn3806(m, b+5664, b+320, 181048, 1363616)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = O
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = O
	if 1 < uint64(O+-1) {
		goto cA
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) != 1 {
		goto C
	}
ak:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aq
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lY
	if 1 < uint64(aq+-1) {
		goto cB
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) == 1 {
		goto al
	}
	goto b
C:
	lW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lX
	Fn3806(m, b+5664, b+288, 181032, 1363688)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = df
	goto ak
cA:
	if O == 0 {
		goto C
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lV
	hC = Fn3680(m, b+304)
	a = m.M
	if hC != 0 {
		goto ak
	}
	goto C
al:
	l6 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l6
	l7 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l7
	Fn3806(m, b+3488, b+256, 84560, 1363760)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l9
	Fn3806(m, b+3440, b+240, 84576, 1363832)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dh = 4685487163029061632
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dh
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = di
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = md
	Fn2464(m, b+5664, b+224, b+208, b+192)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mf
	goto b
cB:
	if aq == 0 {
		goto b
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l5
	hE = Fn3680(m, b+272)
	a = m.M
	if hE == 0 {
		goto b
	}
	goto al
a1:
	bw = base.B2i32(bv != 6)
	goto a2
R:
	mt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mu
	Fn3806(m, b+5664, b+2176, 120280, 1364408)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dl
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 2
	if base.I32_wrap_i64(dl) != 5 {
		goto cC
	}
	ej = float64(0)
cD:
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = ej
	goto t
aY:
	if ar == 0 {
		goto t
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ms
	hL = Fn3680(m, b+2192)
	a = m.M
	if hL == 0 {
		goto t
	}
	goto R
cC:
	ej = float64(1)
	goto cD
cE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
S:
	mz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mA
	Fn3806(m, b+5664, b+2144, 181032, 1364480)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = at
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mB
	if 1 < uint64(at+-1) {
		goto cF
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) != 1 {
		goto D
	}
	goto c
aZ:
	if as == 0 {
		goto c
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = my
	hN = Fn3680(m, b+2160)
	a = m.M
	if hN == 0 {
		goto c
	}
	goto S
D:
	mE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = mF
	Fn3806(m, b+5664, b+2112, 181048, 1364552)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = au
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mG
	if 1 < uint64(au+-1) {
		goto cG
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		goto E
	}
	goto c
cF:
	if at == 0 {
		goto D
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = mD
	hP = Fn3680(m, b+2128)
	a = m.M
	if hP != 0 {
		goto c
	}
	goto D
E:
	mJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mK
	Fn3806(m, b+5664, b+2080, 121856, 1364624)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = av
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mL
	if 1 < uint64(av+-1) {
		goto cH
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) == 1 {
		goto am
	}
	goto c
cG:
	if au == 0 {
		goto E
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mI
	hR = Fn3680(m, b+2096)
	a = m.M
	if hR != 0 {
		goto c
	}
	goto E
am:
	mO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = mP
	Fn3806(m, b+5664, b+2048, 121856, 1364696)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dm
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mQ
	if dm&4294967167 == 67 {
		goto cE
	}
	goto c
cH:
	if av == 0 {
		goto c
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = mN
	hT = Fn3680(m, b+2064)
	a = m.M
	if hT == 0 {
		goto c
	}
	goto am
T:
	mT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = mU
	Fn3806(m, b+5664, b+2016, 181032, 1364768)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aw
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mV
	if 1 < uint64(aw+-1) {
		goto cI
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) != 1 {
		goto F
	}
G:
	m3 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = m3
	m4 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = m4
	Fn3806(m, b+5664, b+1952, 84560, 1364912)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ay
	Fn3806(m, b+5664, b+1936, 84576, 1364984)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aA
	do = 4685500357168594944
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aA
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = m6
	Fn2464(m, b+5664, b+1920, b+1904, b+1888)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = m8
	goto b
a0:
	if dn == 0 {
		goto r
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = mS
	hV = Fn3680(m, b+2032)
	a = m.M
	if hV == 0 {
		goto r
	}
	goto T
F:
	mY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mZ
	Fn3806(m, b+5664, b+1984, 181048, 1364840)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ax
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = m0
	if 1 < uint64(ax+-1) {
		goto cJ
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto G
	}
	goto s
cI:
	if aw == 0 {
		goto F
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mX
	hX = Fn3680(m, b+2000)
	a = m.M
	if hX != 0 {
		goto G
	}
	goto F
cJ:
	if ax == 0 {
		goto s
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = m2
	hZ = Fn3680(m, b+1968)
	a = m.M
	if hZ == 0 {
		goto s
	}
	goto G
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
aP:
	ey = float64(1)
	goto aQ
P:
	nA = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nA
	nB = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nB
	Fn3806(m, b+5664, b+96, 84560, 1364120)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn3806(m, b+3488, b+80, 84576, 1364192)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	dE = 4685494034976735232
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nF
	Fn2464(m, b+5664, b+64, b+48, b+32)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto q
aS:
	if aO == 0 {
		goto q
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nz
	ij = Fn3680(m, b+112)
	a = m.M
	if ij == 0 {
		goto q
	}
	goto P
aT:
	eC = eB
	goto aU
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, cw, b, a4, w, i, j, k, aw, K, S, ag, ax, a5, T, cx int32
	var r, a6, a7, ay, ah, cy, cz, cA, cB, q, cC, a8, ai, a9, ba, y int32
	var bb, bc, az, aj, cD, cE, cF, cG, ak, cH, bd, al, be, A, bf, L int32
	var aA, aB, cI, cJ, cK, bg, aC, aD, cL, cM, cN, bh, U, cO, bi, bj int32
	var cP, cQ, bk, aE, aF, V, bl, cR, cS, bm, cT, bn, cU, bo, bp, c int32
	var W, d, f, g, e, bq, h, cV, cW, X, br, bs, cX, bt, bu, aG int32
	var am, cY, cZ, c0, c1, Y, c2, bv, an, bw, ao, bx, c3, c4, c5, aH int32
	var by, c6, aI, aJ, ap, aK, l, n, aL, Z, bz, t, aM, o, N, c7 int32
	var c8, c9, bA, da, db, dc, dd, de, df, dg, aN, aq, O, dh, di, dj int32
	var bB, dk, dl, dm, dn, z, aO, aa, ar, do, dp, bC, bD, P, Q, ab int32
	var bE, aP, dq, dr, ds, aQ, dt, du, dv, dw, bF, dx, dy, bG, dz, aR int32
	var dA, dB, bH, u, bI, dC, dD, aS, aT, aU, as, x, bJ, dE, dF, bK int32
	var dG, dH, dI, dJ, bL, dK, dL, dM, s, bM, aV, dN, dO, dP, dQ, dR int32
	var at, dS, bN, bO, ac, ad, ae, dT, dU, dV, bP, bQ, bR, aW, dW, dX int32
	var dY, dZ, bS, d0, bT, bU, aX, bV, bW, d1, aY, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb int32
	var p, ec, ed, bX, bY, ee, ef, bZ, eg, eh, ei, B, C, b0, ej, ek int64
	var b1, el, em, b2, b3, en, eo, R, b4, b5, ep, eq, b6, b7, er, es int64
	var et, eu, ev, ew, ex, D, b8, ey, ez, eA, b9, eB, eC, eD, eE, eF int64
	var eG, eH, eI, ca, cb, eJ, eK, aZ, eL, eM, eN, E, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var cc, e8, e9, fa, fb, cd, ce, fc, fd, fe, ff, cf, fg, fh, fi, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, F int64
	var cg, fz, fA, au, fB, fC, fD, fE, fF, fG, ch, ci, fH, fI, fJ, fK int64
	var fL, fM, cj, fN, fO, fP, G, fQ, fR, H, ck, cl, fS, fT, fU, cm int64
	var I, cn, fV, fW, fX, fY, co, fZ, f0, a0, a1, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, cp, J, cq, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, av, gq, cr, cs, af, a2, ct float64
	var gr, gs, gt, cu, cv, gu, a3 float64
	_, _, _, _, _, _, _, _ = cO, cQ, cR, dr, dA, dL, dQ, dU
	v = 0
	cw = m.G0
	b = cw - 1456
	m.G0 = b
	a4 = -1
	w = v
	i = v
	j = v
	k = v
	aw = v
	K = v
	S = v
	ag = v
	ax = v
	a5 = v
J:
	if a4 != 1 {
		goto K
	}
	c = w
	W = aw
	d = K
	f = S
	g = ag
	e = ax
	bq = a5
L:
	if bq != 0 {
		goto M
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b4
	b5 = 4677568755163725824
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	h = W & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b4
	Fn1777(m, b+1400, b+624, b+608, 1460139388)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_wrap_i64(b6) == 6 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	Fn3694(m, 42, 53392)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gf
	m.G0 = b + 1456
	return
O:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto b
a:
	d0 = int32(m.ExcTag)
	gd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if d0 == 0 {
		goto P
	}
	m.ExcPending = 1
Q:
	return
K:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = w
	T = aw & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = ax
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ed
	Fn1806(m, b+1160, b+752)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 72
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1160))
	r = base.I32_trunc_sat_f64_u(gg)
	*(*float64)(unsafe.Add(a, uint32(b)+1368)) = base.F64_convert_i32_u(r)
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = ag
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[10]))))
	ay = a6 * 12
	ah = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[11])))
	cy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	if uint32(cy) <= uint32(ah) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[11]))) = ah + a7
	cz = *(*int32)(unsafe.Add(a, _consts[13]))
	cA = 72
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(ah)>>4)))) = uint8(cA)
	q = ah
S:
	cC = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = a8 + q
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 4
	a9 = q + 16
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	base.MemoryFill(m, a8+a9, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 72
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bX
	bY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1352)) = base.F64_convert_i32_u(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	ba = 0
	Fn3771(m, q, ba, b+736)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(T)
	y = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = y
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[10]))))
	az = bb * 12
	aj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11])))
	cD = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[12])))
	if uint32(cD) <= uint32(aj) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11]))) = aj + bc
	cE = *(*int32)(unsafe.Add(a, _consts[13]))
	cF = 72
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(aj)>>4)))) = uint8(cF)
	ak = aj
U:
	cH = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bd + ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	be = ak + 16
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	base.MemoryFill(m, bd+be, int32(0), int32(32))
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1336)) = base.F64_convert_i32_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(T)
	A = b + 1344
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = A
	gh = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bZ
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eg
	Fn3771(m, base.I32_trunc_sat_f64_u(gh), 1, b+720)
	a = m.M
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	bf = 2
	L = base.B2i32(l3 == bf)
	if l3 != bf {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = aA + r
	cI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(cI) < 3 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(cJ) <= 2 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	B = *(*int64)(unsafe.Add(a, uint32(aA+cK)+16))
	if B == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(B) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = B
i:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = em
	U = aA
X:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
	gi = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b3
	Fn3771(m, base.I32_trunc_sat_f64_u(gi), 2, b+704)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eo
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	Fn3771(m, q, 3, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	cO = 0
	bi = *(*int32)(unsafe.Add(a, _consts[39]))
	bj = bi + 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bj
	cP = *(*int32)(unsafe.Add(a, _consts[43]))
	if bi < cP {
		bn = bj
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
	cQ = 0
	bk = *(*int32)(unsafe.Add(a, _consts[39]))
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	if bk <= aE {
		bl = aE
		goto Y
	}
	aF = aE
Z:
	if aF != 0 {
		goto aa
	}
	V = 8
ab:
	if V < bk {
		aF = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = V
	bl = V
Y:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[44]))
	bm = Fn1423(m, cS, bl*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = bm
	if bm != 0 {
		goto ac
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cB = Fn3696(m, a7, 72)
	a = m.M
	q = cB
	goto S
T:
	cG = Fn3696(m, bc, 72)
	a = m.M
	ak = cG
	goto U
h:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b1
	goto i
V:
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = aC + r
	cL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(cL) < 2 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(cM) <= 1 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	C = *(*int64)(unsafe.Add(a, uint32(aC+cN)+8))
	if C == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(C) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
k:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ek
	U = aC
	goto X
W:
	if B&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = w
		*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
		bg = b + 1128
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1128)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto i
j:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b0
	goto k
ad:
	if C&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = w
		*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(L)
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1452)) = r
		bh = b + 1112
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto k
x:
	cU = *(*int32)(unsafe.Add(a, _consts[44]))
	bo = cU + bn*164 + -164
	bp = b + 772
	if bp == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	c = U
	W = L
	d = A
	f = y
	g = q
	e = r
	bq = 0
	goto L
ac:
	cT = *(*int32)(unsafe.Add(a, _consts[39]))
	bn = cT
	goto x
aa:
	V = aF << 1
	goto ab
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aW = c + e
	dW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dW == 0 {
		goto af
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if dX != 0 {
		goto ag
	}
af:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cp
	goto b
c:
	if l3 == 3 {
		goto ah
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ga
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	if h != 0 {
		goto ai
	}
	a3 = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1336)) = a3
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b))) = gc
	Fn2019(m, b+840, b, base.I32_trunc_sat_f64_s(a3))
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
ah:
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = dV + -1
	bP = ac
	bQ = ad
	bR = ae
	goto y
ak:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ch
	bG = 0
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	if ci == 72 {
		aS = bG
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fI
	Fn1507(m, b+1336, b+592)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fK
	aR = b + 576
	dA = 0
	dB = m.G0
	bH = 48
	u = dB - bH
	m.G0 = u
	gr = *(*float64)(unsafe.Add(a, uint32(aR)))
	fL = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = fM
	bI = base.I32_trunc_sat_f64_u(gr)
	Fn3771(m, bI, 4, u+16)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, _consts[39]))
	dD = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = base.F64_convert_i32_s(dC - dD)
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = cj
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cj
	fN = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(u))) = fN
	Fn3771(m, bI, 5, u)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, _consts[75])) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, _consts[76])) = fP
	m.G0 = u + bH
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1336))
	aS = base.I32_trunc_sat_f64_u(gs)
al:
	aT = c + aS
	gt = *(*float64)(unsafe.Add(a, uint32(l0)))
	aU = c + base.I32_trunc_sat_f64_u(gt)
	as = bG
	x = 0
am:
	if ci != 72 {
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bJ <= x {
		goto l
	}
	if uint32(bJ) <= uint32(x) {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(dE) <= uint32(x) {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	G = *(*int64)(unsafe.Add(a, uint32(c+dF+x<<3)))
	if G == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(G) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
n:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f0
	at = x + 1
o:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f8
	Fn2052(m, b+872, b+512, b+496, b+480, b+464, b+448, as, l3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bN = as + 1
	if bN < as {
		goto ap
	}
	bO = bN
aq:
	as = bO
	x = at
	goto am
M:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ds + -1
	fx = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fx
	fy = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fy
	aQ = c + e
	dt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(dt) < 3 {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(du) <= 2 {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+dv)+16))
	if F == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(F) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
q:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fA
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	dx = W & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(dx)
	fB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fE
	Fn2464(m, b+792, b+672, b+656, b+640)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bP = i
	bQ = j
	bR = k
	goto y
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b6
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = gj
	gk = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(gk, float64(0)) != 0 {
		goto ak
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X&-129 == 67 {
		goto z
	}
	if X < 6 {
		goto z
	}
	gl = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = base.I32_trunc_sat_f64_u(gl)
	bs = 0
	if base.B2i32(X == 7)&base.B2i32(br == bs) == bs {
		goto as
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	Fn3694(m, 42, 53432)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[10]))))
	aG = bt * 12
	am = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[11])))
	cY = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
	if uint32(cY) <= uint32(am) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[11]))) = am + bu
	cZ = *(*int32)(unsafe.Add(a, _consts[13]))
	c0 = 72
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(am)>>4)))) = uint8(c0)
	Y = am
au:
	c2 = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	an = bv + Y
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 4
	bw = Y + 16
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	base.MemoryFill(m, bv+bw, int32(0), int32(32))
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1288)) = base.F64_convert_i32_u(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	er = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	Fn3771(m, g, 3, b+432)
	a = m.M
	es = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao&-129 == 67 {
		goto A
	}
	if ao < 6 {
		goto A
	}
	gm = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = 0
	if base.B2i32(ao == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gm) == bx) == bx {
		goto av
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	Fn3694(m, 42, 5040)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto g
at:
	c1 = Fn3696(m, bu, 72)
	a = m.M
	Y = c1
	goto au
av:
	if ao != 33 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ev
	Fn1597(m, b+1080, b+400)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = 72
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	aH = base.I32_trunc_sat_f64_u(gn)
	*(*float64)(unsafe.Add(a, uint32(b)+1272)) = base.F64_convert_i32_u(aH)
	by = c + aH
	c6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if c6 == 0 {
		ac = i
		ad = j
		ae = k
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = 0
	ap = c + aH
	aK = c + br
	l = i
	n = j
	aL = k
	av = float64(0)
	Z = aJ
	bz = by
	t = aJ
ay:
	if Z <= -1 {
		goto az
	}
	o = aL
	N = Z
aA:
	if 2147483646 < uint32(N) {
		goto B
	}
	if base.F64_ne(av, base.F64_convert_i32_u(N)) != 0 {
		goto B
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(c7) <= uint32(N) {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(c8) <= uint32(N) {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+c9+N<<3)))
	if D == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(D) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
s:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
aC:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eE
	if base.B2i32(aI&-129 == 67)|(base.B2i32(aI < 6)|base.B2i32(aI == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gp) == aJ)) == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	Fn3694(m, 42, 51104)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto g
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ex
	Fn1784(m, b+1080, b+416, 3)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	if base.F64_gt(av, float64(0)) != 0 {
		goto aE
	}
	aM = 0
aF:
	o = aM
	N = aM
	goto aA
aE:
	aM = -1
	goto aF
r:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b9
	goto s
B:
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1048)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b8
	Fn1759(m, l0, b+384, b+368)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto aC
aB:
	if D&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
		bA = b + 1064
		*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1064)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eI
	Fn1779(m, b+1240, b+352, b+336)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+1248))
	if dd != 0 {
		goto aG
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_trunc_sat_f64_u(gq) == 0 {
		P = l
		Q = n
		ab = t
		goto d
	}
aG:
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ca
	cb = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn1777(m, b+1032, b+320, b+304, -2091850227)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eL
	if 1 < uint64(aZ+-1) {
		goto aH
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l0)))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto C
	}
	P = l
	Q = n
	ab = t
d:
	bE = Z + 1
	if bE < Z {
		goto aI
	}
	aP = bE
aJ:
	ct = base.F64_convert_i32_s(aP)
	dq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.F64_lt(ct, base.F64_convert_i32_u(dq)) != 0 {
		l = P
		n = Q
		aL = o
		av = ct
		Z = aP
		bz = ap
		t = ab
		goto ay
	}
	ac = P
	ad = Q
	ae = o
	goto c
C:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if dg != 1 {
		goto aK
	}
	switch X + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto aL
	case 5:
		goto aM
	default:
	}
	if X == 195 {
		goto D
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eV
	Fn1759(m, b+984, b+176, b+160)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eX
	z = n
t:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cd
	a2 = base.F64_convert_i32_s(t)
	if t <= -1 {
		goto aN
	}
	aa = l
	ar = t
aO:
	if 2147483646 < uint32(ar) {
		goto E
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(ar)) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	Fn3771(m, Y, ar, b+96)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fw
	Fn2052(m, b+920, b+80, b+64, b+48, b+32, b+16, t, l3)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bC = t + 1
	if bC < t {
		goto aQ
	}
	bD = bC
aR:
	P = aa
	Q = z
	ab = bD
	goto d
aH:
	if aZ == 0 {
		P = l
		Q = n
		ab = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eN
	df = Fn3680(m, b+288)
	a = m.M
	if df == 0 {
		P = l
		Q = n
		ab = t
		goto d
	}
	goto C
F:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fb
	z = aq
	goto t
e:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e9
	goto F
u:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cc
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e7
	Fn1679(m, b+1336, b+240, b+224)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	z = n
	goto t
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	Fn1759(m, b+968, b+272, b+256)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e3
	z = n
	goto t
aM:
	af = *(*float64)(unsafe.Add(a, uint32(b)+1256))
	if base.F64_gt(af, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(af, float64(4.294967296e+09)) == 0 {
		goto G
	}
	aq = n
	O = base.I32_trunc_sat_f64_u(af)
aS:
	if 2147483646 < uint32(O) {
		goto H
	}
	if base.F64_ne(af, base.F64_convert_i32_u(O)) != 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(dh) <= uint32(O) {
		goto u
	}
	di = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(di) <= uint32(O) {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+dj+O<<3)))
	if E == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(E) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = E
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	if base.F64_gt(af, float64(0)) != 0 {
		goto aU
	}
	aN = 0
aV:
	aq = aN
	O = aN
	goto aS
aU:
	aN = -1
	goto aV
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eR
	Fn1759(m, b+1320, b+208, b+192)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto F
aT:
	if E&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
		bB = b + 1000
		*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	if base.F64_gt(a2, float64(0)) != 0 {
		goto aW
	}
	aO = 0
aX:
	aa = aO
	ar = aO
	goto aO
aW:
	aO = -1
	goto aX
E:
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fk
	Fn1764(m, b+952, b+144, b+128, b+112)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto aP
aQ:
	bD = 2147483647
	goto aR
aI:
	aP = 2147483647
	goto aJ
p:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cg
	goto q
ar:
	if F&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
		dw = W & 1
		*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(dw)
		bF = b + 824
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto q
m:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	goto n
l:
	fU = *(*int64)(unsafe.Add(a, uint32(d)))
	if fU != 0 {
		goto aY
	}
	if aS == 0 {
		ac = i
		ad = j
		ae = k
		goto c
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	dL = 0
	dM = m.G0
	s = dM - 16
	m.G0 = s
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	gu = *(*float64)(unsafe.Add(a, _consts[76]))
	aV = bM + base.I32_trunc_sat_f64_u(gu)
	dN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(dN) < 5 {
		goto aZ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if 4 < uint32(dO) {
		goto a0
	}
aZ:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cm
	*(*int64)(unsafe.Add(a, uint32(s))) = cm
f:
	dQ = 0
	fV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, _consts[75])) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, _consts[76])) = fW
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fY
	Fn1589(m, b+856, b+528)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ac = i
	ad = j
	ae = k
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fR
	Fn1681(m, b+1192, b+560)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(dH) < 3 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(dI) <= 2 {
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c+dJ)+16))
	if H == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(H) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
w:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	if 1 < uint64(cl+-1) {
		goto a2
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+888))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) != 1 {
		at = x
		goto o
	}
	goto l
ao:
	if G&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
		bK = b + 904
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto n
v:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ck
	goto w
a1:
	if H&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
		bL = b + 888
		*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+888)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto w
a2:
	if cl == 0 {
		at = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(h)
	fS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fT
	dK = Fn3680(m, b+544)
	a = m.M
	if dK == 0 {
		at = x
		goto o
	}
	goto l
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	I = *(*int64)(unsafe.Add(a, uint32(bM+dP)+32))
	if I == 0 {
		cn = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = cn
		*(*int64)(unsafe.Add(a, uint32(s))) = cn
		goto f
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = I
		goto f
	}
	if I&4398046511104 != 0 {
		Fn3675(m, s, I)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto f
ap:
	bO = 2147483647
	goto aq
ai:
	a3 = float64(3)
	goto aj
ag:
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	J = *(*int64)(unsafe.Add(a, uint32(c+dY)))
	if J == 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = cq
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
		goto b
	}
	if !(18444492273895866367 < uint64(J)) {
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
		goto b
	}
	if J&4398046511104 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1452)) = e
	dZ = W & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1439)) = uint8(dZ)
	bS = b + 776
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	goto b
P:
	bT = int32(gd)
	m.G0 = b
	bU = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = b + 772
	bW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bW == 0 {
		goto I
	}
	if bV == 0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if d1 == bV {
		goto a3
	}
	aY = 0
a4:
	if aY != 0 {
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+1452))
		d3 = *(*int32)(unsafe.Add(a, uint32(b)+1448))
		d4 = *(*int32)(unsafe.Add(a, uint32(b)+1444))
		d5 = *(*int32)(unsafe.Add(a, uint32(b)+1440))
		d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1439)))
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+1432))
		d8 = *(*int32)(unsafe.Add(a, uint32(b)+1428))
		d9 = *(*int32)(unsafe.Add(a, uint32(b)+1424))
		ea = *(*int32)(unsafe.Add(a, uint32(b)+1420))
		a4 = aY
		w = d7
		i = ea
		j = d9
		k = d8
		aw = d6
		K = d5
		S = d4
		ag = d3
		ax = d2
		a5 = bU
		goto J
	}
	Fn21(m, aX, bU)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	aY = bW
	goto a4
}
