package p92

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p91"
	"unsafe"
)

func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var dJ, a, dK, dL, am, d, f, dM, g, A, dN, an, ao, ap, dO, dP int32
	var dQ, dR, aq, h, dS, i, B, dT, ar, as, at, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, au, j, d3, k, C, d4, av, aw, ax, d5, d6, d7 int32
	var D, d8, d9, ea, ay, l, eb, n, E, ec, az, aA, aB, ed, ee, ef int32
	var aC, o, eg, p, F, eh, aD, aE, aF, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, G, aG, aH, ev, ew, q, ex, aI, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var aJ, aK, eQ, eR, eS, eT, eU, eV, eW, eX, eY, H, eZ, e0, e1, aL int32
	var aM, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, I, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, aN, aO, fy, fz, fA, aP, aQ, aR, aS, fB, fC, fD, fE, aT int32
	var J, fF, K, fG, aU, fH, fI, aV, fJ, fK, fL, fM, aW, aX, fN, fO int32
	var fP, fQ, fR, fS, fT, r, s, aY, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var aZ, f2, f3, f4 int32
	var c, f5, f6, f7, f8, L, N, a0, a1, f9, ga, a2, gb, gc, gd, ge int64
	var gf, gg, a3, a4, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, a5, gs int64
	var gt, gu, gv, a6, a7, gw, gx, a8, gy, gz, gA, gB, gC, gD, a9, ba int64
	var gE, gF, bb, bc, gG, gH, gI, gJ, gK, gL, gM, gN, bd, gO, gP, gQ int64
	var gR, gS, gT, be, bf, gU, gV, O, gW, gX, gY, gZ, g0, g1, g2, bg int64
	var bh, g3, g4, g5, g6, g7, g8, bi, bj, bk, g9, ha, bl, bm, hb, hc int64
	var bn, bo, hd, he, P, bp, hf, hg, bq, br, bs, hh, hi, bt, hj, hk int64
	var hl, hm, hn, ho, hp, hq, bu, hr, hs, bv, ht, hu, hv, bw, bx, hw int64
	var hx, hy, hz, hA, by, hB, hC, hD, t, hE, hF, hG, hH, hI, hJ, bz int64
	var hK, hL, hM, hN, bA, bB, bC, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var bD, bE, bF, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, bG, bH int64
	var bI, h8, h9, ia, Q, ib, bJ, ic, id, ie, bK, bL, ig, ih, ii, ij int64
	var ik, il, im, in, bM, bN, io, ip, bO, iq, ir, is, it, iu, iv, u int64
	var iw, ix, iy, iz, bP, iA, iB, bQ, bR, v, iC, iD, iE, bS, iF, iG int64
	var bT, bU, R, S, bV, bW, iH, iI, iJ, iK, iL, iM, T, U, bX, bY int64
	var bZ, b0, iN, iO, iP, iQ, iR, iS, b1, b2, b3, iT, iU, iV, V, iW int64
	var b4, b5, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, b6, b7, b8, b9 int64
	var i7, i8, i9, ja, jb, jc, ca, cb, jd, je, cc, jf, jg, jh, ji, cd int64
	var ce, jj, jk, cf, jl, jm, jn, jo, cg, ch, jp, jq, ci, jr, js, jt int64
	var ju, cj, ck, jv, jw, cl, cm, jx, jy, jz, jA, jB, jC, W, jD, jE int64
	var jF, cn, co, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, cp, cq, X, jU, jV, cr, jW, jX, cs, ct, Y, Z, jY, jZ, j0 int64
	var j1, j2, j3, aa, j4, j5, j6, cu, j7, j8, j9, e, cv, ka, kb, kc int64
	var kd, ke, kf, kg, kh, ki, cw, cx, cy, cz, kj, kk, cA, cB, cC, kl int64
	var km, kn, ko, kp, cD, kq, kr, ks, cE, cF, ab, cG, kt, ku, kv, kw int64
	var w, cH, cI, kx, ky, kz, kA, cJ, kB, kC, kD, kE, cK, kF, kG, cL int64
	var cM, ac, ad, kH, kI, kJ, kK, kL, kM, cN, cO, x, kN, kO, kP, kQ int64
	var kR, kS, kT, cP, cQ, cR, kU, cS, cT, ae, af, kV, kW, kX, kY, kZ int64
	var k0, k1, k2, cU, k3, k4, k5, k6, k7, k8, k9, cV, cW, ag, ah, la int64
	var lb, lc, ld, le, lf, lg, lh, li, lj, ai, aj, cX, cY, lk, ll, cZ int64
	var c0, lm, ln, lo, lp, c1, c2, c3, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, c4, c5, lA, lB, lC, lD, lE, lF, c6 int64
	var lG, lH, c7, c8, lI, lJ, c9, da, db, dc, lK, lL, dd, de, lM, lN float64
	var df, dg, lO, lP, lQ, lR, dh, di, dj, dk, dl, dm, ak, lS, lT, lU float64
	var dn, do, lV, lW, lX, lY, lZ, dp, dq, dr, l4, l5, l6, ds, dt, l7 float64
	var du, dv, l8, l9, dw, dx, dy, dz, dA, dB, ma, al, dC, dD, dE, dF float64
	var dG, y, mb, mc, dH, dI, z, md, me, mf float64
	dJ = m.G0
	a = dJ - 5904
	m.G0 = a
	if 33030144 <= uint32(a+3840) {
		goto s
	}
	dK = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(dK-(a+3840)) < 131073 {
		goto s
	}
	Fn8678(m, a+3840)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	am = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	lG = *(*float64)(unsafe.Add(b, uint32(l2)))
	f5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if f5 == 7 {
		goto N
	}
	f = am
O:
	if f == 0 {
		g = am
		goto P
	}
	dM = int32(*(*uint16)(unsafe.Add(b, uint32(d+f)+6)))
	g = dM
P:
	if g == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(b, uint32(d+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(A)>>16) != g {
		goto t
	}
	dN = *(*int32)(unsafe.Add(b, uint32(d+f)+12))
	an = d + dN
	ao = A & 65535
	ap = ao << 3
	f6 = int64(*(*uint8)(unsafe.Add(b, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = f6
	lH = *(*float64)(unsafe.Add(b, uint32(an+ap+A&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = lH
Q:
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = L
	Fn10157(m, a+5888, a+2896, 106584, 3731352)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = a0
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ga
	Fn9881(m, a+3424, a+2880, a+2864)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if 1 < uint64(a2+-1) {
		goto R
	}
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto u
	}
v:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = gm
	Fn10157(m, a+3792, a+2768, 98624, 3731568)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gr
	Fn9881(m, a+3408, a+2752, a+2736)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	if 1 < uint64(a5+-1) {
		goto S
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto g
	}
d:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = gJ
	Fn10157(m, a+3808, a+2576, 107568, 3731856)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = gN
	Fn9881(m, a+3376, a+2560, a+2544)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	if 1 < uint64(bd+-1) {
		goto T
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto w
	}
h:
	bk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if bk == 0 {
		goto x
	}
	if bk != 7 {
		goto U
	}
	lQ = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(lQ) == 0 {
		goto x
	}
U:
	g9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ha
	Fn10157(m, a+5888, a+2384, 127168, 3732144)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bl
	hb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = hc
	Fn10157(m, a+5888, a+2368, 249064, 3732216)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bn
	hd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = he
	Fn10157(m, a+5888, a+2352, 139696, 3732288)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = P
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = bp
	if P != 0 {
		goto y
	}
	lR = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	if base.I32_trunc_sat_f64_u(lR) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 4683242235163049984
y:
	hf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = hg
	Fn10157(m, a+5888, a+2336, 111736, 3732360)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bq
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if 1 < uint64(bs+-1) {
		goto V
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) != 1 {
		goto i
	}
b:
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = jc
	Fn10157(m, a+5888, a+1280, 105600, 3733944)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ca
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = je
	Fn9881(m, a+3168, a+1264, a+1248)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if 1 < uint64(cc+-1) {
		goto W
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) != 1 {
		goto j
	}
c:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ju
	Fn10157(m, a+5888, a+1088, 217112, 3734160)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cj
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = jw
	Fn9881(m, a+5888, a+1072, a+1056)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cl = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = cl
	cm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cm
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = jy
	Fn9900(m, a+5888, a+1040, a+1024)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = jA
k:
	jB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = jC
	Fn10157(m, a+5888, a+1008, 434784, 3734232)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = W
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = jD
	if W == 0 {
		goto X
	}
	if W != 7 {
		goto z
	}
	ma = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	if base.I32_trunc_sat_f64_u(ma) != 0 {
		goto z
	}
X:
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = 4611686018427387904
Y:
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if jI&4294967167 != 67 {
		goto Z
	}
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = jK
aa:
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	if jP&4294967167 != 67 {
		goto ab
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = jR
ac:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cq
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = 4691213419586519040
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = jV
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = X
	Fn10143(m, a+3520, 5, a+3040)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if 1 < uint64(cr+-1) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 2
	al = float64(0)
	dC = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	aN = base.F64_gt(dC, al) | base.F64_lt(dC, al)
	if aN != 0 {
		goto ae
	}
	dD = float64(1)
af:
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = dD
	if aN == 0 {
		goto l
	}
A:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aa
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = j4
	if 1 < uint64(aa+-1) {
		goto ag
	}
	dF = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto B
	}
C:
	cu = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cu
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = y
	aP = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(aP)
	aQ = d + aP
	j7 = int64(*(*uint8)(unsafe.Add(b, uint32(aQ)+800)))
	mb = *(*float64)(unsafe.Add(b, uint32(aQ)+792))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = mb
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = j9
	aR = 0
	aS = Fn10106(m, aR, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+aS))) = aR
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(aS)
	cv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cv
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = kb
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = e
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ke
	Fn9876(m, a+3488, a+848, a+832, a+816, a+800)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(b, uint32(a)+3496))
	if fC == 0 {
		goto ah
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ki
	Fn9166(m, a+5888, a+784, 434784, a+768, 3734448, 1)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cx
	Fn10157(m, a+5888, a+752, 434816, 3734520)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cy
	aT = 0
	J = Fn10106(m, aT, 2)
	b = m.M
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = kk
	Fn10109(m, J, aT, a+736)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+J))) = 1
	cA = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cA
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = base.F64_convert_i32_u(J)
	cB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cB
	cC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cB
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ko
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cA
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = kp
	Fn9876(m, a+3472, a+720, a+704, a+688, a+672)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cD
	kq = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	K = base.I32_wrap_i64(kq)
	if uint32(K+-80) < 12 {
		w = e
		goto e
	}
	if K == 72 {
		w = e
		goto e
	}
	if K == 195 {
		w = e
		goto e
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ks
	Fn9115(m, a+5888, a+656)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cE
	Fn10116(m, a+640)
	b = m.M
	mc = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	aU = base.I32_trunc_sat_f64_u(mc)
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	cG = ab & 4294967295
	if cG != 0 {
		goto ai
	}
	if aU == 0 {
		w = ab
		goto e
	}
ai:
	kt = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ku
	Fn9207(m, a+5888, a+624)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = kw
	aV = base.B2i32(cG == 0) | base.B2i32(aU != 0)
	cJ = ab
aj:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = kC
	if cJ != 0 {
		goto ak
	}
	if aV == 0 {
		goto al
	}
ak:
	Fn10117(m)
	b = m.M
	kD = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = kE
	Fn9116(m, a+5888, a+576)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
al:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if 1 < uint64(cK+-1) {
		goto am
	}
	dH = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) != 1 {
		goto m
	}
	z = y
n:
	cN = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cN
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cN
	aW = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(aW)
	aX = d + aW
	cO = int64(*(*uint8)(unsafe.Add(b, uint32(aX)+816)))
	md = *(*float64)(unsafe.Add(b, uint32(aX)+808))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = md
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	kN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = kR
	Fn9876(m, a+3456, a+464, a+448, a+432, a+416)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = kT
	Fn10157(m, a+5888, a+400, 214592, 3734664)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cP
	Fn10157(m, a+5888, a+384, 143416, 3734736)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cR
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = kU
	if base.I32_wrap_i64(cR) != 72 {
		goto an
	}
	me = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	fQ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(me))+12))
	if fQ == 0 {
		goto ao
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cS
	Fn10157(m, a+5888, a+304, 111680, 3734808)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ae
	kV = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = kY
	Fn9870(m, a+5888, a+288, a+272, a+256)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = k0
ap:
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = k9
aq:
	lg = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = lj
	Fn10157(m, a+5888, a+192, 268120, 3734880)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ai
	Fn10157(m, a+5888, a+176, 433048, 3734952)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cX
	lk = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ll
	cZ = 4684167749075730432
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c0
	lm = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ln
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cZ
	Fn9900(m, a+5888, a+160, a+144)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = lp
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	if base.I32_wrap_i64(c1) != 4 {
		goto ar
	}
	c2 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c2
	c3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c3
	lq = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = lr
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c3
	Fn9070(m, a+5888, 1, a+112, a+96)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = lt
as:
	lw = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = lz
	Fn9878(m, a+5888, a+80, a+64)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c5
	lA = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = lF
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c4
	*(*int64)(unsafe.Add(b, uint32(a))) = c5
	Fn9876(m, a+5888, a+48, a+32, a+16, a)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
at:
	c6 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c6
	*(*int64)(unsafe.Add(b, uint32(l0))) = c6
	m.G0 = a + 5904
	return
a:
	return
N:
	f = base.I32_trunc_sat_f64_u(lG)
	goto O
t:
	f7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = f8
	Fn9162(m, a+5888, a+2912, 430584, 3731280)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto Q
D:
	gG = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = gH
	goto d
u:
	aq = 0
	lI = *(*float64)(unsafe.Add(b, uint32(l2)))
	gd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gd == 7 {
		goto au
	}
	h = aq
av:
	if h == 0 {
		i = aq
		goto aw
	}
	dS = int32(*(*uint16)(unsafe.Add(b, uint32(d+h)+6)))
	i = dS
aw:
	if i == 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(b, uint32(d+i<<2&28)+uint32(_consts[5])))
	if int32(uint32(B)>>16) != i {
		goto E
	}
	dT = *(*int32)(unsafe.Add(b, uint32(d+h)+12))
	ar = d + dT
	as = B & 65535
	at = as << 3
	ge = int64(*(*uint8)(unsafe.Add(b, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = ge
	lJ = *(*float64)(unsafe.Add(b, uint32(ar+at+B&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = lJ
ax:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = a3
	gh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gi
	Fn9881(m, a+3776, a+2816, a+2800)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = gk
	Fn10157(m, a+3760, a+2784, 430584, 3731496)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	D = a + 3760
	goto D
R:
	if a2 == 0 {
		goto v
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = gc
	dR = Fn10003(m, a+2848)
	b = m.M
	if dR == 0 {
		goto v
	}
	goto u
au:
	h = base.I32_trunc_sat_f64_u(lI)
	goto av
E:
	gf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = gg
	Fn9162(m, a+5888, a+2832, 434712, 3731424)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto ax
g:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = gv
	Fn10157(m, a+5888, a+2704, 106808, 3731640)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = a6
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = gx
	Fn9881(m, a+3392, a+2688, a+2672)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	if 1 < uint64(a8+-1) {
		goto ay
	}
	db = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		goto o
	}
	goto d
S:
	if a5 == 0 {
		goto g
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gt
	dZ = Fn10003(m, a+2720)
	b = m.M
	if dZ != 0 {
		goto d
	}
	goto g
o:
	au = 0
	lK = *(*float64)(unsafe.Add(b, uint32(l2)))
	gA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gA == 7 {
		goto az
	}
	j = au
aA:
	if j == 0 {
		k = au
		goto aB
	}
	d3 = int32(*(*uint16)(unsafe.Add(b, uint32(d+j)+6)))
	k = d3
aB:
	if k == 0 {
		goto F
	}
	C = *(*int32)(unsafe.Add(b, uint32(d+k<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != k {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(d+j)+12))
	av = d + d4
	aw = C & 65535
	ax = aw << 3
	gB = int64(*(*uint8)(unsafe.Add(b, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = gB
	lL = *(*float64)(unsafe.Add(b, uint32(av+ax+C&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = lL
aC:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = a9
	gE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = gF
	Fn9881(m, a+5888, a+2624, a+2608)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bb
	Fn10157(m, a+3744, a+2592, 430584, 3731784)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	D = a + 3744
	goto D
ay:
	if a8 == 0 {
		goto o
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gz
	d2 = Fn10003(m, a+2656)
	b = m.M
	if d2 != 0 {
		goto d
	}
	goto o
az:
	j = base.I32_trunc_sat_f64_u(lK)
	goto aA
F:
	gC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gD
	Fn9162(m, a+5888, a+2640, 433096, 3731712)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aC
w:
	ay = 0
	lM = *(*float64)(unsafe.Add(b, uint32(l2)))
	gQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gQ == 7 {
		goto aD
	}
	l = ay
aE:
	if l == 0 {
		n = ay
		goto aF
	}
	eb = int32(*(*uint16)(unsafe.Add(b, uint32(d+l)+6)))
	n = eb
aF:
	if n == 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(b, uint32(d+n<<2&28)+uint32(_consts[7])))
	if int32(uint32(E)>>16) != n {
		goto G
	}
	ec = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	az = d + ec
	aA = E & 65535
	aB = aA << 3
	gR = int64(*(*uint8)(unsafe.Add(b, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = gR
	lN = *(*float64)(unsafe.Add(b, uint32(az+aB+E&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = lN
aG:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = be
	gU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gV
	Fn9881(m, a+5888, a+2496, a+2480)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = O
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = gW
	if 1 < uint64(O+-1) {
		goto aH
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) != 1 {
		goto p
	}
H:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = g8
	Fn10157(m, a+5888, a+2400, 430584, 3732072)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bi
	goto h
T:
	if bd == 0 {
		goto h
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = gP
	ea = Fn10003(m, a+2528)
	b = m.M
	if ea == 0 {
		goto h
	}
	goto w
aD:
	l = base.I32_trunc_sat_f64_u(lM)
	goto aE
G:
	gS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = gT
	Fn9162(m, a+5888, a+2512, 433000, 3731928)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aG
p:
	aC = 0
	lO = *(*float64)(unsafe.Add(b, uint32(l2)))
	gZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gZ == 7 {
		goto aI
	}
	o = aC
aJ:
	if o == 0 {
		p = aC
		goto aK
	}
	eg = int32(*(*uint16)(unsafe.Add(b, uint32(d+o)+6)))
	p = eg
aK:
	if p == 0 {
		goto I
	}
	F = *(*int32)(unsafe.Add(b, uint32(d+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(F)>>16) != p {
		goto I
	}
	eh = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	aD = d + eh
	aE = F & 65535
	aF = aE << 3
	g0 = int64(*(*uint8)(unsafe.Add(b, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = g0
	lP = *(*float64)(unsafe.Add(b, uint32(aD+aF+F&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = lP
aL:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bg
	g3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = g4
	Fn9881(m, a+5888, a+2432, a+2416)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = g6
	goto H
aH:
	if O == 0 {
		goto p
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = gY
	ef = Fn10003(m, a+2464)
	b = m.M
	if ef != 0 {
		goto H
	}
	goto p
aI:
	o = base.I32_trunc_sat_f64_u(lO)
	goto aJ
I:
	g1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = g2
	Fn9162(m, a+5888, a+2448, 433024, 3732000)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aL
ah:
	Fn10017(m, 42, 96824)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96968)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	if 1 < uint64(bt+-1) {
		goto aM
	}
	dj = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto b
	}
J:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = hm
	er = Fn10129(m, a+2288, 123776, 3)
	b = m.M
	if er != 0 {
		goto aN
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ho
	es = Fn10129(m, a+2272, 124288, 3)
	b = m.M
	if es == 0 {
		goto b
	}
aN:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = hq
	Fn1248(m, a+5888, a+2256)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	if 1 < uint64(bu+-1) {
		goto aO
	}
	dl = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) != 1 {
		goto b
	}
aP:
	bv = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bv
	ak = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = ak
	G = d + l1
	aG = *(*int32)(unsafe.Add(b, uint32(G)))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(aG)
	aH = d + aG
	ht = int64(*(*uint8)(unsafe.Add(b, uint32(aH)+704)))
	lS = *(*float64)(unsafe.Add(b, uint32(aH)+696))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = lS
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = hv
	Fn10157(m, a+5888, a+2224, 317016, 3732720)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bw
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = hx
	Fn10157(m, a+3664, a+2208, 214592, 3732792)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = hz
	Fn9120(m, a+3632, 2)
	b = m.M
	lT = *(*float64)(unsafe.Add(b, uint32(a)+3632))
	q = d + base.I32_trunc_sat_f64_u(lT)
	lU = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	*(*float64)(unsafe.Add(b, uint32(q)+24)) = lU
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*uint8)(unsafe.Add(b, uint32(q)+16)) = uint8(hA)
	ex = 1
	*(*uint16)(unsafe.Add(b, uint32(q))) = uint16(ex)
	aI = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[9])))
	if aI != 0 {
		goto aQ
	}
	ey = Fn10115(m, 434736)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = base.F64_convert_i32_u(ey)
	by = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = by
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = hD
	Fn9394(m, a+5888, a+2192, 2255712, a+2176)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
aR:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = t
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = hF
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = t
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = hJ
	Fn9876(m, a+3344, a+2160, a+2144, a+2128, a+2112)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	if 1 < uint64(bz+-1) {
		goto aS
	}
	dn = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) != 1 {
		goto b
	}
aT:
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = hN
	Fn10157(m, a+5888, a+2080, 317016, 3732864)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = bA
	Fn10157(m, a+5888, a+2064, 124488, 3732936)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bC
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = hO
	if base.I32_wrap_i64(bC) != 72 {
		goto aU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = 1
	lV = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	eE = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(lV))))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_convert_i32_u(eE)
aV:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hW
	Fn10157(m, a+5888, a+2032, 214592, 3733008)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bD
	Fn10157(m, a+5888, a+2016, 135176, 3733080)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bF
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = hX
	if base.I32_wrap_i64(bF) != 72 {
		goto aW
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = 1
	lW = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	eI = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(lW))))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(eI)
aX:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	if h0 != 1 {
		goto K
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	if h1 != 1 {
		goto K
	}
	lX = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	lY = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	if base.F64_le(lX, lY) == 0 {
		goto b
	}
aY:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = h7
	Fn10157(m, a+5888, a+1952, 214592, 3733152)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bG
	Fn10157(m, a+5888, a+1936, 135176, 3733224)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bI
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = h8
	if base.I32_wrap_i64(bI) != 72 {
		goto aZ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = 1
	lZ = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	eO = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(lZ))))
	dp = base.F64_convert_i32_u(eO)
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = dp
	dr = dp
a0:
	if base.F64_ne(dr, float64(0)) != 0 {
		goto q
	}
f:
	bQ = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bQ
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = bQ
	aL = *(*int32)(unsafe.Add(b, uint32(G)))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(aL)
	aM = d + aL
	bR = int64(*(*uint8)(unsafe.Add(b, uint32(aM)+416)))
	l7 = *(*float64)(unsafe.Add(b, uint32(aM)+408))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = l7
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = v
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = iE
	Fn9870(m, a+3264, a+1680, a+1664, a+1648)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if 1 < uint64(bS+-1) {
		goto a1
	}
	du = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) != 1 {
		goto b
	}
a2:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bT
	Fn10157(m, a+5888, a+1616, 434760, 3733584)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = S
	bV = 4683884624831578112
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = R
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = iK
	Fn9876(m, a+5888, a+1600, a+1584, a+1568, a+1552)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = iM
	Fn10157(m, a+5888, a+1536, 268120, 3733656)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = T
	Fn10157(m, a+5888, a+1520, 433048, 3733728)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bX
	bZ = 4683884624831578112
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = b0
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = iO
	Fn9900(m, a+5888, a+1504, a+1488)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = iS
	Fn10157(m, a+5888, a+1472, 214592, 3733800)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = b1
	Fn10157(m, a+5888, a+1456, 135176, 3733872)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = b3
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = iT
	if base.I32_wrap_i64(b3) != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 1
	l8 = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	fb = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(l8))))
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(fb)
	I = a + 3632
L:
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = 1
	l9 = *(*float64)(unsafe.Add(b, uint32(I)))
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_add(l9, float64(-1))
a4:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = i6
	Fn9878(m, a+5888, a+1376, a+1360)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = b7
	b8 = 4683806559506006016
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = b9
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ja
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = b7
	Fn9876(m, a+5888, a+1344, a+1328, a+1312, a+1296)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto at
V:
	if bs == 0 {
		goto i
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = hi
	ep = Fn10003(m, a+2320)
	b = m.M
	if ep != 0 {
		goto b
	}
	goto i
aM:
	if bt == 0 {
		goto J
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = hk
	eq = Fn10003(m, a+2304)
	b = m.M
	if eq != 0 {
		goto b
	}
	goto J
aO:
	if bu == 0 {
		goto b
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = hs
	eu = Fn10003(m, a+2240)
	b = m.M
	if eu == 0 {
		goto b
	}
	goto aP
aQ:
	*(*uint16)(unsafe.Add(b, uint32(q)+6)) = uint16(aI)
	goto aR
aS:
	if bz == 0 {
		goto b
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = hL
	eB = Fn10003(m, a+2096)
	b = m.M
	if eB == 0 {
		goto b
	}
	goto aT
aU:
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = hQ
	Fn9872(m, a+5888, a+2048)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = hS
	goto aV
aW:
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = hZ
	Fn9872(m, a+3648, a+2000)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aX
K:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = h5
	eK = Fn10149(m, a+1984, a+1968)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if 0 < eK {
		goto b
	}
	goto aY
q:
	bJ = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bJ
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bJ
	aJ = *(*int32)(unsafe.Add(b, uint32(G)))
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(aJ)
	aK = d + aJ
	ic = int64(*(*uint8)(unsafe.Add(b, uint32(aK)+784)))
	l4 = *(*float64)(unsafe.Add(b, uint32(aK)+776))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = l4
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ie
	Fn10157(m, a+5888, a+1904, 214592, 3733296)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bK
	Fn10157(m, a+5888, a+1888, 135176, 3733368)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ij
	Fn10157(m, a+3616, a+1872, 214592, 3733440)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = il
	Fn10157(m, a+3600, a+1856, 135176, 3733512)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(b, uint32(a)+3608))
	if eU != 72 {
		goto a5
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	l5 = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	eV = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(l5))))
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(eV)
	H = a + 3584
M:
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 1
	l6 = *(*float64)(unsafe.Add(b, uint32(H)))
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_add(l6, float64(-1))
a6:
	is = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = iv
	Fn9878(m, a+3552, a+1776, a+1760)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = u
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = iz
	Fn9870(m, a+3296, a+1744, a+1728, a+1712)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	if 1 < uint64(bP+-1) {
		goto a7
	}
	ds = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto b
	}
	goto f
a8:
	if base.I32_wrap_i64(Q) != 1 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(dq) == 0 {
		goto f
	}
	goto q
aZ:
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ia
	Fn9872(m, a+5888, a+1920)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = Q
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ib
	dq = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	if Q != 1 {
		goto a8
	}
	dr = dq
	goto a0
a5:
	im = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = in
	Fn9872(m, a+3584, a+1840)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if base.I32_wrap_i64(bM) != 4 {
		goto a9
	}
	bN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = bN
	io = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ip
	bO = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bN
	Fn9070(m, a+3568, 1, a+1808, a+1792)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto a6
a9:
	if bM == 1 {
		H = a + 3584
		goto M
	}
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ir
	Fn9067(m, a+5888, a+1824)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	H = a + 5888
	goto M
a7:
	if bP == 0 {
		goto f
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = iB
	e1 = Fn10003(m, a+1696)
	b = m.M
	if e1 != 0 {
		goto b
	}
	goto f
a1:
	if bS == 0 {
		goto b
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = iG
	e3 = Fn10003(m, a+1632)
	b = m.M
	if e3 == 0 {
		goto b
	}
	goto a2
a3:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = iV
	Fn9872(m, a+5888, a+1440)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = V
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = iW
	if base.I32_wrap_i64(V) != 4 {
		goto ba
	}
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = b4
	b5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = b5
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = iY
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = b5
	Fn9070(m, a+5888, 1, a+1408, a+1392)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = i0
	goto a4
ba:
	if V == 1 {
		I = a + 3632
		goto L
	}
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = i2
	Fn9067(m, a+5888, a+1424)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	I = a + 5888
	goto L
j:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ji
	Fn10157(m, a+5888, a+1216, 98928, 3734016)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cd
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = jk
	Fn9881(m, a+3152, a+1200, a+1184)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if 1 < uint64(cf+-1) {
		goto bb
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) != 1 {
		goto r
	}
	goto c
W:
	if cc == 0 {
		goto j
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = jg
	fk = Fn10003(m, a+1232)
	b = m.M
	if fk != 0 {
		goto c
	}
	goto j
r:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = jo
	Fn10157(m, a+5888, a+1152, 103912, 3734088)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cg
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = jq
	Fn9881(m, a+3136, a+1136, a+1120)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if 1 < uint64(ci+-1) {
		goto bc
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) == 1 {
		goto c
	}
	goto k
bb:
	if cf == 0 {
		goto r
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = jm
	fn = Fn10003(m, a+1168)
	b = m.M
	if fn != 0 {
		goto c
	}
	goto r
bc:
	if ci == 0 {
		goto k
	}
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = js
	fq = Fn10003(m, a+1104)
	b = m.M
	if fq == 0 {
		goto k
	}
	goto c
z:
	jE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = jF
	Fn10157(m, a+5888, a+992, 434784, 3734304)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cn
	goto Y
Z:
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = jM
	Fn9072(m, a+5888, a+976)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto aa
ab:
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = jT
	Fn9072(m, a+5888, a+960)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto ac
l:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cs
	Fn10157(m, a+5888, a+928, 434584, 3734376)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Y
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = j1
	Fn9870(m, a+5888, a+912, a+896, a+880)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = j3
	goto A
ad:
	if cr != 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = 4607182418800017408
	goto l
ae:
	dD = al
	goto af
bd:
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = jX
	aO = Fn10003(m, a+944)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 2
	if aO != 0 {
		goto be
	}
	dE = float64(1)
bf:
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = dE
	if aO != 0 {
		goto A
	}
	goto l
be:
	dE = float64(0)
	goto bf
B:
	z = base.F64_convert_i32_u(l1)
	goto n
ag:
	if aa == 0 {
		goto C
	}
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j6
	fA = Fn10003(m, a+864)
	b = m.M
	if fA == 0 {
		goto C
	}
	goto B
e:
	cH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = cH
	cI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = cI
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ky
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cI
	Fn9878(m, a+5888, a+608, a+592)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = kA
	aV = 0
	cJ = w
	goto aj
m:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cL
	Fn10157(m, a+5888, a+544, 434568, 3734592)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ac
	kH = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = kM
	Fn9876(m, a+5888, a+528, a+512, a+496, a+480)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	z = y
	goto n
am:
	if cK == 0 {
		goto m
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = kG
	fK = Fn10003(m, a+560)
	b = m.M
	if fK != 0 {
		z = y
		goto n
	}
	goto m
an:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cV
	Fn10157(m, a+5888, a+368, 111680, 6214848)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ag
	la = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ld
	Fn9870(m, a+5888, a+352, a+336, a+320)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = lf
	goto aq
ao:
	fT = int32(*(*uint8)(unsafe.Add(b, _consts[10])))
	r = Fn10049(m, fT, 72)
	b = m.M
	s = d + r
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = r + 16
	aY = 0
	*(*int32)(unsafe.Add(b, uint32(s))) = aY
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k2
	Fn10109(m, r, aY, a+240)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(s))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = base.F64_convert_i32_u(r)
	cU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cU
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k5
	Fn9301(m, a+5888, a+224, a+208)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = k7
	goto ap
ar:
	if c1 == 1 {
		aZ = a + 3440
		goto bg
	}
	lu = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = lv
	Fn9067(m, a+5888, a+128)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	aZ = a + 5888
bg:
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = 1
	mf = *(*float64)(unsafe.Add(b, uint32(aZ)))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_add(mf, float64(-1))
	goto as
}
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var eA, b, eB, eC, aK, c, e, eD, f, Z, eE, aL, aM, aN, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, aO, g, eR, h, aa, eS int32
	var aP, aQ, aR, eT, aS, aT, eU, aU, i, eV, j, ab, eW, aV, aW, aX int32
	var eX, eY, eZ, e0, aY, k, e1, l, ac, e2, aZ, a0, a1, e3, a2, a3 int32
	var e4, a4, n, e5, o, ad, e6, a5, a6, a7, e7, e8, e9, fa, a8, p int32
	var fb, q, ae, fc, a9, ba, bb, fd, bc, bd, fe, ff, fg, be, r, fh int32
	var s, af, fi, bf, bg, bh, fj, bi, bj, fk, bk, t, fl, u, ag, fm int32
	var bl, bm, bn, fn, fo, fp, bo, v, fq, w, ah, fr, bp, bq, br, fs int32
	var ft, fu, bs, x, fv, y, ai, fw, bt, bu, bv, fx, bw, bx, fy, fz int32
	var by, z, fA, A, aj, fB, bz, bA, bB, fC, fD, fE, fF, bC, B, fG int32
	var C, ak, fH, bD, bE, bF, fI, fJ, fK, bG, D, fL, E, al, fM, bH int32
	var bI, bJ, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, bK, F, f2, G, am, f3, bL, bM, bN, f4, f5, f6, bO, H, f7 int32
	var I, an, f8, bP, bQ, bR, f9, ga, gb, gc, bS, J, gd, K, ao, ge int32
	var bT, bU, bV, gf, bW, L, gg, N, ap, gh, bX, bY, bZ, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, b0, O, gs, P, aq, gt, b1, b2, b3, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, b4, Q, gD, R, ar, gE, b5, b6 int32
	var b7, gF, b8, b9, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var ca, S, gS, T, as, gT, cb, cc, cd, gU, gV, gW, ce, U, gX, V int32
	var at, gY, cf, cg, ch, gZ, g0, g1, g2, g3, g4, ci, W, g5, X, au int32
	var g6, cj, ck, cl, g7, g8, g9 int32
	var d, ha, hb, hc, hd, cm, cn, co, cp, he, hf, cq, hg, hh, cr, cs int64
	var hi, hj, ct, hk, hl, cu, cv, hm, hn, ho, hp, av, hq, hr, hs, cw int64
	var cx, ht, hu, aw, hv, hw, hx, cy, cz, hy, hz, cA, hA, hB, cB, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, cC, cD, cE, cF, hK, hL, hM, hN, hO int64
	var hP, hQ, cG, cH, hR, hS, hT, hU, hV, hW, hX, hY, cI, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, cJ, cK, cL, cM, h7, h8, h9, ia, ib, ic, id int64
	var cN, cO, ie, ig, ih, ii, ij, ik, il, im, cP, in, io, ip, iq, ir int64
	var is, it, iu, cQ, cR, cS, cT, iv, cU, cV, iw, ix, iy, iz, iA, iB int64
	var cW, iC, iD, iE, iF, iG, iH, iI, iJ, cX, cY, cZ, c0, iK, iL, iM int64
	var iN, iO, iP, iQ, c1, c2, iR, iS, iT, iU, iV, iW, iX, iY, c3, iZ int64
	var i0, i1, i2, i3, i4, ax, ay, i5, i6, i7, i8, c4, i9, ja, jb, jc int64
	var jd, je, jf, jg, c5, c6, c7, c8, jh, c9, da, ji, jj, jk, jl, jm int64
	var jn, jo, jp, jq, jr, js, jt, db, dc, ju, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE, jF, jG, jH, az, aA, dd, de, jI, jJ, jK, jL, jM int64
	var jN, jO, jP, jQ, jR, df, dg, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, j3, j4, j5, Y, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, dh, di, ki, kj, dj, kk, kl, dk, dl, km, kn, dm, ko, kp int64
	var dn, do, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, aB, aC, kA, kB int64
	var kC, kD, dp, kE, kF, kG, kH, kI, kJ, kK, kL, dq, dr, kM, kN, ds int64
	var dt, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, du int64
	var dv, k2, k3, k4, k5, k6, k7, dw, dx, k8, k9, la, lb, lc, ld, le int64
	var lf, lg, lh, dy, dz, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int64
	var lt, lu, lv, lw, lx, ly, lz, aD, aE, lA, lB, lC, lD, dA, lE, lF int64
	var lG, lH, dB, dC, dD, dE, lI, lJ, dF, dG, aF, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, dH, dI, dJ, dK, lT, dL, dM, lU, lV, dN, dO, dP int64
	var dQ, lW, lX, lY, lZ, ma, mb, mc, md, me, mf, dR, dS, mg, mh, dT int64
	var dU, mi, mj, mk, ml, mm, mn, mo, mp, aG, aH, dV, dW, mq, mr, dX int64
	var ms, mt, mu, mv, mw, mx, my, mz, dY, dZ, mA, mB, mC, mD, mE, mF int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int64
	var mW, mX, mY, mZ, aI, aJ, d0, d1, m0, m1, m2, m3 int64
	var m4, m5, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, m6, m7 float64
	var m8, m9, na, ee, ef, nb, nc, nd, ne, nf, eg, eh, ng, nh, ni, ei float64
	var ej, nj, nk, nl, nm, nn, no, np, nq, ek, el, nr, ns, nt, nu, nv float64
	var nw, nx, ny, nz, em, en, eo, ep, eq, er, nA, nB, es, et, nC, nD float64
	var nE, nF, nG, nH, nI, nJ, eu, ev, ew, ex, nK, nL, nM, nN, nO, ey float64
	var ez, nP, nQ, nR, nS float64
	eA = m.G0
	b = eA - 5088
	m.G0 = b
	if 33030144 <= uint32(b+3040) {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(eB-(b+3040)) < 131073 {
		goto r
	}
	Fn8678(m, b+3040)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	aK = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	m4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ha == 7 {
		goto af
	}
	e = aK
ag:
	if e == 0 {
		f = aK
		goto ah
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = eD
ah:
	if f == 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(Z)>>16) != f {
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aL = c + eE
	aM = Z & 65535
	aN = aM << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hb
	m5 = *(*float64)(unsafe.Add(a, uint32(aL+aN+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = m5
ai:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = co
	cp = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cm
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = he
	Fn9870(m, b+2800, b+2528, b+2512, b+2496)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(cq+-1) {
		goto aj
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) == 1 {
		goto t
	}
u:
	jM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jN
	bG = 0
	ny = *(*float64)(unsafe.Add(a, uint32(l2)))
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jO == 7 {
		goto ak
	}
	D = bG
al:
	if D == 0 {
		E = bG
		goto am
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = fL
am:
	if E == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[12])))
	if int32(uint32(al)>>16) != E {
		goto v
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bH = c + fM
	bI = al & 65535
	bJ = bI << 3
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jP
	nz = *(*float64)(unsafe.Add(a, uint32(bH+bJ+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nz
an:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = df
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jT
	Fn9881(m, b+2816, b+1376, b+1360)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jV
	fP = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if fP == 0 {
		goto ao
	}
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jZ
	Fn9166(m, b+2960, b+1344, 130592, b+1328, 3157440, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fR == 0 {
		goto ap
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j3
	Fn9166(m, b+2816, b+1312, 124360, b+1296, 3157512, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = j5
	em = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fT = base.B2i32(Y == 0)
	if fT == 0 {
		goto aq
	}
	en = float64(0)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = en
	fU = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if fU == 0 {
		goto as
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j9
	Fn9166(m, b+2816, b+1280, 160680, b+1264, 3157584, 1)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kf
	Fn9166(m, b+2816, b+1248, 139696, b+1232, 3157656, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	dh = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = dh
	di = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = di
	ki = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = di
	Fn9906(m, b+2688, b+1216, b+1200)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(dj+-1) {
		goto at
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) != 1 {
		goto c
	}
d:
	dn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dn
	do = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = do
	kq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = do
	Fn9166(m, b+2816, b+1120, 139872, b+1104, 3157728, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kt
	if Y == 0 {
		goto w
	}
	if Y != 7 {
		goto au
	}
	if base.I32_trunc_sat_f64_u(em) == 0 {
		goto w
	}
au:
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kv
	bK = 0
	nA = *(*float64)(unsafe.Add(a, uint32(l2)))
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kw == 7 {
		goto av
	}
	F = bK
aw:
	if F == 0 {
		G = bK
		goto ax
	}
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = f2
ax:
	if G == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[13])))
	if int32(uint32(am)>>16) != G {
		goto x
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bL = c + f3
	bM = am & 65535
	bN = bM << 3
	kx = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kx
	nB = *(*float64)(unsafe.Add(a, uint32(bL+bN+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nB
ay:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aC
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kD
	Fn9870(m, b+2816, b+1072, b+1056, b+1040)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
w:
	dp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(dp+-1) {
		goto az
	}
	es = *(*float64)(unsafe.Add(a, uint32(l6)))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto y
	}
e:
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kX
	bS = 0
	nE = *(*float64)(unsafe.Add(a, uint32(l2)))
	kY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kY == 7 {
		goto aA
	}
	J = bS
aB:
	if J == 0 {
		K = bS
		goto aC
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = gd
aC:
	if K == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[14])))
	if int32(uint32(ao)>>16) != K {
		goto z
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bT = c + ge
	bU = ao & 65535
	bV = bU << 3
	kZ = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kZ
	nF = *(*float64)(unsafe.Add(a, uint32(bT+bV+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nF
aD:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = du
	k2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = k3
	bW = 0
	nG = *(*float64)(unsafe.Add(a, uint32(l2)))
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k4 == 7 {
		goto aE
	}
	L = bW
aF:
	if L == 0 {
		N = bW
		goto aG
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = gg
aG:
	if N == 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[15])))
	if int32(uint32(ap)>>16) != N {
		goto A
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bX = c + gh
	bY = ap & 65535
	bZ = bY << 3
	k5 = int64(*(*uint8)(unsafe.Add(a, uint32(bX+bY+bZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = k5
	nH = *(*float64)(unsafe.Add(a, uint32(bX+bZ+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nH
aH:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dw
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k9
	Fn10157(m, b+2896, b+880, 128032, 3158232)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lb
	Fn10157(m, b+2880, b+864, 128016, 3158304)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lf = *(*int64)(unsafe.Add(a, uint32(l2)))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = le
	Fn9870(m, b+2816, b+848, b+832, b+816)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dz
	li = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lk
	Fn9870(m, b+2832, b+800, b+784, b+768)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if gn == 0 {
		goto aI
	}
	lm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lp
	Fn9166(m, b+2816, b+752, 3152, b+736, 3158376, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lr
	gq = Fn10129(m, b+720, 3120, 3)
	a = m.M
	if gq != 0 {
		goto aJ
	}
	ls = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lt
	gr = Fn10129(m, b+704, 3128, 3)
	a = m.M
	if gr == 0 {
		goto aK
	}
aJ:
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lv
	b0 = 0
	nI = *(*float64)(unsafe.Add(a, uint32(l2)))
	lw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lw == 7 {
		goto aL
	}
	O = b0
aM:
	if O == 0 {
		P = b0
		goto aN
	}
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = gs
aN:
	if P == 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[16])))
	if int32(uint32(aq)>>16) != P {
		goto B
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	b1 = c + gt
	b2 = aq & 65535
	b3 = b2 << 3
	lx = int64(*(*uint8)(unsafe.Add(a, uint32(b1+b2+b3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lx
	nJ = *(*float64)(unsafe.Add(a, uint32(b1+b3+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nJ
aO:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lD
	Fn9870(m, b+2816, b+672, b+656, b+640)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
aK:
	dA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(dA+-1) {
		goto aP
	}
	eu = *(*float64)(unsafe.Add(a, uint32(l8)))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) != 1 {
		goto f
	}
b:
	mQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mT
	Fn9166(m, b+2816, b+96, 128088, b+80, 3159528, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = mV
	ci = 0
	nR = *(*float64)(unsafe.Add(a, uint32(l2)))
	mW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mW == 7 {
		goto aQ
	}
	W = ci
aR:
	if W == 0 {
		X = ci
		goto aS
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = g5
aS:
	if X == 0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[17])))
	if int32(uint32(au)>>16) != X {
		goto C
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cj = c + g6
	ck = au & 65535
	cl = ck << 3
	mX = int64(*(*uint8)(unsafe.Add(a, uint32(cj+ck+cl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mX
	nS = *(*float64)(unsafe.Add(a, uint32(cj+cl+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nS
D:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aJ
	d0 = 4681855751000424448
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d0
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m3
	*(*int64)(unsafe.Add(a, uint32(b))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
E:
	m.G0 = b + 5088
	return
a:
	return
af:
	e = base.I32_trunc_sat_f64_u(m4)
	goto ag
s:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hd
	Fn9162(m, b+2816, b+2544, 264544, 3155856)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ai
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cr
	cs = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cs
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cr
	Fn9906(m, b+3008, b+2464, b+2448)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(ct+-1) {
		goto aU
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) != 1 {
		goto g
	}
F:
	av = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = av
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = hq
	if 1 < uint64(av+-1) {
		goto aV
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) != 1 {
		goto h
	}
G:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aw
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hv
	if 1 < uint64(aw+-1) {
		goto aW
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) != 1 {
		goto i
	}
H:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(cA+-1) {
		goto aX
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) == 1 {
		goto I
	}
J:
	cW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(cW+-1) {
		goto aY
	}
	ei = *(*float64)(unsafe.Add(a, uint32(l8)))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) != 1 {
		goto j
	}
K:
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if c3 == 0 {
		goto L
	}
	if c3 != 7 {
		goto aZ
	}
	no = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(no) == 0 {
		goto L
	}
aZ:
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = i0
	bo = 0
	np = *(*float64)(unsafe.Add(a, uint32(l2)))
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i1 == 7 {
		goto a0
	}
	v = bo
a1:
	if v == 0 {
		w = bo
		goto a2
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = fq
a2:
	if w == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[18])))
	if int32(uint32(ah)>>16) != w {
		goto M
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bp = c + fr
	bq = ah & 65535
	br = bq << 3
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = i2
	nq = *(*float64)(unsafe.Add(a, uint32(bp+br+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nq
a3:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ay
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i8
	Fn9870(m, b+2816, b+1712, b+1696, b+1680)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
L:
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(c4+-1) {
		goto a4
	}
	ek = *(*float64)(unsafe.Add(a, uint32(l6)))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto N
	}
k:
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jp
	by = 0
	nu = *(*float64)(unsafe.Add(a, uint32(l2)))
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jq == 7 {
		goto a5
	}
	z = by
a6:
	if z == 0 {
		A = by
		goto a7
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fA
a7:
	if A == 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[19])))
	if int32(uint32(aj)>>16) != A {
		goto O
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bz = c + fB
	bA = aj & 65535
	bB = bA << 3
	jr = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jr
	nv = *(*float64)(unsafe.Add(a, uint32(bz+bB+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nv
a8:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = db
	ju = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jv
	Fn9881(m, b+2816, b+1536, b+1520)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jx
	fE = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if fE == 0 {
		goto a9
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jB
	Fn9166(m, b+2960, b+1504, 141216, b+1488, 3157224, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jD
	bC = 0
	nw = *(*float64)(unsafe.Add(a, uint32(l2)))
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jE == 7 {
		goto ba
	}
	B = bC
bb:
	if B == 0 {
		C = bC
		goto bc
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = fG
bc:
	if C == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[20])))
	if int32(uint32(ak)>>16) != C {
		goto P
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bD = c + fH
	bE = ak & 65535
	bF = bE << 3
	jF = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jF
	nx = *(*float64)(unsafe.Add(a, uint32(bD+bF+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nx
bd:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aA
	dd = 4681829362721357824
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dd
	de = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aA
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = de
	Fn9876(m, l0, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto E
aj:
	if cq == 0 {
		goto u
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hh
	eH = Fn10003(m, b+2480)
	a = m.M
	if eH == 0 {
		goto u
	}
	goto t
g:
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cu
	cv = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cv
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hm
	Fn9906(m, b+2816, b+2416, b+2400)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hp
	goto F
aU:
	if ct == 0 {
		goto g
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hl
	eJ = Fn10003(m, b+2432)
	a = m.M
	if eJ != 0 {
		goto F
	}
	goto g
h:
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cw
	cx = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cx
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cw
	Fn9906(m, b+2992, b+2368, b+2352)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto G
aV:
	if av == 0 {
		goto h
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hs
	eL = Fn10003(m, b+2384)
	a = m.M
	if eL != 0 {
		goto G
	}
	goto h
i:
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cy
	cz = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cz
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cy
	Fn9906(m, b+2976, b+2320, b+2304)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto H
aW:
	if aw == 0 {
		goto i
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hx
	eN = Fn10003(m, b+2336)
	a = m.M
	if eN != 0 {
		goto H
	}
	goto i
I:
	cB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(cB+-1) {
		goto be
	}
	ec = *(*float64)(unsafe.Add(a, uint32(l8)))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) != 1 {
		goto l
	}
bf:
	cI = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(cI+-1) {
		goto bg
	}
	ee = *(*float64)(unsafe.Add(a, uint32(l9)))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) != 1 {
		goto m
	}
n:
	cP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(cP+-1) {
		goto bh
	}
	eg = *(*float64)(unsafe.Add(a, uint32(l6)))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) == 1 {
		goto Q
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto E
aX:
	if cA == 0 {
		goto J
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hB
	eP = Fn10003(m, b+2288)
	a = m.M
	if eP == 0 {
		goto J
	}
	goto I
l:
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hF
	aO = 0
	m6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hG == 7 {
		goto bi
	}
	g = aO
bj:
	if g == 0 {
		h = aO
		goto bk
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = eR
bk:
	if h == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[21])))
	if int32(uint32(aa)>>16) != h {
		goto R
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aP = c + eS
	aQ = aa & 65535
	aR = aQ << 3
	hH = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hH
	m7 = *(*float64)(unsafe.Add(a, uint32(aP+aR+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = m7
bl:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cD
	cE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(l1)
	aS = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(aS)
	aT = c + aS
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+944)))
	m8 = *(*float64)(unsafe.Add(a, uint32(aT)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cF
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hK
	Fn10157(m, b+2912, b+2096, 275520, 3156000)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hM
	aU = 0
	m9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hN == 7 {
		goto bm
	}
	i = aU
bn:
	if i == 0 {
		j = aU
		goto bo
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = eV
bo:
	if j == 0 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[22])))
	if int32(uint32(ab)>>16) != j {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aV = c + eW
	aW = ab & 65535
	aX = aW << 3
	hO = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hO
	na = *(*float64)(unsafe.Add(a, uint32(aV+aX+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = na
bp:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cG
	Fn10157(m, b+2864, b+2064, 245552, 3156144)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hT
	Fn9876(m, b+2816, b+2048, b+2032, b+2016, b+2000)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto n
be:
	if cB == 0 {
		goto l
	}
	hC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hD
	eQ = Fn10003(m, b+2272)
	a = m.M
	if eQ != 0 {
		goto bf
	}
	goto l
bi:
	g = base.I32_trunc_sat_f64_u(m6)
	goto bj
R:
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hJ
	Fn9162(m, b+2816, b+2112, 245448, 3155928)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto bl
bm:
	i = base.I32_trunc_sat_f64_u(m9)
	goto bn
S:
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hQ
	Fn9162(m, b+2816, b+2080, 245536, 3156072)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto bp
m:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h2
	aY = 0
	nb = *(*float64)(unsafe.Add(a, uint32(l2)))
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h3 == 7 {
		goto bq
	}
	k = aY
br:
	if k == 0 {
		l = aY
		goto bs
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = e1
bs:
	if l == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[23])))
	if int32(uint32(ac)>>16) != l {
		goto T
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aZ = c + e2
	a0 = ac & 65535
	a1 = a0 << 3
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h4
	nc = *(*float64)(unsafe.Add(a, uint32(aZ+a1+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nc
bt:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cK
	cL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(l1)
	a2 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(a2)
	a3 = c + a2
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+944)))
	nd = *(*float64)(unsafe.Add(a, uint32(a3)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cM
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h7
	Fn10157(m, b+2912, b+2224, 275496, 3156288)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h9
	a4 = 0
	ne = *(*float64)(unsafe.Add(a, uint32(l2)))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ia == 7 {
		goto bu
	}
	n = a4
bv:
	if n == 0 {
		o = a4
		goto bw
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = e5
bw:
	if o == 0 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[24])))
	if int32(uint32(ad)>>16) != o {
		goto U
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	a5 = c + e6
	a6 = ad & 65535
	a7 = a6 << 3
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ib
	nf = *(*float64)(unsafe.Add(a, uint32(a5+a7+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nf
bx:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cN
	Fn10157(m, b+2864, b+2192, 245552, 3156432)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ih
	Fn9876(m, b+2816, b+2176, b+2160, b+2144, b+2128)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto n
bg:
	if cI == 0 {
		goto m
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = h0
	e0 = Fn10003(m, b+2256)
	a = m.M
	if e0 != 0 {
		goto n
	}
	goto m
bq:
	k = base.I32_trunc_sat_f64_u(nb)
	goto br
T:
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h6
	Fn9162(m, b+2816, b+2240, 245448, 3156216)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bt
bu:
	n = base.I32_trunc_sat_f64_u(ne)
	goto bv
U:
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = id
	Fn9162(m, b+2816, b+2208, 245536, 3156360)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto bx
Q:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iq
	a8 = 0
	ng = *(*float64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ir == 7 {
		goto by
	}
	p = a8
bz:
	if p == 0 {
		q = a8
		goto bA
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = fb
bA:
	if q == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[25])))
	if int32(uint32(ae)>>16) != q {
		goto V
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a9 = c + fc
	ba = ae & 65535
	bb = ba << 3
	is = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = is
	nh = *(*float64)(unsafe.Add(a, uint32(a9+bb+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nh
bB:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cR
	cS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(l1)
	bc = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(bc)
	bd = c + bc
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+944)))
	ni = *(*float64)(unsafe.Add(a, uint32(bd)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cT
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iv
	Fn10157(m, b+2816, b+1952, 275552, 3156576)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cV
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iy
	iA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iB
	Fn9876(m, b+2816, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto o
bh:
	if cP == 0 {
		goto o
	}
	in = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = io
	fa = Fn10003(m, b+1984)
	a = m.M
	if fa == 0 {
		goto o
	}
	goto Q
by:
	p = base.I32_trunc_sat_f64_u(ng)
	goto bz
V:
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iu
	Fn9162(m, b+2816, b+1968, 245448, 3156504)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto bB
j:
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iF
	be = 0
	nj = *(*float64)(unsafe.Add(a, uint32(l2)))
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iG == 7 {
		goto bC
	}
	r = be
bD:
	if r == 0 {
		s = be
		goto bE
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = fh
bE:
	if s == 0 {
		goto W
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[26])))
	if int32(uint32(af)>>16) != s {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bf = c + fi
	bg = af & 65535
	bh = bg << 3
	iH = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iH
	nk = *(*float64)(unsafe.Add(a, uint32(bf+bh+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nk
bF:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cY
	cZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(l1)
	bi = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(bi)
	bj = c + bi
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+944)))
	nl = *(*float64)(unsafe.Add(a, uint32(bj)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c0
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iK
	Fn10157(m, b+2912, b+1840, 276120, 3156720)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iM
	bk = 0
	nm = *(*float64)(unsafe.Add(a, uint32(l2)))
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iN == 7 {
		goto bG
	}
	t = bk
bH:
	if t == 0 {
		u = bk
		goto bI
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = fl
bI:
	if u == 0 {
		goto X
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[27])))
	if int32(uint32(ag)>>16) != u {
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bl = c + fm
	bm = ag & 65535
	bn = bm << 3
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iO
	nn = *(*float64)(unsafe.Add(a, uint32(bl+bn+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nn
bJ:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c1
	Fn10157(m, b+2864, b+1808, 245552, 3156864)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iT
	Fn9876(m, b+2816, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto K
aY:
	if cW == 0 {
		goto j
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iD
	fg = Fn10003(m, b+1872)
	a = m.M
	if fg != 0 {
		goto K
	}
	goto j
bC:
	r = base.I32_trunc_sat_f64_u(nj)
	goto bD
W:
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iJ
	Fn9162(m, b+2816, b+1856, 245448, 3156648)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto bF
bG:
	t = base.I32_trunc_sat_f64_u(nm)
	goto bH
X:
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iQ
	Fn9162(m, b+2816, b+1824, 245536, 3156792)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto bJ
a0:
	v = base.I32_trunc_sat_f64_u(np)
	goto a1
M:
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = i4
	Fn9162(m, b+2816, b+1728, 227976, 3156936)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto a3
N:
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jc
	bs = 0
	nr = *(*float64)(unsafe.Add(a, uint32(l2)))
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jd == 7 {
		goto bK
	}
	x = bs
bL:
	if x == 0 {
		y = bs
		goto bM
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fv
bM:
	if y == 0 {
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[28])))
	if int32(uint32(ai)>>16) != y {
		goto Y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bt = c + fw
	bu = ai & 65535
	bv = bu << 3
	je = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = je
	ns = *(*float64)(unsafe.Add(a, uint32(bt+bv+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = ns
bN:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c6
	c7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(l1)
	bw = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(bw)
	bx = c + bw
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+944)))
	nt = *(*float64)(unsafe.Add(a, uint32(bx)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c8
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jh
	Fn10157(m, b+2816, b+1632, 275752, 3157080)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = da
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jk
	jm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jn
	Fn9876(m, b+2816, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto k
a4:
	if c4 == 0 {
		goto k
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ja
	fu = Fn10003(m, b+1664)
	a = m.M
	if fu == 0 {
		goto k
	}
	goto N
bK:
	x = base.I32_trunc_sat_f64_u(nr)
	goto bL
Y:
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jg
	Fn9162(m, b+2816, b+1648, 245448, 3157008)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto bN
a5:
	z = base.I32_trunc_sat_f64_u(nu)
	goto a6
O:
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jt
	Fn9162(m, b+2816, b+1552, 277048, 3157152)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto a8
a9:
	Fn10017(m, 42, 96824)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	B = base.I32_trunc_sat_f64_u(nw)
	goto bb
P:
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jH
	Fn9162(m, b+2816, b+1472, 245008, 3157296)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bd
ak:
	D = base.I32_trunc_sat_f64_u(ny)
	goto al
v:
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jR
	Fn9162(m, b+2816, b+1392, 278664, 3157368)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto an
p:
	mc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = md
	gO = Fn10129(m, b+384, 127168, 4)
	a = m.M
	if gO != 0 {
		goto bO
	}
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mf
	Fn10155(m, b+2816, b+368, 227976, 3159096, 1)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dR
	mg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mh
	Fn9881(m, b+2816, b+352, b+336)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
bO:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dT
	dU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dU
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dU
	Fn9166(m, b+2816, b+320, 139872, b+304, 3159168, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ml
	ca = 0
	nN = *(*float64)(unsafe.Add(a, uint32(l2)))
	mm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mm == 7 {
		goto bP
	}
	S = ca
bQ:
	if S == 0 {
		T = ca
		goto bR
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = gS
bR:
	if T == 0 {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[29])))
	if int32(uint32(as)>>16) != T {
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	cb = c + gT
	cc = as & 65535
	cd = cc << 3
	mn = int64(*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mn
	nO = *(*float64)(unsafe.Add(a, uint32(cb+cd+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nO
bS:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aG
	dV = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dV
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	mq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mq
	Fn9870(m, b+2592, b+272, b+256, b+240)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(dX+-1) {
		goto bT
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto aa
	}
q:
	mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = mv
	ce = 0
	nP = *(*float64)(unsafe.Add(a, uint32(l2)))
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mw == 7 {
		goto bU
	}
	U = ce
bV:
	if U == 0 {
		V = ce
		goto bW
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = gX
bW:
	if V == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[30])))
	if int32(uint32(at)>>16) != V {
		goto ab
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cf = c + gY
	cg = at & 65535
	ch = cg << 3
	mx = int64(*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mx
	nQ = *(*float64)(unsafe.Add(a, uint32(cf+ch+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nQ
bX:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dY
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mB
	Fn9881(m, b+2816, b+192, b+176)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = mD
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if g1 == 0 {
		goto aT
	}
	mE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mH
	Fn9166(m, b+2816, b+160, 3152, b+144, 3159384, 1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mN
	Fn9166(m, b+2816, b+128, 153424, b+112, 3159456, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = mP
	goto b
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 96824)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	en = base.F64_convert_i32_u(base.B2i32(Y != 7) | base.B2i32(base.I32_trunc_sat_f64_u(em) != 0))
	goto ar
c:
	dk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dk
	dl = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dl
	km = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dk
	Fn9906(m, b+2656, b+1168, b+1152)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(dm+-1) {
		goto bY
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) == 1 {
		goto d
	}
	goto p
at:
	if dj == 0 {
		goto c
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kl
	fY = Fn10003(m, b+1184)
	a = m.M
	if fY != 0 {
		goto d
	}
	goto c
bY:
	if dm == 0 {
		goto p
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kp
	f0 = Fn10003(m, b+1136)
	a = m.M
	if f0 == 0 {
		goto p
	}
	goto d
av:
	F = base.I32_trunc_sat_f64_u(nA)
	goto aw
x:
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kz
	Fn9162(m, b+2816, b+1088, 227976, 3157800)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto ay
y:
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kH
	bO = 0
	nC = *(*float64)(unsafe.Add(a, uint32(l2)))
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kI == 7 {
		goto bZ
	}
	H = bO
b0:
	if H == 0 {
		I = bO
		goto b1
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = f7
b1:
	if I == 0 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[31])))
	if int32(uint32(an)>>16) != I {
		goto ac
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bP = c + f8
	bQ = an & 65535
	bR = bQ << 3
	kJ = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kJ
	nD = *(*float64)(unsafe.Add(a, uint32(bP+bR+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nD
b2:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dq
	kM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kN
	Fn10157(m, b+2816, b+992, 128032, 3157944)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	Fn10157(m, b+2944, b+976, 128016, 3158016)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kR = *(*int64)(unsafe.Add(a, uint32(l2)))
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kQ
	Fn9870(m, b+2816, b+960, b+944, b+928)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto e
az:
	if dp == 0 {
		goto e
	}
	kE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kF
	f6 = Fn10003(m, b+1024)
	a = m.M
	if f6 == 0 {
		goto e
	}
	goto y
bZ:
	H = base.I32_trunc_sat_f64_u(nC)
	goto b0
ac:
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kL
	Fn9162(m, b+2816, b+1008, 227976, 3157872)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto b2
aA:
	J = base.I32_trunc_sat_f64_u(nE)
	goto aB
z:
	k0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k1
	Fn9162(m, b+2816, b+912, 278768, 3158088)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto aD
aE:
	L = base.I32_trunc_sat_f64_u(nG)
	goto aF
A:
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k7
	Fn9162(m, b+2816, b+896, 269176, 3158160)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto aH
aL:
	O = base.I32_trunc_sat_f64_u(nI)
	goto aM
B:
	ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lz
	Fn9162(m, b+2816, b+688, 278936, 3158448)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto aO
f:
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lH
	Fn10157(m, b+2816, b+608, 130592, 3158520)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dB
	Fn10157(m, b+2816, b+592, 368, 3158592)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dD
	gz = Fn10129(m, b+576, 80, 11)
	a = m.M
	if gz == 0 {
		goto b
	}
	lI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lJ
	Fn10157(m, b+2816, b+560, 3152, 3158664)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dF
	Fn10157(m, b+2816, b+544, 111704, 3158736)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aF
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = lK
	if 1 < uint64(aF+-1) {
		goto b3
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto ad
	}
	goto b
aP:
	if dA == 0 {
		goto f
	}
	lE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lF
	gw = Fn10003(m, b+624)
	a = m.M
	if gw != 0 {
		goto b
	}
	goto f
ad:
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lO
	b4 = 0
	nK = *(*float64)(unsafe.Add(a, uint32(l2)))
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lP == 7 {
		goto b4
	}
	Q = b4
b5:
	if Q == 0 {
		R = b4
		goto b6
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = gD
b6:
	if R == 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[32])))
	if int32(uint32(ar)>>16) != R {
		goto ae
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	b5 = c + gE
	b6 = ar & 65535
	b7 = b6 << 3
	lQ = int64(*(*uint8)(unsafe.Add(a, uint32(b5+b6+b7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lQ
	nL = *(*float64)(unsafe.Add(a, uint32(b5+b7+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = nL
b7:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dI
	dJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(l1)
	b8 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(b8)
	b9 = c + b8
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+944)))
	nM = *(*float64)(unsafe.Add(a, uint32(b9)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dK
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lT
	Fn10157(m, b+2816, b+496, 275808, 3158880)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dL
	lU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lV
	Fn10157(m, b+2816, b+480, 3152, 3158952)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dN
	Fn10157(m, b+2816, b+464, 111704, 3159024)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dQ
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mb
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dP
	Fn9876(m, b+2816, b+448, b+432, b+416, b+400)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto b
b3:
	if aF == 0 {
		goto b
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lM
	gC = Fn10003(m, b+528)
	a = m.M
	if gC == 0 {
		goto b
	}
	goto ad
b4:
	Q = base.I32_trunc_sat_f64_u(nK)
	goto b5
ae:
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lS
	Fn9162(m, b+2816, b+512, 245448, 3158808)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto b7
bP:
	S = base.I32_trunc_sat_f64_u(nN)
	goto bQ
Z:
	mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mp
	Fn9162(m, b+2816, b+288, 264544, 3159240)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto bS
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 4607182418800017408
	goto q
bT:
	if dX == 0 {
		goto q
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mt
	gW = Fn10003(m, b+224)
	a = m.M
	if gW == 0 {
		goto q
	}
	goto aa
bU:
	U = base.I32_trunc_sat_f64_u(nP)
	goto bV
ab:
	my = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mz
	Fn9162(m, b+2816, b+208, 277016, 3159312)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto bX
aQ:
	W = base.I32_trunc_sat_f64_u(nR)
	goto aR
C:
	mY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mZ
	Fn9162(m, b+2816, b+64, 245008, 3159600)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eu, b, ev, ew, a1, c, i, ex, j, an, ey, a2, a3, a4, ez, eA int32
	var a5, k, eB, l, ao, eC, a6, a7, a8, eD, eE, a9, n, eF, o, ap int32
	var eG, ba, bb, bc, eH, eI, bd, p, eJ, q, aq, eK, be, bf, bg, eL int32
	var eM, eN, eO, eP, eQ, ar, eR, eS, eT, eU, eV, e, r, s, bh, bi int32
	var eW, bj, t, eX, u, as, eY, bk, bl, bm, eZ, e0, e1, e2, e3, e4 int32
	var e5, bn, v, e6, w, at, e7, bo, bp, bq, e8, br, x, e9, y, au int32
	var fa, bs, bt, bu, fb, fc, fd, fe, ff, bv, z, fg, A, av, fh, bw int32
	var bx, by, fi, fj, fk, fl, fm, aw, fn, fo, fp, fq, fr, bz, B, fs int32
	var C, ax, ft, bA, bB, bC, fu, fv, bD, D, fw, E, ay, fx, bE, bF int32
	var bG, fy, bH, F, fz, G, az, fA, bI, bJ, bK, fB, fC, fD, fE, bL int32
	var H, fF, I, aA, fG, bM, bN, bO, fH, fI, fJ, bP, J, fK, K, aB int32
	var fL, bQ, bR, bS, fM, fN, bT, aC, fO, fP, f, g, bU, L, fQ, N int32
	var aD, fR, bV, bW, bX, fS, bY, bZ, O, fT, P, aE, fU, b0, b1, b2 int32
	var fV, fW, fX, fY, b3, fZ, f0, f1, b4, f2, f3, f4, b5, Q, f5, R int32
	var aF, f6, b6, b7, b8, f7, f8, b9, S, f9, T, aG, ga, ca, cb, cc int32
	var gb, gc, gd, ge, cd, U, gf, V, aH, gg, ce, cf, cg, gh, gi, gj int32
	var gk, ch, gl, gm, gn, ci, W, gp, X, aI, gq, cj, ck, cl, gr, gs int32
	var gt, gu, cm, gv, gw, gx, cn, Y, gy, Z, aJ, gz, co, cp, cq, gA int32
	var gB, gC, gD, gE, cr, aa, gF, ab, aK, gG, cs, ct, cu, gH, gI, gJ int32
	var ac, ad, cv, gK, gL, cw, ae, gM, af, aL, gN, cx, cy, cz, gO, gP int32
	var gQ, ag, gR, cA, cB, ah, gS, ai, aM, gT, cC, cD, cE, gU, cF, aj int32
	var gV, ak, aN, gW, cG, cH, cI, gX, gY, gZ, g0 int32
	var d, g1, g2, g3, g4, cJ, g5, cK, g6, g7, cL, g8, g9, ha, hb, cM int64
	var cN, cO, cP, hc, hd, he, hf, cQ, cR, cS, cT, cU, hg, hh, hi, hj int64
	var hk, cV, hl, cW, hm, hn, cX, cY, ho, hp, hq, hr, hs, cZ, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, c0, hD, hE, c1, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, c2, c3, c4, c5, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, c6, c7 int64
	var h9, ia, ib, ic, c8, c9, id, ie, ig, ih, ii, ij, da, al, ik, il int64
	var im, db, in, io, ip, iq, ir, is, dc, it, dd, iu, iv, de, df, iw int64
	var ix, iy, iz, iA, dg, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, dh int64
	var iL, iM, di, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, dj, iX, iY int64
	var iZ, i0, dk, i1, dl, i2, i3, dm, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc, jd, dn, do, dp, dq, je, jf, jg, jh, aO, ji, dr, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, ds, dt, du int64
	var dv, jz, jA, jB, jC, jD, jE, dw, dx, aP, jF, dy, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, dz, jO, jP, jQ, jR, jS, h, dA, jT, jU, jV, jW int64
	var dB, dC, dD, dE, aQ, dF, jX, jY, dG, dH, jZ, j0, j1, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, dI, ke, kf, kg, kh, ki, kj int64
	var dJ, dK, dL, kk, kl, km, kn, ko, dM, dN, kp, kq, kr, ks, kt, ku int64
	var kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, dO, dP, dQ, dR, kF, kG int64
	var dS, kH, kI, kJ, kK, kL, kM, kN, kO, dT, dU, dV, dW, aR, dX, kP int64
	var kQ, dY, dZ, d0, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int64
	var k3, k4, k5, k6, k7, k8, k9, la, aS, aT, d1, d2, lb, lc, d3, d4 int64
	var am, ld, le, d5, lf, lg, lh, li, lj, lk, ll, lm, d6, d7, d8, ln int64
	var d9, ea, lo, lp, lq, lr, ls, lt, lu, lv, eb, lw, aU, lx, ec, ly int64
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP, ed, ee, ef, eg, aV, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ int64
	var eh, ei, ej, ek, l4, l5, l6, l7, l8, l9, ma, mb, mc int64
	var md, me, mf, mg, mh, mi, mj, mk, ml, mm, aW, mn, aX, mo, mp, mq float64
	var mr, ms, mt, mu, mv, mw, mx, el, em, my, mz, mA, aY, mB, en, mC float64
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, eo, ep, mO, mP, mQ float64
	var mR, mS, mT, mU, mV, aZ, eq, er, mW, mX, mY, mZ, m0, m1, m2, m3 float64
	var m4, m5, m6, m7, m8, m9, na, es, et, nb, nc, nd, ne, nf, ng, nh float64
	var a0, ni, nj, nk, nl, nm float64
	eu = m.G0
	b = eu - 4992
	m.G0 = b
	if 33030144 <= uint32(b+2928) {
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ev-(b+2928)) < 131073 {
		goto k
	}
	Fn8678(m, b+2928)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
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
	a1 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	md = *(*float64)(unsafe.Add(a, uint32(l2)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g1 == 7 {
		goto ab
	}
	i = a1
ac:
	if i == 0 {
		j = a1
		goto ad
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ex
ad:
	if j == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[33])))
	if int32(uint32(an)>>16) != j {
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	a2 = c + ey
	a3 = an & 65535
	a4 = a3 << 3
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g2
	me = *(*float64)(unsafe.Add(a, uint32(a2+a4+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = me
ae:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cJ
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = g5
	if base.I32_wrap_i64(cJ) == 0 {
		goto af
	}
	cK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cK
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g7
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cK
	Fn9166(m, b+2896, b+2160, 263592, b+2144, 3065424, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 0
	a5 = 0
	mf = *(*float64)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g8 == 7 {
		goto ag
	}
	k = a5
ah:
	if k == 0 {
		l = a5
		goto ai
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = eB
ai:
	if l == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[36])))
	if int32(uint32(ao)>>16) != l {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a6 = c + eC
	a7 = ao & 65535
	a8 = a7 << 3
	g9 = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = g9
	mg = *(*float64)(unsafe.Add(a, uint32(a6+a8+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mg
aj:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cM
	Fn10157(m, b+4976, b+2112, 125312, 3065568)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cO
	a9 = 0
	mh = *(*float64)(unsafe.Add(a, uint32(l2)))
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hc == 7 {
		goto ak
	}
	n = a9
al:
	if n == 0 {
		o = a9
		goto am
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = eF
am:
	if o == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[37])))
	if int32(uint32(ap)>>16) != o {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ba = c + eG
	bb = ap & 65535
	bc = bb << 3
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hd
	mi = *(*float64)(unsafe.Add(a, uint32(ba+bc+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mi
an:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cQ
	Fn10157(m, b+4976, b+2080, 125312, 3065712)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cS
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cU
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hg
	if base.I32_wrap_i64(cU) != 0 {
		goto ao
	}
	mj = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.I32_trunc_sat_f64_u(mj) == 0 {
		goto ap
	}
ao:
	bd = 0
	mk = *(*float64)(unsafe.Add(a, uint32(l2)))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hh == 7 {
		goto aq
	}
	p = bd
ar:
	if p == 0 {
		q = bd
		goto as
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = eJ
as:
	if q == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[38])))
	if int32(uint32(aq)>>16) != q {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	be = c + eK
	bf = aq & 65535
	bg = bf << 3
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hi
	ml = *(*float64)(unsafe.Add(a, uint32(be+bg+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ml
at:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cV
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hl
	if base.I32_wrap_i64(cV) == 0 {
		goto au
	}
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cW
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hn
	cX = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cW
	Fn8916(m, b+2816, b+2048, b+2032, 1558171334, 3065856)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 4679239875398991872
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cY
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ho != cY {
		goto av
	}
	mm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_le(mm, float64(65535)) == 0 {
		goto p
	}
aw:
	aW = float64(1)
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = aW
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	ar = base.I32_wrap_i64(cZ)
	if ar == 58 {
		goto q
	}
	if ar == 195 {
		goto q
	}
	if ar != 67 {
		goto ay
	}
q:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hw
	Fn9281(m, b+2768, b+1984, b+1968)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
r:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if eT != 58 {
		goto az
	}
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c0
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hE
	c1 = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c0
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hG
	Fn9241(m, b+2752, b+1888, b+1872, 1558171334, b+1856, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
aA:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hO
ap:
	e = c + l1
	r = e + 480
	s = e + 472
	bh = e + 736
	bi = e + 728
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	aX = base.F64_convert_i32_u(l1)
f:
	bj = 0
	mo = *(*float64)(unsafe.Add(a, uint32(l2)))
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hP == 7 {
		goto aB
	}
	t = bj
aC:
	if t == 0 {
		u = bj
		goto aD
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = eX
aD:
	if u == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+3066000+u<<2&28)))
	if int32(uint32(as)>>16) != u {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bk = c + eY
	bl = as & 65535
	bm = bl << 3
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = hQ
	mp = *(*float64)(unsafe.Add(a, uint32(bk+bm+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mp
aE:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c2
	Fn10157(m, b+4976, b+1824, 125312, 3066072)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c4
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e1 != 72 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	mq = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mq))))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(e2)
aG:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if hX != 1 {
		goto t
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if hY != 1 {
		goto t
	}
	mr = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ms = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_lt(mr, ms) != 0 {
		goto u
	}
c:
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if aV&-129 != 67 {
		goto aH
	}
	ag = -32
aI:
	gR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	if gR != base.I32_trunc_sat_f64_u(a0) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[40]))) = 0
aJ:
	cA = ag + 4
	if cA != 0 {
		ag = cA
		goto aI
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = a0
	cB = 0
	ni = *(*float64)(unsafe.Add(a, uint32(l2)))
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lQ == 7 {
		goto aK
	}
	ah = cB
aL:
	if ah == 0 {
		ai = cB
		goto aM
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah)+6)))
	ai = gS
aM:
	if ai == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[41])))
	if int32(uint32(aM)>>16) != ai {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c+ah)+12))
	cC = c + gT
	cD = aM & 65535
	cE = cD << 3
	lR = int64(*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lR
	nj = *(*float64)(unsafe.Add(a, uint32(cC+cE+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = nj
aN:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = lV
	cF = 0
	nk = *(*float64)(unsafe.Add(a, uint32(l2)))
	lW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lW == 7 {
		goto aO
	}
	aj = cF
aP:
	if aj == 0 {
		ak = cF
		goto aQ
	}
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj)+6)))
	ak = gV
aQ:
	if ak == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+ak<<2&28)+uint32(_consts[42])))
	if int32(uint32(aN)>>16) != ak {
		goto w
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c+aj)+12))
	cG = c + gW
	cH = aN & 65535
	cI = cH << 3
	lX = int64(*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lX
	nl = *(*float64)(unsafe.Add(a, uint32(cG+cI+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = nl
aR:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eh
	Fn10157(m, b+4976, b+1344, 125312, 3068664)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ek
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ej
	Fn9874(m, b+2784, b+1328, b+1312, b+1296)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if aV != 1 {
		goto x
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if l8 != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	nm = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(a0, nm)
y:
	m.G0 = b + 4992
	return
a:
	return
ab:
	i = base.I32_trunc_sat_f64_u(md)
	goto ac
l:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g4
	Fn9162(m, b+4976, b+2176, 245536, 3065352)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto ae
au:
	Fn10017(m, 42, 96824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	k = base.I32_trunc_sat_f64_u(mf)
	goto ah
m:
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hb
	Fn9162(m, b+4976, b+2128, 245536, 3065496)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto aj
ak:
	n = base.I32_trunc_sat_f64_u(mh)
	goto al
n:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hf
	Fn9162(m, b+4976, b+2096, 245536, 3065640)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto an
aq:
	p = base.I32_trunc_sat_f64_u(mk)
	goto ar
o:
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hk
	Fn9162(m, b+4976, b+2064, 245536, 3065784)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto at
p:
	aW = float64(2)
	goto ax
av:
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hs
	eN = Fn10149(m, b+2016, b+2000)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN < 1 {
		goto aw
	}
	goto p
ay:
	if cZ == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
		mn = *(*float64)(unsafe.Add(a, uint32(b)+2816))
		*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_add(mn, aW)
		goto r
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hA
	Fn9558(m, b+4976, b+1952, b+1936)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hC
	goto r
az:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hK
	Fn9166(m, b+4976, b+1920, 125312, b+1904, 3065928, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hM
	goto aA
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	t = base.I32_trunc_sat_f64_u(mo)
	goto aC
s:
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hS
	Fn9162(m, b+4976, b+1840, 245536, 3066000)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto aE
aF:
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hU
	Fn9872(m, b+4976, b+1808)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hW
	goto aG
u:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h4
	bn = 0
	mt = *(*float64)(unsafe.Add(a, uint32(l2)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h5 == 7 {
		goto aT
	}
	v = bn
aU:
	if v == 0 {
		w = bn
		goto aV
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = e6
aV:
	if w == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+3066144+w<<2&28)))
	if int32(uint32(at)>>16) != w {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bo = c + e7
	bp = at & 65535
	bq = bp << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = h6
	mu = *(*float64)(unsafe.Add(a, uint32(bo+bq+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mu
aW:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c6
	br = 0
	mv = *(*float64)(unsafe.Add(a, uint32(l2)))
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h9 == 7 {
		goto aX
	}
	x = br
aY:
	if x == 0 {
		y = br
		goto aZ
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = e9
aZ:
	if y == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+3066216+y<<2&28)))
	if int32(uint32(au)>>16) != y {
		goto A
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bs = c + fa
	bt = au & 65535
	bu = bt << 3
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ia
	mw = *(*float64)(unsafe.Add(a, uint32(bs+bu+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mw
a0:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c8
	Fn10157(m, b+2720, b+1728, 125312, 3066288)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ig
	Fn9870(m, b+2800, b+1712, b+1696, b+1680)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = aX
	da = int64(*(*uint8)(unsafe.Add(a, uint32(bh))))
	mx = *(*float64)(unsafe.Add(a, uint32(bi)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = mx
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = al
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = im
	Fn9870(m, b+2368, b+1664, b+1648, b+1632)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(db+-1) {
		goto a1
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto B
	}
C:
	en = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if dj != 1 {
		goto a2
	}
	if base.F64_ne(en, float64(92)) != 0 {
		goto c
	}
a3:
	bz = 0
	mC = *(*float64)(unsafe.Add(a, uint32(l2)))
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iX == 7 {
		goto a4
	}
	B = bz
a5:
	if B == 0 {
		C = bz
		goto a6
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = fs
a6:
	if C == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+3066576+C<<2&28)))
	if int32(uint32(ax)>>16) != C {
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bA = c + ft
	bB = ax & 65535
	bC = bB << 3
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = iY
	mD = *(*float64)(unsafe.Add(a, uint32(bA+bC+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mD
a7:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dk
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = i1
	if base.I32_wrap_i64(dk) == 0 {
		goto a8
	}
	dl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dl
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i3
	dm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dl
	Fn9166(m, b+2736, b+1232, 263592, b+1216, 3066648, 1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bD = 0
	mE = *(*float64)(unsafe.Add(a, uint32(l2)))
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i4 == 7 {
		goto a9
	}
	D = bD
ba:
	if D == 0 {
		E = bD
		goto bb
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = fw
bb:
	if E == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+3066720+E<<2&28)))
	if int32(uint32(ay)>>16) != E {
		goto E
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bE = c + fx
	bF = ay & 65535
	bG = bF << 3
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = i5
	mF = *(*float64)(unsafe.Add(a, uint32(bE+bG+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mF
bc:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = i9
	bH = 0
	mG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ja == 7 {
		goto bd
	}
	F = bH
be:
	if F == 0 {
		G = bH
		goto bf
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = fz
bf:
	if G == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+3066792+G<<2&28)))
	if int32(uint32(az)>>16) != G {
		goto F
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bI = c + fA
	bJ = az & 65535
	bK = bJ << 3
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jb
	mH = *(*float64)(unsafe.Add(a, uint32(bI+bK+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mH
bg:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dn
	Fn10157(m, b+4976, b+1168, 125312, 3066864)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dq
	je = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dp
	Fn9874(m, b+4976, b+1152, b+1136, b+1120)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aO
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ji
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if dr&4294967167 != 67 {
		goto bh
	}
	if aO&4294967167 != 67 {
		goto g
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jm
	Fn10122(m, b+2688, b+1072, b+1056)
	a = m.M
G:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ju
	bL = 0
	mK = *(*float64)(unsafe.Add(a, uint32(l2)))
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jv == 7 {
		goto bi
	}
	H = bL
bj:
	if H == 0 {
		I = bL
		goto bk
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = fF
bk:
	if I == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+3066936+I<<2&28)))
	if int32(uint32(aA)>>16) != I {
		goto H
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bM = c + fG
	bN = aA & 65535
	bO = bN << 3
	jw = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jw
	mL = *(*float64)(unsafe.Add(a, uint32(bM+bO+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mL
bl:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ds
	Fn10157(m, b+4976, b+1024, 263688, 3067008)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = du
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jA
	Fn9881(m, b+2672, b+1008, b+992)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bP = 0
	mM = *(*float64)(unsafe.Add(a, uint32(l2)))
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jB == 7 {
		goto bm
	}
	J = bP
bn:
	if J == 0 {
		K = bP
		goto bo
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = fK
bo:
	if K == 0 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+3067080+K<<2&28)))
	if int32(uint32(aB)>>16) != K {
		goto I
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bQ = c + fL
	bR = aB & 65535
	bS = bR << 3
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jC
	mN = *(*float64)(unsafe.Add(a, uint32(bQ+bS+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mN
bp:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dw
	Fn10157(m, b+4976, b+960, 125312, 3067152)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aP
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jF
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	eo = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if aP != 1 {
		goto bq
	}
	if dy != 1 {
		goto b
	}
	if base.F64_ne(ep, eo) != 0 {
		goto b
	}
	f = s
	g = r
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = aX
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	mO = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dz
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jO
	bU = 0
	mP = *(*float64)(unsafe.Add(a, uint32(l2)))
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jP == 7 {
		goto br
	}
	L = bU
bs:
	if L == 0 {
		N = bU
		goto bt
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = fQ
bt:
	if N == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+3067224+N<<2&28)))
	if int32(uint32(aD)>>16) != N {
		goto J
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bV = c + fR
	bW = aD & 65535
	bX = bW << 3
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jQ
	mQ = *(*float64)(unsafe.Add(a, uint32(bV+bX+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mQ
bu:
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	if h == 0 {
		goto K
	}
	mR = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	bY = base.I32_trunc_sat_f64_u(mR)
	if h != 7 {
		goto bv
	}
	if bY == 0 {
		goto K
	}
bv:
	bZ = 0
	mS = *(*float64)(unsafe.Add(a, uint32(l2)))
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jT == 7 {
		goto bw
	}
	O = bZ
bx:
	if O == 0 {
		P = bZ
		goto by
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = fT
by:
	if P == 0 {
		goto L
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+3067296+P<<2&28)))
	if int32(uint32(aE)>>16) != P {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	b0 = c + fU
	b1 = aE & 65535
	b2 = b1 << 3
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jU
	mT = *(*float64)(unsafe.Add(a, uint32(b0+b2+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mT
bz:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dB
	Fn10157(m, b+4976, b+848, 125312, 3067368)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dD
	Fn9067(m, b+4976, b+832)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aQ
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dF
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aQ
	if base.I32_wrap_i64(aQ) != 4 {
		goto bA
	}
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dG
	dH = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dG
	Fn9085(m, b+2608, b+816)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	b3 = base.B2i32(jZ == 1)
bB:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if j0 != 1 {
		goto M
	}
	if b3 == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	mU = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	mV = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_add(mU, mV)
bC:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if f0 == 0 {
		goto bD
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j8
	Fn9166(m, b+2576, b+768, 125312, b+752, 3067440, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) != 195 {
		goto e
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if j9 != 1 {
		goto e
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto e
	}
	b4 = c + bY
	f2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if base.F64_lt(aZ, base.F64_convert_i32_s(f2)) == 0 {
		goto e
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(aZ))+4)))
	er = base.F64_convert_i32_u(f3)
bE:
	if base.F64_ne(er, float64(117)) != 0 {
		goto h
	}
bF:
	ci = 0
	m4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kL == 7 {
		goto bG
	}
	W = ci
bH:
	if W == 0 {
		X = ci
		goto bI
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = gp
bI:
	if X == 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+3067944+X<<2&28)))
	if int32(uint32(aI)>>16) != X {
		goto N
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cj = c + gq
	ck = aI & 65535
	cl = ck << 3
	kM = int64(*(*uint8)(unsafe.Add(a, uint32(cj+ck+cl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = kM
	m5 = *(*float64)(unsafe.Add(a, uint32(cj+cl+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = m5
bJ:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dT
	Fn10157(m, b+4976, b+448, 125312, 3068016)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dV
	Fn9067(m, b+4976, b+432)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aR
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dX
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aR
	if base.I32_wrap_i64(aR) != 4 {
		goto bK
	}
	dY = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dY
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	Fn9085(m, b+4976, b+416)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d0
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kR
	cm = base.B2i32(d0 == 1)
bL:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if kS != 1 {
		goto O
	}
	if cm == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_add(m6, m7)
bM:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+2712))
	if gw == 0 {
		goto aS
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k2
	Fn9166(m, b+4976, b+368, 125312, b+352, 3068088, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k6
	cn = 0
	m8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k7 == 7 {
		goto bN
	}
	Y = cn
bO:
	if Y == 0 {
		Z = cn
		goto bP
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = gy
bP:
	if Z == 0 {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+3068160+Z<<2&28)))
	if int32(uint32(aJ)>>16) != Z {
		goto P
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	co = c + gz
	cp = aJ & 65535
	cq = cp << 3
	k8 = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = k8
	m9 = *(*float64)(unsafe.Add(a, uint32(co+cq+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = m9
bQ:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aS
	d1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d1
	d2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	lb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lb
	Fn9870(m, b+2432, b+320, b+304, b+288)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if gC != 7 {
		goto bR
	}
	na = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.I32_trunc_sat_f64_u(na) == 0 {
		goto bS
	}
bR:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d4
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = le
	Fn9870(m, b+2224, b+272, b+256, b+240)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(d5+-1) {
		goto bT
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) != 1 {
		goto i
	}
Q:
	ac = Fn10049(m, eW, 72)
	a = m.M
	ad = c + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac + 16
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lv
	Fn10109(m, ac, cv, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(ac)
	eb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eb
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lw
	Fn9100(m, b+4976, b+96)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aU
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = lx
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if ec&4294967167 != 67 {
		goto bU
	}
	if aU&4294967167 != 67 {
		goto j
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lB
	Fn10122(m, b+4976, b+48, b+32)
	a = m.M
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = lD
R:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = lL
bS:
	cw = 0
	ng = *(*float64)(unsafe.Add(a, uint32(l2)))
	lM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lM == 7 {
		goto bV
	}
	ae = cw
bW:
	if ae == 0 {
		af = cw
		goto bX
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = gM
bX:
	if af == 0 {
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+3068376+af<<2&28)))
	if int32(uint32(aL)>>16) != af {
		goto S
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	cx = c + gN
	cy = aL & 65535
	cz = cy << 3
	lN = int64(*(*uint8)(unsafe.Add(a, uint32(cx+cy+cz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lN
	nh = *(*float64)(unsafe.Add(a, uint32(cx+cz+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = nh
bY:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ee
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed
	Fn10157(m, b+4976, b, 125312, 3068448)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ef
	goto f
t:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h2
	e4 = Fn10149(m, b+1792, b+1776)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 != -1 {
		goto c
	}
	goto u
aT:
	v = base.I32_trunc_sat_f64_u(mt)
	goto aU
z:
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = h8
	Fn9162(m, b+4976, b+1760, 264936, 3066144)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto aW
aX:
	x = base.I32_trunc_sat_f64_u(mv)
	goto aY
A:
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ic
	Fn9162(m, b+4976, b+1744, 245536, 3066216)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto a0
B:
	bv = 0
	my = *(*float64)(unsafe.Add(a, uint32(l2)))
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ip == 7 {
		goto bZ
	}
	z = bv
b0:
	if z == 0 {
		A = bv
		goto b1
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fg
b1:
	if A == 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+3066360+A<<2&28)))
	if int32(uint32(av)>>16) != A {
		goto T
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bw = c + fh
	bx = av & 65535
	by = bx << 3
	iq = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = iq
	mz = *(*float64)(unsafe.Add(a, uint32(bw+by+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mz
b2:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dc
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = it
	if base.I32_wrap_i64(dc) == 0 {
		goto b3
	}
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dd
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iv
	de = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dd
	Fn8916(m, b+2704, b+1584, b+1568, 1558171334, 3066432)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 4679239875398991872
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = df
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if iw != df {
		goto b4
	}
	mA = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.F64_le(mA, float64(65535)) == 0 {
		goto U
	}
b5:
	aY = float64(1)
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = aY
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	aw = base.I32_wrap_i64(dg)
	if aw == 58 {
		goto V
	}
	if aw == 195 {
		goto V
	}
	if aw != 67 {
		goto b7
	}
V:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iE
	Fn9281(m, b+2640, b+1520, b+1504)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
W:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if fp != 58 {
		goto b8
	}
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dh
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iM
	di = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dh
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iO
	Fn9241(m, b+2624, b+1424, b+1408, 1558171334, b+1392, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
b9:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iW
	goto f
a1:
	if db == 0 {
		goto C
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = io
	ff = Fn10003(m, b+1616)
	a = m.M
	if ff == 0 {
		goto C
	}
	goto B
bZ:
	z = base.I32_trunc_sat_f64_u(my)
	goto b0
T:
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = is
	Fn9162(m, b+4976, b+1600, 245536, 3066360)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b2
b3:
	Fn10017(m, 42, 96824)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aY = float64(2)
	goto b6
b4:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iA
	fk = Fn10149(m, b+1552, b+1536)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk < 1 {
		goto b5
	}
	goto U
b7:
	if dg == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
		mB = *(*float64)(unsafe.Add(a, uint32(b)+2704))
		*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_add(mB, aY)
		goto W
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iI
	Fn9558(m, b+4976, b+1488, b+1472)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iK
	goto W
b8:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iS
	Fn9166(m, b+4976, b+1456, 125312, b+1440, 3066504, 1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iU
	goto b9
a2:
	if base.I32_wrap_i64(dj) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(en) != 92 {
		goto c
	}
	goto a3
a4:
	B = base.I32_trunc_sat_f64_u(mC)
	goto a5
D:
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i0
	Fn9162(m, b+4976, b+1248, 245536, 3066576)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto a7
bD:
	Fn10017(m, 42, 96824)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 97192)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	D = base.I32_trunc_sat_f64_u(mE)
	goto ba
E:
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i7
	Fn9162(m, b+4976, b+1200, 45304, 3066720)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto bc
bd:
	F = base.I32_trunc_sat_f64_u(mG)
	goto be
F:
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jd
	Fn9162(m, b+4976, b+1184, 245536, 3066792)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bg
g:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jq
	Fn9559(m, b+4976, b+1104, b+1088)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = js
	goto G
bh:
	if dr != 1 {
		goto g
	}
	if aO != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	mI = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_add(mI, mJ)
	goto G
bi:
	H = base.I32_trunc_sat_f64_u(mK)
	goto bj
H:
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jy
	Fn9162(m, b+4976, b+1040, 245536, 3066936)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto bl
bm:
	J = base.I32_trunc_sat_f64_u(mM)
	goto bn
I:
	jD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jE
	Fn9162(m, b+4976, b+976, 245536, 3067080)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto bp
b:
	f = bi
	g = bh
	goto d
bq:
	bT = base.I32_wrap_i64(dy)
	aC = base.I32_wrap_i64(aP)
	if aC&-129 != 67 {
		goto ca
	}
	if bT&-129 == 67 {
		goto cb
	}
ca:
	if aC != bT {
		goto b
	}
	if aC != 4 {
		goto cc
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jJ
	fO = Fn10146(m, b+944, b+928)
	a = m.M
	if fO != 0 {
		goto b
	}
	f = s
	g = r
	goto d
cb:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jN
	fP = Fn10130(m, b+912, b+896)
	a = m.M
	if fP != 0 {
		f = s
		g = r
		goto d
	}
	goto b
cc:
	if base.I32_trunc_sat_f64_u(ep) != base.I32_trunc_sat_f64_u(eo) {
		goto b
	}
	f = s
	g = r
	goto d
br:
	L = base.I32_trunc_sat_f64_u(mP)
	goto bs
J:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jS
	Fn9162(m, b+4976, b+880, 45304, 3067224)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto bu
bw:
	O = base.I32_trunc_sat_f64_u(mS)
	goto bx
L:
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jW
	Fn9162(m, b+4976, b+864, 245536, 3067296)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto bz
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	b3 = 1
	goto bB
M:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = j4
	Fn9558(m, b+2592, b+800, b+784)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto bC
h:
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kf
	b5 = 0
	mW = *(*float64)(unsafe.Add(a, uint32(l2)))
	kg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kg == 7 {
		goto cd
	}
	Q = b5
ce:
	if Q == 0 {
		R = b5
		goto cf
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = f5
cf:
	if R == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+3067512+R<<2&28)))
	if int32(uint32(aF)>>16) != R {
		goto X
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	b6 = c + f6
	b7 = aF & 65535
	b8 = b7 << 3
	kh = int64(*(*uint8)(unsafe.Add(a, uint32(b6+b7+b8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = kh
	mX = *(*float64)(unsafe.Add(a, uint32(b6+b8+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = mX
cg:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dJ
	mY = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = mY
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dL
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kk
	Fn10157(m, b+2496, b+688, 236264, 3067584)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	b9 = 0
	mZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kl == 7 {
		goto ch
	}
	S = b9
ci:
	if S == 0 {
		T = b9
		goto cj
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = f9
cj:
	if T == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+3067656+T<<2&28)))
	if int32(uint32(aG)>>16) != T {
		goto Y
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	ca = c + ga
	cb = aG & 65535
	cc = cb << 3
	km = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = km
	m0 = *(*float64)(unsafe.Add(a, uint32(ca+cc+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = m0
ck:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dM
	Fn10157(m, b+2464, b+656, 263688, 3067728)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ks
	Fn9881(m, b+2448, b+640, b+624)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kv
	Fn9876(m, b+4976, b+608, b+592, b+576, b+560)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cd = 0
	m1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kB == 7 {
		goto cl
	}
	U = cd
cm:
	if U == 0 {
		V = cd
		goto cn
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = gf
cn:
	if V == 0 {
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+3067800+V<<2&28)))
	if int32(uint32(aH)>>16) != V {
		goto Z
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	ce = c + gg
	cf = aH & 65535
	cg = cf << 3
	kC = int64(*(*uint8)(unsafe.Add(a, uint32(ce+cf+cg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = kC
	m2 = *(*float64)(unsafe.Add(a, uint32(ce+cg+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = m2
co:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dO
	Fn10157(m, b+2544, b+528, 125312, 3067872)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if base.I32_wrap_i64(dQ) != 4 {
		goto cp
	}
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dR
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kG
	dS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dR
	Fn9070(m, b+2528, 1, b+496, b+480)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
cq:
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kK
	goto f
cr:
	if base.I32_wrap_i64(dI) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(eq) == 117 {
		goto bF
	}
	goto h
e:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kd
	Fn9869(m, b+4976, b+736, b+720)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if dI != 1 {
		goto cr
	}
	er = eq
	goto bE
cd:
	Q = base.I32_trunc_sat_f64_u(mW)
	goto ce
X:
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kj
	Fn9162(m, b+4976, b+704, 245448, 3067512)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto cg
ch:
	S = base.I32_trunc_sat_f64_u(mZ)
	goto ci
Y:
	kn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ko
	Fn9162(m, b+4976, b+672, 245536, 3067656)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto ck
cl:
	U = base.I32_trunc_sat_f64_u(m1)
	goto cm
Z:
	kD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kE
	Fn9162(m, b+4976, b+544, 245536, 3067800)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto co
cp:
	if dQ == 1 {
		ch = b + 2544
		goto cs
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kI
	Fn9067(m, b+4976, b+512)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	ch = b + 4976
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	m3 = *(*float64)(unsafe.Add(a, uint32(ch)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_add(m3, float64(-1))
	goto cq
bG:
	W = base.I32_trunc_sat_f64_u(m4)
	goto bH
N:
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kO
	Fn9162(m, b+4976, b+464, 245536, 3067944)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto bJ
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4607182418800017408
	cm = 1
	goto bL
O:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kW
	Fn9558(m, b+4976, b+400, b+384)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kY
	goto bM
bN:
	Y = base.I32_trunc_sat_f64_u(m8)
	goto bO
P:
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = la
	Fn9162(m, b+4976, b+336, 125232, 3068160)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto bQ
i:
	lh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = li
	cr = 0
	nb = *(*float64)(unsafe.Add(a, uint32(l2)))
	lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lj == 7 {
		goto ct
	}
	aa = cr
cu:
	if aa == 0 {
		ab = cr
		goto cv
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = gF
cv:
	if ab == 0 {
		goto aa
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+3068232+ab<<2&28)))
	if int32(uint32(aK)>>16) != ab {
		goto aa
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cs = c + gG
	ct = aK & 65535
	cu = ct << 3
	lk = int64(*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = lk
	nc = *(*float64)(unsafe.Add(a, uint32(cs+cu+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = nc
cw:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d7
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = aX
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	nd = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d8
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ln
	Fn10157(m, b+4976, b+192, 234848, 3068304)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ea
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lq
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lt
	Fn9876(m, b+4976, b+176, b+160, b+144, b+128)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto Q
bT:
	if d5 == 0 {
		goto i
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lg
	gE = Fn10003(m, b+224)
	a = m.M
	if gE != 0 {
		goto Q
	}
	goto i
ct:
	aa = base.I32_trunc_sat_f64_u(nb)
	goto cu
aa:
	ll = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lm
	Fn9162(m, b+4976, b+208, 245448, 3068232)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto cw
j:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lH
	Fn9559(m, b+4976, b+80, b+64)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = lJ
	goto R
bU:
	if ec != 1 {
		goto j
	}
	if aU != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 1
	ne = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	nf = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_add(ne, nf)
	goto R
bV:
	ae = base.I32_trunc_sat_f64_u(ng)
	goto bW
S:
	lO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lP
	Fn9162(m, b+4976, b+16, 245536, 3068376)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto bY
aK:
	ah = base.I32_trunc_sat_f64_u(ni)
	goto aL
v:
	lS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lT
	Fn9162(m, b+4976, b+1376, 45304, 3068520)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto aN
aO:
	aj = base.I32_trunc_sat_f64_u(nk)
	goto aP
w:
	lY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lZ
	Fn9162(m, b+4976, b+1360, 245536, 3068592)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto aR
x:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mc
	Fn9558(m, l0, b+1280, b+1264)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn4876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var fL, b, fM, fN, fO, fP, fQ, fR, c, J, fS, fT, e, fU, K, aG int32
	var fV, bA, bB, bC, bD, fW, bE, r, fX, L, aH, fY, bF, bG, bH, fZ int32
	var f0, bI, s, f1, N, aI, f2, bJ, bK, bL, f3, f4, bM, t, f5, O int32
	var aJ, f6, bN, bO, bP, f7, f8, bQ, u, f9, P, aK, ga, bR, bS, bT int32
	var gb, gc, bU, Q, gd, R, aL, ge, bV, bW, bX, gf, gg, bY, S, gh int32
	var T, aM, gi, bZ, b0, b1, gj, gk, b2, U, gl, V, aN, gm, b3, b4 int32
	var b5, gn, gp, b6, W, gq, X, aO, gr, b7, b8, b9, gs, gt, ca, v int32
	var gu, Y, aP, gv, cb, cc, cd, gw, gx, ce, Z, gy, aa, aQ, gz, cf int32
	var cg, ch, gA, gB, gC, gD, ab, aR, gE, ci, cj, ck, cl, gF, cm, ac int32
	var gG, ad, aS, gH, cn, co, cp, gI, gJ, cq, ae, gK, af, aT, gL, cr int32
	var cs, ct, gM, gN, cu, ag, gO, ah, aU, gP, cv, cw, cx, gQ, gR, cy int32
	var w, gS, ai, aV, gT, cz, cA, cB, gU, gV, cC, x, gW, aj, aW, gX int32
	var cD, cE, cF, gY, gZ, g0, ak, aX, g1, cG, cH, cI, g2, g3, g4, al int32
	var aY, g5, cJ, cK, cL, g6, g7, cM, y, g8, am, aZ, g9, cN, cO, cP int32
	var cQ, ha, cR, z, hb, an, a0, hc, cS, cT, cU, cV, hd, cW, A, he int32
	var ao, a1, hf, cX, cY, cZ, c0, hg, hh, hi, hj, hk, hl, hm, ap, a2 int32
	var hn, c1, c2, c3, c4, ho, hp, hq, hr, aq, a3, hs, c5, c6, c7, c8 int32
	var ht, hu, hv, hw, hx, B, ar, hy, f, c9, hz, hA, hB, hC, hD, hE int32
	var hF, hG, as, a4, hH, da, db, dc, dd, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, de, df, dg, dh, C, hS, at, a5, hT, di, dj, dk, dl int32
	var hU, hV, hW, hX, hY, hZ, dm, dn, do, dp, D, h0, au, a6, h1, dq int32
	var dr, ds, dt, h2, h3, h4, h5, h6, h7, du, dv, dw, dx, E, h8, av int32
	var a7, h9, dy, dz, dA, dB, ia, ib, ic, id, ie, ig, dC, dD, dE, dF int32
	var F, ih, aw, a8, ii, dG, dH, dI, dJ, ij, ik, il, im, in, io, dK int32
	var dL, dM, dN, G, ip, ax, a9, iq, dO, dP, dQ, dR, ir, is, it, iu int32
	var iv, iw, ix, iy, iz, dS, dT, dU, dV, H, iA, ay, ba, iB, dW, dX int32
	var dY, dZ, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var d, d0, iM, iN, d1, g, iO, iP, iQ, d2, iR, iS, iT, iU, d3, iV int64
	var iW, iX, iY, iZ, d4, i0, i1, i2, i3, i4, d5, i5, i6, i7, i8, i9 int64
	var d6, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int64
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, d7, jz, jA, jB, jC, jD int64
	var jE, jF, jG, jH, jI, d8, d9, i, ea, eb, jJ, jK, jL, jM, jN, jO int64
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, ec int64
	var j4, j5, j6, j7, j8, ed, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, ko, kp, kq, ee, kr, ks, kt, ku, kv, ef, kw int64
	var kx, ky, kz, kA, eg, kB, kC, kD, kE, kF, kG, eh, ei, kH, kI, kJ int64
	var kK, ej, kL, kM, kN, kO, kP, kQ, az, ek, kR, kS, el, em, bb, kT int64
	var kU, kV, en, kW, kX, kY, kZ, k0, k1, eo, k2, ep, eq, k3, k4, k5 int64
	var k6, er, es, k7, k8, k9, la, et, lb, lc, ld, le, eu, lf, lg, lh int64
	var li, lj, lk, ll, lm, ev, ew, ex, ln, bc, ey, ez, eA, lo, bd, eB int64
	var eC, lp, lq, eD, lr, ls, lt, lu, eE, lv, lw, be, lx, ly, eF, eG int64
	var lz, lA, eH, eI, lB, lC, eJ, eK, lD, lE, eL, eM, lF, lG, eN, eO int64
	var lH, lI, eP, eQ, eR, lJ, lK, lL, lM, lN, aA, lO, lP, lQ, lR, lS int64
	var eS, lT, lU, eT, eU, lV, lW, bf, lX, eV, eW, lY, lZ, l8, l9, ma int64
	var aB, mb, mc, md, me, mf, eX, mg, mh, eY, eZ, mi, mj, bg, mk, e0 int64
	var e1, ml, mm, mn, mo, mp, aC, mq, mr, ms, mt, mu, e2, mv, mw, e3 int64
	var e4, mx, my, bh, mz, e5, e6, mA, mB, mC, mD, mE, aD, mF, mG, mH int64
	var mI, mJ, e7, mK, mL, e8, e9, mM, mN, bi, mO, fa, fb, mP, mQ, mR int64
	var mS, mT, aE, mU, mV, mW, mX, mY, mZ, m0, bj, m1, m2, m3, m4, bk int64
	var m5, m6, m7, fc, fd, m8, m9, bl, na, fe, ff, nb, nc, nd, ne, nf int64
	var aF, ng, nh, ni, nj, nk, nl, nm int64
	var fg, fh, fi, nn, h, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny float64
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, j, fj float64
	var fk, nN, nO, I, nP, fl, fm, nQ, nR, bm, fn, nS, k, fo, bn, fp float64
	var bo, nT, fq, fr, nU, l, fs, bp, ft, bq, nV, fu, fv, nW, n, fw float64
	var br, fx, bs, nX, fy, fz, nY, o, fA, bt, fB, bu, nZ, fC, fD, n0 float64
	var p, fE, bv, fF, bw, n1, bx, fG, fH, fI, n2, q, fJ, by, fK, bz float64
	var n3 float64
	fL = m.G0
	b = fL - 4704
	m.G0 = b
	if 33030144 <= uint32(b+2592) {
		goto m
	}
	fM = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(fM-(b+2592)) < 131073 {
		goto m
	}
	Fn8678(m, b+2592)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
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
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(d0+-1) {
		goto ap
	}
	fg = *(*float64)(unsafe.Add(a, uint32(l2)))
	fh = float64(0)
	if base.F64_gt(fg, fh)|base.F64_lt(fg, fh) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 451800)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	fP = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if fP != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
aq:
	fQ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if fQ != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	fi = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = fi
	fR = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	J = c + l1
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	nn = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d1
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d1
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iO
	Fn10157(m, b+2544, b+2048, 442360, 3992496)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iQ
	Fn10157(m, b+2528, b+2032, 444608, 3992568)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if base.I32_wrap_i64(g) == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = h
	if g == 7 {
		goto at
	}
	e = 0
au:
	if e == 0 {
		K = fR
		goto av
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	K = fU
av:
	if K == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[45])))
	if int32(uint32(aG)>>16) != K {
		goto p
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	fV = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	bA = c + fV
	bB = aG & 65535
	bC = 3
	bD = bB << (uint(bC) % 32)
	no = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(bA+bD+aG&65528)+8)) = no
	*(*uint8)(unsafe.Add(a, uint32(bA+bB+bD&524224))) = uint8(d2)
	if uint32(base.I32_wrap_i64(d2)) < uint32(bC) {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	d3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d3
	bE = 0
	np = *(*float64)(unsafe.Add(a, uint32(l3)))
	iV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iV == d3 {
		goto aw
	}
	r = bE
ax:
	if r == 0 {
		L = bE
		goto ay
	}
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	L = fX
ay:
	if L == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[46])))
	if int32(uint32(aH)>>16) != L {
		goto r
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bF = c + fY
	bG = aH & 65535
	bH = bG << 3
	*(*int64)(unsafe.Add(a, uint32(bF+bH+aH&65528)+8)) = 0
	fZ = 7
	*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))) = uint8(fZ)
	Fn10056(m, r)
	a = m.M
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	d4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d4
	bI = 0
	nq = *(*float64)(unsafe.Add(a, uint32(l3)))
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i0 == d4 {
		goto aA
	}
	s = bI
aB:
	if s == 0 {
		N = bI
		goto aC
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	N = f1
aC:
	if N == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[47])))
	if int32(uint32(aI)>>16) != N {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bJ = c + f2
	bK = aI & 65535
	bL = bK << 3
	*(*int64)(unsafe.Add(a, uint32(bJ+bL+aI&65528)+8)) = 0
	f3 = 7
	*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))) = uint8(f3)
	Fn10056(m, s)
	a = m.M
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	d5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d5
	bM = 0
	nr = *(*float64)(unsafe.Add(a, uint32(l3)))
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i5 == d5 {
		goto aE
	}
	t = bM
aF:
	if t == 0 {
		O = bM
		goto aG
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	O = f5
aG:
	if O == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[48])))
	if int32(uint32(aJ)>>16) != O {
		goto t
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bN = c + f6
	bO = aJ & 65535
	bP = bO << 3
	*(*int64)(unsafe.Add(a, uint32(bN+bP+aJ&65528)+8)) = 0
	f7 = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))) = uint8(f7)
	Fn10056(m, t)
	a = m.M
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	d6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d6
	bQ = 0
	ns = *(*float64)(unsafe.Add(a, uint32(l3)))
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ja == d6 {
		goto aI
	}
	u = bQ
aJ:
	if u == 0 {
		P = bQ
		goto aK
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	P = f9
aK:
	if P == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[49])))
	if int32(uint32(aK)>>16) != P {
		goto u
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bR = c + ga
	bS = aK & 65535
	bT = bS << 3
	*(*int64)(unsafe.Add(a, uint32(bR+bT+aK&65528)+8)) = 0
	gb = 7
	*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))) = uint8(gb)
	Fn10056(m, u)
	a = m.M
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	bU = 0
	nt = *(*float64)(unsafe.Add(a, uint32(l3)))
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jf == 7 {
		goto aM
	}
	Q = bU
aN:
	if Q == 0 {
		R = bU
		goto aO
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = gd
aO:
	if R == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[50])))
	if int32(uint32(aL)>>16) != R {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bV = c + ge
	bW = aL & 65535
	bX = bW << 3
	*(*int64)(unsafe.Add(a, uint32(bV+bX+aL&65528)+8)) = 0
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))) = uint8(gf)
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	bY = 0
	nu = *(*float64)(unsafe.Add(a, uint32(l3)))
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jk == 7 {
		goto aQ
	}
	S = bY
aR:
	if S == 0 {
		T = bY
		goto aS
	}
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = gh
aS:
	if T == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[51])))
	if int32(uint32(aM)>>16) != T {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	bZ = c + gi
	b0 = aM & 65535
	b1 = b0 << 3
	*(*int64)(unsafe.Add(a, uint32(bZ+b1+aM&65528)+8)) = 0
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))) = uint8(gj)
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	b2 = 0
	nv = *(*float64)(unsafe.Add(a, uint32(l3)))
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jp == 7 {
		goto aU
	}
	U = b2
aV:
	if U == 0 {
		V = b2
		goto aW
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = gl
aW:
	if V == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[52])))
	if int32(uint32(aN)>>16) != V {
		goto x
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	b3 = c + gm
	b4 = aN & 65535
	b5 = b4 << 3
	*(*int64)(unsafe.Add(a, uint32(b3+b5+aN&65528)+8)) = 0
	gn = 2
	*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))) = uint8(gn)
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	b6 = 0
	nw = *(*float64)(unsafe.Add(a, uint32(l3)))
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ju == 7 {
		goto aY
	}
	W = b6
aZ:
	if W == 0 {
		X = b6
		goto a0
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = gq
a0:
	if X == 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[53])))
	if int32(uint32(aO)>>16) != X {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	b7 = c + gr
	b8 = aO & 65535
	b9 = b8 << 3
	*(*int64)(unsafe.Add(a, uint32(b7+b9+aO&65528)+8)) = 0
	gs = 2
	*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))) = uint8(gs)
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	d7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d7
	ca = 0
	nx = *(*float64)(unsafe.Add(a, uint32(l3)))
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jz == d7 {
		goto a2
	}
	v = ca
a3:
	if v == 0 {
		Y = ca
		goto a4
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	Y = gu
a4:
	if Y == 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[54])))
	if int32(uint32(aP)>>16) != Y {
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	cb = c + gv
	cc = aP & 65535
	cd = cc << 3
	*(*int64)(unsafe.Add(a, uint32(cb+cd+aP&65528)+8)) = 0
	gw = 7
	*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))) = uint8(gw)
	Fn10056(m, v)
	a = m.M
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	ce = 0
	ny = *(*float64)(unsafe.Add(a, uint32(l3)))
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jE == 7 {
		goto a6
	}
	Z = ce
a7:
	if Z == 0 {
		aa = ce
		goto a8
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = gy
a8:
	if aa == 0 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[55])))
	if int32(uint32(aQ)>>16) != aa {
		goto A
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	cf = c + gz
	cg = aQ & 65535
	ch = cg << 3
	*(*int64)(unsafe.Add(a, uint32(cf+ch+aQ&65528)+8)) = 0
	gA = 2
	*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))) = uint8(gA)
a9:
	d8 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d8
	d9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d9
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = i
	ea = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	Fn8869(m, b+2576, b+1664, b+1648, b+1632)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = h
	if e != 0 {
		goto ba
	}
	ab = 0
bb:
	if ab == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[56])))
	if int32(uint32(aR)>>16) != ab {
		goto B
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	gE = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ci = c + gE
	cj = aR & 65535
	ck = 3
	cl = cj << (uint(ck) % 32)
	nz = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(ci+cl+aR&65528)+8)) = nz
	*(*uint8)(unsafe.Add(a, uint32(ci+cj+cl&524224))) = uint8(eb)
	if uint32(base.I32_wrap_i64(eb)) < uint32(ck) {
		goto C
	}
	Fn10056(m, e)
	a = m.M
C:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	cm = 0
	nA = *(*float64)(unsafe.Add(a, uint32(l3)))
	jP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jP == 7 {
		goto bc
	}
	ac = cm
bd:
	if ac == 0 {
		ad = cm
		goto be
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = gG
be:
	if ad == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[57])))
	if int32(uint32(aS)>>16) != ad {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	cn = c + gH
	co = aS & 65535
	cp = co << 3
	*(*int64)(unsafe.Add(a, uint32(cn+cp+aS&65528)+8)) = 0
	gI = 1
	*(*uint8)(unsafe.Add(a, uint32(cn+co+cp&524224))) = uint8(gI)
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	cq = 0
	nB = *(*float64)(unsafe.Add(a, uint32(l3)))
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jU == 7 {
		goto bg
	}
	ae = cq
bh:
	if ae == 0 {
		af = cq
		goto bi
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = gK
bi:
	if af == 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[58])))
	if int32(uint32(aT)>>16) != af {
		goto E
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	cr = c + gL
	cs = aT & 65535
	ct = cs << 3
	*(*int64)(unsafe.Add(a, uint32(cr+ct+aT&65528)+8)) = 0
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+cs+ct&524224))) = uint8(gM)
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	cu = 0
	nC = *(*float64)(unsafe.Add(a, uint32(l3)))
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jZ == 7 {
		goto bk
	}
	ag = cu
bl:
	if ag == 0 {
		ah = cu
		goto bm
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = gO
bm:
	if ah == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[59])))
	if int32(uint32(aU)>>16) != ah {
		goto F
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	cv = c + gP
	cw = aU & 65535
	cx = cw << 3
	*(*int64)(unsafe.Add(a, uint32(cv+cx+aU&65528)+8)) = 0
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(cv+cw+cx&524224))) = uint8(gQ)
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	ec = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ec
	cy = 0
	nD = *(*float64)(unsafe.Add(a, uint32(l3)))
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j4 == ec {
		goto bo
	}
	w = cy
bp:
	if w == 0 {
		ai = cy
		goto bq
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	ai = gS
bq:
	if ai == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[60])))
	if int32(uint32(aV)>>16) != ai {
		goto G
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	cz = c + gT
	cA = aV & 65535
	cB = cA << 3
	*(*int64)(unsafe.Add(a, uint32(cz+cB+aV&65528)+8)) = 0
	gU = 7
	*(*uint8)(unsafe.Add(a, uint32(cz+cA+cB&524224))) = uint8(gU)
	Fn10056(m, w)
	a = m.M
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 0
	ed = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ed
	cC = 0
	nE = *(*float64)(unsafe.Add(a, uint32(l3)))
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j9 == ed {
		goto bs
	}
	x = cC
bt:
	if x == 0 {
		aj = cC
		goto bu
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	aj = gW
bu:
	if aj == 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[61])))
	if int32(uint32(aW)>>16) != aj {
		goto H
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	cD = c + gX
	cE = aW & 65535
	cF = cE << 3
	*(*int64)(unsafe.Add(a, uint32(cD+cF+aW&65528)+8)) = 0
	gY = 7
	*(*uint8)(unsafe.Add(a, uint32(cD+cE+cF&524224))) = uint8(gY)
	Fn10056(m, x)
	a = m.M
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = -4616189618054758400
	if e != 0 {
		goto bw
	}
	ak = 0
bx:
	if ak == 0 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+ak<<2&28)+uint32(_consts[64])))
	if int32(uint32(aX)>>16) != ak {
		goto I
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	cG = c + g1
	cH = aX & 65535
	cI = cH << 3
	*(*int64)(unsafe.Add(a, uint32(cG+cI+aX&65528)+8)) = -4616189618054758400
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))) = uint8(g2)
by:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = -4616189618054758400
	if e != 0 {
		goto bz
	}
	al = 0
bA:
	if al == 0 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[65])))
	if int32(uint32(aY)>>16) != al {
		goto J
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	cJ = c + g5
	cK = aY & 65535
	cL = cK << 3
	*(*int64)(unsafe.Add(a, uint32(cJ+cL+aY&65528)+8)) = -4616189618054758400
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+cK+cL&524224))) = uint8(g6)
bB:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kp
	cM = 0
	nF = *(*float64)(unsafe.Add(a, uint32(l3)))
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kq == 7 {
		goto bC
	}
	y = cM
bD:
	if y == 0 {
		am = cM
		goto bE
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	am = g8
bE:
	if am == 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+am<<2&28)+uint32(_consts[66])))
	if int32(uint32(aZ)>>16) != am {
		goto K
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	cN = c + g9
	cO = aZ & 65535
	cP = 3
	cQ = cO << (uint(cP) % 32)
	nG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(cN+cQ+aZ&65528)+8)) = nG
	*(*uint8)(unsafe.Add(a, uint32(cN+cO+cQ&524224))) = uint8(ee)
	if uint32(base.I32_wrap_i64(ee)) < uint32(cP) {
		goto L
	}
	Fn10056(m, y)
	a = m.M
L:
	cR = 0
	nH = *(*float64)(unsafe.Add(a, uint32(l3)))
	kv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kv == 7 {
		goto bF
	}
	z = cR
bG:
	if z == 0 {
		an = cR
		goto bH
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	an = hb
bH:
	if an == 0 {
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[67])))
	if int32(uint32(a0)>>16) != an {
		goto M
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	cS = c + hc
	cT = a0 & 65535
	cU = 3
	cV = cT << (uint(cU) % 32)
	nI = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(cS+cV+a0&65528)+8)) = nI
	*(*uint8)(unsafe.Add(a, uint32(cS+cT+cV&524224))) = uint8(ef)
	if uint32(base.I32_wrap_i64(ef)) < uint32(cU) {
		goto N
	}
	Fn10056(m, z)
	a = m.M
N:
	cW = 0
	nJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	kA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kA == 7 {
		goto bI
	}
	A = cW
bJ:
	if A == 0 {
		ao = cW
		goto bK
	}
	he = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	ao = he
bK:
	if ao == 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+ao<<2&28)+uint32(_consts[68])))
	if int32(uint32(a1)>>16) != ao {
		goto O
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	cX = c + hf
	cY = a1 & 65535
	cZ = 3
	c0 = cY << (uint(cZ) % 32)
	nK = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(cX+c0+a1&65528)+8)) = nK
	*(*uint8)(unsafe.Add(a, uint32(cX+cY+c0&524224))) = uint8(eg)
	if uint32(base.I32_wrap_i64(eg)) < uint32(cZ) {
		goto P
	}
	Fn10056(m, A)
	a = m.M
P:
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kG
	Fn10157(m, b+4688, b+1264, 444304, 3994224)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eh
	Fn10157(m, b+2560, b+1248, 450952, 3994296)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if hj != 72 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	nL = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	hk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nL))))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(hk)
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = h
	if e != 0 {
		goto bN
	}
	ap = 0
bO:
	if ap == 0 {
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[71])))
	if int32(uint32(a2)>>16) != ap {
		goto Q
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	hn = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	c1 = c + hn
	c2 = a2 & 65535
	c3 = 3
	c4 = c2 << (uint(c3) % 32)
	nM = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(c1+c4+a2&65528)+8)) = nM
	*(*uint8)(unsafe.Add(a, uint32(c1+c2+c4&524224))) = uint8(ej)
	if uint32(base.I32_wrap_i64(ej)) < uint32(c3) {
		goto R
	}
	Fn10056(m, e)
	a = m.M
R:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kQ
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if az == 0 {
		goto bP
	}
	if az != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto S
	}
bP:
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ek
bQ:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bb
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kT
	if 1 < uint64(bb+-1) {
		goto bR
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	fk = float64(0)
	if base.F64_gt(fj, fk)|base.F64_lt(fj, fk) != 1 {
		goto h
	}
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = h
	if e != 0 {
		goto bS
	}
	aq = 0
bT:
	if aq == 0 {
		goto U
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+aq<<2&28)+uint32(_consts[72])))
	if int32(uint32(a3)>>16) != aq {
		goto U
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	hs = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	c5 = c + hs
	c6 = a3 & 65535
	c7 = 3
	c8 = c6 << (uint(c7) % 32)
	nN = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(c5+c8+a3&65528)+8)) = nN
	*(*uint8)(unsafe.Add(a, uint32(c5+c6+c8&524224))) = uint8(en)
	if uint32(base.I32_wrap_i64(en)) < uint32(c7) {
		goto V
	}
	Fn10056(m, e)
	a = m.M
V:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = fi
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(J)+48)))
	nO = *(*float64)(unsafe.Add(a, uint32(J)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eo
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k2
	Fn10157(m, b+4688, b+1120, 6328, 3994584)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ep
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k4
	Fn10157(m, b+2512, b+1104, 444304, 3994656)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k6
	Fn10157(m, b+2496, b+1088, 450952, 3994728)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = er
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = es
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k8
	Fn9878(m, b+4688, b+1072, b+1056)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = la
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	I = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	B = b + 2288
	ar = b + 1040
	hy = m.G0
	f = hy - 48
	m.G0 = f
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if c9 == 6 {
		goto bU
	}
	if c9 != 33 {
		goto bV
	}
	lb = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lc
	Fn8721(m, f+32, f+16)
	a = m.M
	ld = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = le
	Fn8779(m, B, f)
	a = m.M
W:
	m.G0 = f + 48
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(eu+-1) {
		goto bW
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto X
	}
Y:
	Fn10017(m, 42, 243456)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if d0 == 0 {
		goto o
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iN
	fO = Fn10003(m, b+2064)
	a = m.M
	if fO == 0 {
		goto o
	}
	goto n
bX:
	Fn10017(m, 42, 96824)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn10017(m, 42, 96824)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn10017(m, 42, 96824)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn10017(m, 42, 96824)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn10017(m, 42, 96824)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 96968)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10017(m, 42, 96824)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	e = base.I32_trunc_sat_f64_u(h)
	goto au
p:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iU
	Fn9166(m, b+4688, b+2016, 444232, b+2000, 3992640, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto q
aw:
	r = base.I32_trunc_sat_f64_u(np)
	goto ax
r:
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iZ
	Fn9166(m, b+4688, b+1984, 448304, b+1968, 3992712, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto az
aA:
	s = base.I32_trunc_sat_f64_u(nq)
	goto aB
s:
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i4
	Fn9166(m, b+4688, b+1952, 447872, b+1936, 3992784, 1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto aD
aE:
	t = base.I32_trunc_sat_f64_u(nr)
	goto aF
t:
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = i9
	Fn9166(m, b+4688, b+1920, 450648, b+1904, 3992856, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto aH
aI:
	u = base.I32_trunc_sat_f64_u(ns)
	goto aJ
u:
	jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = je
	Fn9166(m, b+4688, b+1888, 450664, b+1872, 3992928, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto aL
aM:
	Q = base.I32_trunc_sat_f64_u(nt)
	goto aN
v:
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jj
	Fn9166(m, b+4688, b+1856, 450688, b+1840, 3993000, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto aP
aQ:
	S = base.I32_trunc_sat_f64_u(nu)
	goto aR
w:
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jo
	Fn9166(m, b+4688, b+1824, 450704, b+1808, 3993072, 1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto aT
aU:
	U = base.I32_trunc_sat_f64_u(nv)
	goto aV
x:
	jq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jt
	Fn9166(m, b+4688, b+1792, 450728, b+1776, 3993144, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto aX
aY:
	W = base.I32_trunc_sat_f64_u(nw)
	goto aZ
y:
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jy
	Fn9166(m, b+4688, b+1760, 444976, b+1744, 3993216, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto a1
a2:
	v = base.I32_trunc_sat_f64_u(nx)
	goto a3
z:
	jA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jD
	Fn9166(m, b+4688, b+1728, 444168, b+1712, 3993288, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto a5
a6:
	Z = base.I32_trunc_sat_f64_u(ny)
	goto a7
A:
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jI
	Fn9166(m, b+4688, b+1696, 450744, b+1680, 3993360, 1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto a9
ba:
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	ab = gD
	goto bb
B:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jM
	Fn9166(m, b+4688, b+1616, 450776, b+1600, 3993432, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto C
bc:
	ac = base.I32_trunc_sat_f64_u(nA)
	goto bd
D:
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jT
	Fn9166(m, b+4688, b+1584, 450800, b+1568, 3993504, 1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto bf
bg:
	ae = base.I32_trunc_sat_f64_u(nB)
	goto bh
E:
	jV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jY
	Fn9166(m, b+4688, b+1552, 445048, b+1536, 3993576, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto bj
bk:
	ag = base.I32_trunc_sat_f64_u(nC)
	goto bl
F:
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j3
	Fn9166(m, b+4688, b+1520, 450824, b+1504, 3993648, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto bn
bo:
	w = base.I32_trunc_sat_f64_u(nD)
	goto bp
G:
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j8
	Fn9166(m, b+4688, b+1488, 443848, b+1472, 3993720, 1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto br
bs:
	x = base.I32_trunc_sat_f64_u(nE)
	goto bt
H:
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kd
	Fn9166(m, b+4688, b+1456, 450840, b+1440, 3993792, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto bv
bw:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	ak = g0
	goto bx
I:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kh
	Fn9166(m, b+4688, b+1424, 450872, b+1408, 3993864, 1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto by
bz:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	al = g4
	goto bA
J:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kn
	Fn9166(m, b+4688, b+1392, 450912, b+1376, 3993936, 1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto bB
bC:
	y = base.I32_trunc_sat_f64_u(nF)
	goto bD
K:
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ku
	Fn9166(m, b+4688, b+1360, 444352, b+1344, 3994008, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto L
bF:
	z = base.I32_trunc_sat_f64_u(nH)
	goto bG
M:
	kw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kz
	Fn9166(m, b+4688, b+1328, 448304, b+1312, 3994080, 1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto N
bI:
	A = base.I32_trunc_sat_f64_u(nJ)
	goto bJ
O:
	kB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kE
	Fn9166(m, b+4688, b+1296, 447872, b+1280, 3994152, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto P
bL:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kI
	Fn9872(m, b+4688, b+1232)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kK
	goto bM
bN:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	ap = hm
	goto bO
Q:
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kO
	Fn9166(m, b+4688, b+1216, 450704, b+1200, 3994368, 1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto R
S:
	kR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kS
	Fn10157(m, b+4688, b+1184, 440872, 3994440)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = el
	goto bQ
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	goto T
bR:
	if bb == 0 {
		goto h
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kV
	hq = Fn10003(m, b+1168)
	a = m.M
	if hq != 0 {
		goto T
	}
	goto h
bS:
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	aq = hr
	goto bT
U:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kZ
	Fn9166(m, b+4688, b+1152, 440872, b+1136, 3994512, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto V
bU:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	nP = *(*float64)(unsafe.Add(a, uint32(ar)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz+base.I32_trunc_sat_f64_u(nP))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[73]))))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(int32(uint32(hB)>>4) & 1)
	goto W
bV:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto W
X:
	Fn9120(m, b+2480, 4)
	a = m.M
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = li
	Fn10157(m, b+2464, b+1008, 376, 3994800)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lm
	Fn9306(m, b+4688, b+992, b+976)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ev = az + -1
	if 3 < uint64(ev) {
		goto i
	}
	switch base.I32_wrap_i64(ev) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto b2
	}
	ew = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ew) {
		goto b3
	}
	ex = ew
b4:
	bc = ex
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bc
	ey = et + -1
	if 3 < uint64(ey) {
		goto j
	}
	switch base.I32_wrap_i64(ey) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto b5
	}
	ez = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(ez) {
		goto b6
	}
	eA = ez
b7:
	bd = eA
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bd
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eC
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eC
	Fn9895(m, b+2448, b+960, b+944, b+928, 2, b+2272)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = h
	if e != 0 {
		goto b8
	}
	as = 0
b9:
	if as == 0 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+as<<2&28)+uint32(_consts[74])))
	if int32(uint32(a4)>>16) != as {
		goto ac
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	hH = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	da = c + hH
	db = a4 & 65535
	dc = 3
	dd = db << (uint(dc) % 32)
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(da+dd+a4&65528)+8)) = nQ
	*(*uint8)(unsafe.Add(a, uint32(da+db+dd&524224))) = uint8(eD)
	if uint32(base.I32_wrap_i64(eD)) < uint32(dc) {
		goto ad
	}
	Fn10056(m, e)
	a = m.M
ad:
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eE == 0 {
		goto Z
	}
	if eE != 7 {
		goto ca
	}
	nR = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(nR) == 0 {
		goto Z
	}
ca:
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = lw
	Fn10157(m, b+4688, b+880, 445024, 3994944)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	lx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ly
	Fn10157(m, b+4688, b+864, 446664, 3995016)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eF
	lz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lA
	Fn10157(m, b+4688, b+848, 450968, 3995088)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eH
	lB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lC
	Fn10157(m, b+4688, b+832, 444824, 3995160)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eJ
	lD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lE
	Fn10157(m, b+4688, b+816, 450984, 3995232)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = be
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bm
	if 1 < uint64(be+-1) {
		goto cb
	}
	fn = float64(0)
	if base.F64_gt(bm, fn)|base.F64_lt(bm, fn) == 1 {
		goto ae
	}
c:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(eS+-1) {
		goto cc
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	fr = float64(0)
	if base.F64_gt(fq, fr)|base.F64_lt(fq, fr) == 1 {
		goto af
	}
d:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(eX+-1) {
		goto cd
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		goto ag
	}
e:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(e2+-1) {
		goto ce
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	fz = float64(0)
	if base.F64_gt(fy, fz)|base.F64_lt(fy, fz) == 1 {
		goto ah
	}
f:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(e7+-1) {
		goto cf
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	fD = float64(0)
	if base.F64_gt(fC, fD)|base.F64_lt(fC, fD) == 1 {
		goto ai
	}
g:
	mZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m0
	Fn10157(m, b+4688, b+160, 451008, 3995664)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bx
	if 1 < uint64(bj+-1) {
		goto cg
	}
	fG = float64(0)
	if base.F64_gt(bx, fG)|base.F64_lt(bx, fG) != 1 {
		goto k
	}
l:
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iw == 0 {
		goto bX
	}
	fc = 4691488709810323456
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fc
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fd
	m8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fd
	Fn9303(m, b+4688, b+96, b+80, 366778255)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bl
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = na
	if base.I32_wrap_i64(bl) != 4 {
		goto ch
	}
	fe = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fe
	ff = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ff
	nb = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ff
	Fn9070(m, b+4688, 7, b+48, b+32)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aF = nd
	bz = n2
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bz
	dV = 0
	n3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ng = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ng == 7 {
		goto cj
	}
	H = dV
ck:
	if H == 0 {
		ay = dV
		goto cl
	}
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	ay = iA
cl:
	if ay == 0 {
		goto aj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+ay<<2&28)+uint32(_consts[77])))
	if int32(uint32(ba)>>16) != ay {
		goto aj
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	dW = c + iB
	dX = ba & 65535
	dY = 3
	dZ = dX << (uint(dY) % 32)
	*(*float64)(unsafe.Add(a, uint32(dW+dZ+ba&65528)+8)) = bz
	*(*uint8)(unsafe.Add(a, uint32(dW+dX+dZ&524224))) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) < uint32(dY) {
		goto b
	}
	Fn10056(m, H)
	a = m.M
b:
	nl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nm
	m.G0 = b + 4704
	return
bW:
	if eu == 0 {
		goto Y
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lg
	hC = Fn10003(m, b+1024)
	a = m.M
	if hC == 0 {
		goto Y
	}
	goto X
i:
	bc = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto aa
b2:
	if base.F64_ge(j, float64(0)) == 0 {
		goto cm
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
cm:
	ln = Fn9997(m, j)
	a = m.M
	bc = ln
	goto aa
b3:
	ex = 9221120237041090560
	goto b4
j:
	bd = et<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto ab
b5:
	if base.F64_ge(I, float64(0)) == 0 {
		goto cn
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto j
	}
cn:
	lo = Fn9997(m, I)
	a = m.M
	bd = lo
	goto ab
b6:
	eA = 9221120237041090560
	goto b7
b8:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	as = hG
	goto b9
ac:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lu
	Fn9166(m, b+4688, b+912, 441472, b+896, 3994872, 1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto ad
ae:
	eN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eN
	eO = 4691488709810323456
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eO
	lH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eN
	Fn9303(m, b+2368, b+784, b+768, 366778255)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if base.I32_wrap_i64(eP) != 4 {
		goto co
	}
	eQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eQ
	eR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eR
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eR
	Fn9070(m, b+4688, 7, b+736, b+720)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	nS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aA = lL
	bo = nS
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bo
	dh = 0
	nT = *(*float64)(unsafe.Add(a, uint32(l3)))
	lO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lO == 7 {
		goto cq
	}
	C = dh
cr:
	if C == 0 {
		at = dh
		goto cs
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	at = hS
cs:
	if at == 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+at<<2&28)+uint32(_consts[78])))
	if int32(uint32(a5)>>16) != at {
		goto ak
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	di = c + hT
	dj = a5 & 65535
	dk = 3
	dl = dj << (uint(dk) % 32)
	*(*float64)(unsafe.Add(a, uint32(di+dl+a5&65528)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(di+dj+dl&524224))) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < uint32(dk) {
		goto c
	}
	Fn10056(m, C)
	a = m.M
	goto c
cb:
	if be == 0 {
		goto c
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lG
	hO = Fn10003(m, b+800)
	a = m.M
	if hO == 0 {
		goto c
	}
	goto ae
co:
	if eP == 1 {
		de = b + 2368
		goto ct
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lN
	Fn9067(m, b+4688, b+752)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	de = b + 4688
ct:
	k = *(*float64)(unsafe.Add(a, uint32(de)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto cu
	}
	dg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
cv:
	aA = 1
	bo = base.F64_convert_i32_s(dg | 1)
	goto cp
cu:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		df = 0
		goto cw
	}
	fo = float64(4.294967296e+09)
	bn = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), fo)), k)
	if base.F64_lt(bn, float64(0)) != 0 {
		goto cx
	}
	fp = bn
cy:
	df = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fp))
cw:
	dg = df
	goto cv
cx:
	fp = base.F64_add(bn, fo)
	goto cy
cq:
	C = base.I32_trunc_sat_f64_u(nT)
	goto cr
ak:
	lP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lS
	Fn9166(m, b+4688, b+704, 450824, b+688, 3995304, 1)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto c
af:
	hW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hW == 0 {
		goto b1
	}
	eT = 4691488709810323456
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eT
	eU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eU
	lV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eU
	Fn9303(m, b+4688, b+656, b+640, 366778255)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bf
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lX
	if base.I32_wrap_i64(bf) != 4 {
		goto cz
	}
	eV = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eV
	eW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eW
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eW
	Fn9070(m, b+4688, 7, b+608, b+592)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aB = l8
	bq = nU
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bq
	dp = 0
	nV = *(*float64)(unsafe.Add(a, uint32(l3)))
	mb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mb == 7 {
		goto cB
	}
	D = dp
cC:
	if D == 0 {
		au = dp
		goto cD
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	au = h0
cD:
	if au == 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+au<<2&28)+uint32(_consts[79])))
	if int32(uint32(a6)>>16) != au {
		goto al
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	dq = c + h1
	dr = a6 & 65535
	ds = 3
	dt = dr << (uint(ds) % 32)
	*(*float64)(unsafe.Add(a, uint32(dq+dt+a6&65528)+8)) = bq
	*(*uint8)(unsafe.Add(a, uint32(dq+dr+dt&524224))) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < uint32(ds) {
		goto d
	}
	Fn10056(m, D)
	a = m.M
	goto d
cc:
	if eS == 0 {
		goto d
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lU
	hV = Fn10003(m, b+672)
	a = m.M
	if hV == 0 {
		goto d
	}
	goto af
cz:
	if bf == 1 {
		dm = b + 2368
		goto cE
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ma
	Fn9067(m, b+4688, b+624)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	dm = b + 4688
cE:
	l = *(*float64)(unsafe.Add(a, uint32(dm)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto cF
	}
	do = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
cG:
	aB = 1
	bq = base.F64_convert_i32_s(do | 2)
	goto cA
cF:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		dn = 0
		goto cH
	}
	fs = float64(4.294967296e+09)
	bp = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), fs)), l)
	if base.F64_lt(bp, float64(0)) != 0 {
		goto cI
	}
	ft = bp
cJ:
	dn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ft))
cH:
	do = dn
	goto cG
cI:
	ft = base.F64_add(bp, fs)
	goto cJ
cB:
	D = base.I32_trunc_sat_f64_u(nV)
	goto cC
al:
	mc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mf
	Fn9166(m, b+4688, b+576, 450824, b+560, 3995376, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto d
ag:
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h4 == 0 {
		goto b0
	}
	eY = 4691488709810323456
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eY
	eZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eZ
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eZ
	Fn9303(m, b+4688, b+528, b+512, 366778255)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bg
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mk
	if base.I32_wrap_i64(bg) != 4 {
		goto cK
	}
	e0 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = e0
	e1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = e1
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e1
	Fn9070(m, b+4688, 7, b+480, b+464)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aC = mn
	bs = nW
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bs
	dx = 0
	nX = *(*float64)(unsafe.Add(a, uint32(l3)))
	mq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mq == 7 {
		goto cM
	}
	E = dx
cN:
	if E == 0 {
		av = dx
		goto cO
	}
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	av = h8
cO:
	if av == 0 {
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+av<<2&28)+uint32(_consts[80])))
	if int32(uint32(a7)>>16) != av {
		goto am
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	dy = c + h9
	dz = a7 & 65535
	dA = 3
	dB = dz << (uint(dA) % 32)
	*(*float64)(unsafe.Add(a, uint32(dy+dB+a7&65528)+8)) = bs
	*(*uint8)(unsafe.Add(a, uint32(dy+dz+dB&524224))) = uint8(aC)
	if uint32(base.I32_wrap_i64(aC)) < uint32(dA) {
		goto e
	}
	Fn10056(m, E)
	a = m.M
	goto e
cd:
	if eX == 0 {
		goto e
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mh
	h3 = Fn10003(m, b+544)
	a = m.M
	if h3 == 0 {
		goto e
	}
	goto ag
cK:
	if bg == 1 {
		du = b + 2368
		goto cP
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mp
	Fn9067(m, b+4688, b+496)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	du = b + 4688
cP:
	n = *(*float64)(unsafe.Add(a, uint32(du)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto cQ
	}
	dw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
cR:
	aC = 1
	bs = base.F64_convert_i32_s(dw | 4)
	goto cL
cQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		dv = 0
		goto cS
	}
	fw = float64(4.294967296e+09)
	br = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), fw)), n)
	if base.F64_lt(br, float64(0)) != 0 {
		goto cT
	}
	fx = br
cU:
	dv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fx))
cS:
	dw = dv
	goto cR
cT:
	fx = base.F64_add(br, fw)
	goto cU
cM:
	E = base.I32_trunc_sat_f64_u(nX)
	goto cN
am:
	mr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mu
	Fn9166(m, b+4688, b+448, 450824, b+432, 3995448, 1)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto e
ah:
	ic = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ic == 0 {
		goto bZ
	}
	e3 = 4691488709810323456
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e3
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e4
	mx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e4
	Fn9303(m, b+4688, b+400, b+384, 366778255)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bh
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mz
	if base.I32_wrap_i64(bh) != 4 {
		goto cV
	}
	e5 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e5
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e6
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e6
	Fn9070(m, b+4688, 7, b+352, b+336)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	nY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aD = mC
	bu = nY
cW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bu
	dF = 0
	nZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mF == 7 {
		goto cX
	}
	F = dF
cY:
	if F == 0 {
		aw = dF
		goto cZ
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	aw = ih
cZ:
	if aw == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+aw<<2&28)+uint32(_consts[81])))
	if int32(uint32(a8)>>16) != aw {
		goto an
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	dG = c + ii
	dH = a8 & 65535
	dI = 3
	dJ = dH << (uint(dI) % 32)
	*(*float64)(unsafe.Add(a, uint32(dG+dJ+a8&65528)+8)) = bu
	*(*uint8)(unsafe.Add(a, uint32(dG+dH+dJ&524224))) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < uint32(dI) {
		goto f
	}
	Fn10056(m, F)
	a = m.M
	goto f
ce:
	if e2 == 0 {
		goto f
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mw
	ib = Fn10003(m, b+416)
	a = m.M
	if ib == 0 {
		goto f
	}
	goto ah
cV:
	if bh == 1 {
		dC = b + 2368
		goto c0
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mE
	Fn9067(m, b+4688, b+368)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	dC = b + 4688
c0:
	o = *(*float64)(unsafe.Add(a, uint32(dC)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto c1
	}
	dE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
c2:
	aD = 1
	bu = base.F64_convert_i32_s(dE | 8)
	goto cW
c1:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		dD = 0
		goto c3
	}
	fA = float64(4.294967296e+09)
	bt = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), fA)), o)
	if base.F64_lt(bt, float64(0)) != 0 {
		goto c4
	}
	fB = bt
c5:
	dD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fB))
c3:
	dE = dD
	goto c2
c4:
	fB = base.F64_add(bt, fA)
	goto c5
cX:
	F = base.I32_trunc_sat_f64_u(nZ)
	goto cY
an:
	mG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mJ
	Fn9166(m, b+4688, b+320, 450824, b+304, 3995520, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto f
ai:
	il = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if il == 0 {
		goto bY
	}
	e8 = 4691488709810323456
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e8
	e9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e9
	mM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e9
	Fn9303(m, b+4688, b+272, b+256, 366778255)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bi
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mO
	if base.I32_wrap_i64(bi) != 4 {
		goto c6
	}
	fa = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fa
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fb
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fb
	Fn9070(m, b+4688, 7, b+224, b+208)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aE = mR
	bw = n0
c7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bw
	dN = 0
	n1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	mU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if mU == 7 {
		goto c8
	}
	G = dN
c9:
	if G == 0 {
		ax = dN
		goto da
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	ax = ip
da:
	if ax == 0 {
		goto ao
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+ax<<2&28)+uint32(_consts[82])))
	if int32(uint32(a9)>>16) != ax {
		goto ao
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	dO = c + iq
	dP = a9 & 65535
	dQ = 3
	dR = dP << (uint(dQ) % 32)
	*(*float64)(unsafe.Add(a, uint32(dO+dR+a9&65528)+8)) = bw
	*(*uint8)(unsafe.Add(a, uint32(dO+dP+dR&524224))) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < uint32(dQ) {
		goto g
	}
	Fn10056(m, G)
	a = m.M
	goto g
cf:
	if e7 == 0 {
		goto g
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mL
	ik = Fn10003(m, b+288)
	a = m.M
	if ik == 0 {
		goto g
	}
	goto ai
c6:
	if bi == 1 {
		dK = b + 2368
		goto db
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mT
	Fn9067(m, b+4688, b+240)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dK = b + 4688
db:
	p = *(*float64)(unsafe.Add(a, uint32(dK)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto dc
	}
	dM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
dd:
	aE = 1
	bw = base.F64_convert_i32_s(dM | 16)
	goto c7
dc:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		dL = 0
		goto de
	}
	fE = float64(4.294967296e+09)
	bv = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), fE)), p)
	if base.F64_lt(bv, float64(0)) != 0 {
		goto df
	}
	fF = bv
dg:
	dL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fF))
de:
	dM = dL
	goto dd
df:
	fF = base.F64_add(bv, fE)
	goto dg
c8:
	G = base.I32_trunc_sat_f64_u(n1)
	goto c9
ao:
	mV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mY
	Fn9166(m, b+4688, b+192, 450824, b+176, 3995592, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto g
k:
	m3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m4
	Fn10157(m, b+4688, b+128, 451040, 3995736)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bk
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = m5
	if 1 < uint64(bk+-1) {
		goto dh
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == 1 {
		goto l
	}
	goto b
cg:
	if bj == 0 {
		goto k
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m2
	it = Fn10003(m, b+144)
	a = m.M
	if it != 0 {
		goto l
	}
	goto k
dh:
	if bk == 0 {
		goto b
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m7
	iv = Fn10003(m, b+112)
	a = m.M
	if iv == 0 {
		goto b
	}
	goto l
ch:
	if bl == 1 {
		dS = b + 2368
		goto di
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nf
	Fn9067(m, b+4688, b+64)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	dS = b + 4688
di:
	q = *(*float64)(unsafe.Add(a, uint32(dS)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto dj
	}
	dU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
dk:
	aF = 1
	bz = base.F64_convert_i32_s(dU | 32)
	goto ci
dj:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		dT = 0
		goto dl
	}
	fJ = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), fJ)), q)
	if base.F64_lt(by, float64(0)) != 0 {
		goto dm
	}
	fK = by
dn:
	dT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fK))
dl:
	dU = dT
	goto dk
dm:
	fK = base.F64_add(by, fJ)
	goto dn
cj:
	H = base.I32_trunc_sat_f64_u(n3)
	goto ck
aj:
	nh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nk
	Fn9166(m, b+4688, b+16, 450824, b, 3995808, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cO, b, cP, cQ, ac, c, f, cR, g, H, cS, ad, ae, af, cT, cU int32
	var cV, ag, h, cW, i, I, cX, ah, ai, aj, cY, cZ, c0, ak, j, c1 int32
	var k, J, c2, al, am, an, c3, c4, c5, ao, K, c6, c7, ap, l, c8 int32
	var n, L, c9, aq, ar, as, da, db, dc, at, o, dd, p, N, de, au int32
	var av, aw, df, dg, dh, ax, q, di, r, O, dj, ay, az, aA, dk, dl int32
	var dm, aB, aC, s, dn, t, P, do, aD, aE, aF, dp, dq, u, dr, aG int32
	var ds, dt, du, aH, v, dv, w, Q, dw, aI, aJ, aK, dx, dy, dz, aL int32
	var R, dA, dB, e, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aM, x, dL int32
	var y, S, dM, aN, aO, aP, dN, dO, aQ, z, dP, A, T, dQ, aR, aS int32
	var aT, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, aU, U, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, B, ep, eq, C, er, aV, es, et, eu, ev, ew int32
	var ex, D, ey, aW, ez, eA, eB, eC, eD, eE int32
	var d, eF, eG, eH, eI, aX, aY, eJ, eK, aZ, eL, eM, eN, eO, eP, eQ int64
	var a0, a1, eR, eS, a2, eT, eU, eV, eW, eX, eY, a3, a4, eZ, e0, a5 int64
	var a6, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, a7, a8, fd int64
	var fe, a9, ff, fg, fh, fi, fj, fk, ba, bb, fl, fm, bc, fn, fo, fp int64
	var fq, fr, fs, bd, be, V, ft, fu, fv, fw, fx, fy, fz, fA, bf, bg int64
	var fB, bh, fC, fD, fE, E, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var bi, bj, fP, fQ, bk, bl, fR, fS, fT, fU, fV, fW, fX, fY, bm, fZ int64
	var f0, bn, bo, f1, f2, f3, f4, f5, f6, f7, f8, W, f9, ga, gb, bp int64
	var bq, br, bs, bt, bu, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn, bv, bw, gp, gq, gr, gs, gt, gu, X, Y, gv, gw, gx, gy, gz int64
	var gA, bx, by, gB, gC, gD, gE, gF, gG, bz, bA, gH, gI, gJ, gK, gL int64
	var gM, bB, bC, gN, gO, gP, gQ, bD, bE, Z, aa, bF, bG, gR, gS, bH int64
	var gT, gU, bI, bJ, gV, gW, gX, gY, bK, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ab, ha, bL, hb, hc, hd, he, hf, hg, hh, hi, bM int64
	var bN, hj, hk, bO, hl, hm, bP, bQ, hn, ho, hp, hq, bR, bS, hr, hs int64
	var bT, ht, hu, hv, hw, bU, bV, hx, hy, hz, hA, bW, bX, hB, hC, bY int64
	var hD, hE, hF, hG, bZ, b0, hH, hI, hJ, hK, b1, b2, hL, hM, b3, hN int64
	var hO, hP, hQ, hR, b4, b5, b6, b7, hS, hT, hU, b8, hV, hW, hX, F int64
	var hY, hZ, h0, h1, h2, h3, b9, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var ca, id, ie, ig, G, ih, ii, ij, ik, il, im, cb, in, io, cc, cd int64
	var ip, iq, ce, cf, ir, is int64
	var it, iu, cg, ch, iv, iw, ci, cj, ix, iy, ck, cl, iz, iA, cm, cn float64
	var iB, iC, co, cp, iD, iE, cq, cr, iF, iG, iH, iI, iJ, iK, iL, cs float64
	var ct, cu, cv, cw, cx, iM, iN, iO, iP, iQ, cy, cz, cA, cB, cC, cD float64
	var cE, cF, cG, cH, cI, cJ, iR, iS, iT, cK, cL, iU, iV, iW, iX, cM float64
	var cN float64
	cO = m.G0
	b = cO - 4832
	m.G0 = b
	if 33030144 <= uint32(b+2784) {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cP-(b+2784)) < 131073 {
		goto t
	}
	Fn8678(m, b+2784)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
t:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	ac = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	it = *(*float64)(unsafe.Add(a, uint32(l3)))
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eF == 7 {
		goto M
	}
	f = ac
N:
	if f == 0 {
		g = ac
		goto O
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = cR
O:
	if g == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[83])))
	if int32(uint32(H)>>16) != g {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ad = c + cS
	ae = H & 65535
	af = ae << 3
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eG
	iu = *(*float64)(unsafe.Add(a, uint32(ad+af+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iu
P:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aX
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eK
	Fn9881(m, b+2480, b+2032, b+2016)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(aZ+-1) {
		goto Q
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto j
	}
R:
	aM = 0
	iM = *(*float64)(unsafe.Add(a, uint32(l3)))
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gr == 7 {
		goto S
	}
	x = aM
T:
	if x == 0 {
		y = aM
		goto U
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dL
U:
	if y == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[84])))
	if int32(uint32(S)>>16) != y {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aN = c + dM
	aO = S & 65535
	aP = aO << 3
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gs
	iN = *(*float64)(unsafe.Add(a, uint32(aN+aP+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iN
V:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = X
	Fn10157(m, b+2736, b+1968, 433120, 4153056)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gw
	aQ = 0
	iO = *(*float64)(unsafe.Add(a, uint32(l3)))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gx == 7 {
		goto W
	}
	z = aQ
X:
	if z == 0 {
		A = aQ
		goto Y
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dP
Y:
	if A == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[85])))
	if int32(uint32(T)>>16) != A {
		goto w
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aR = c + dQ
	aS = T & 65535
	aT = aS << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gy
	iP = *(*float64)(unsafe.Add(a, uint32(aR+aT+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iP
Z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bx
	Fn10157(m, b+2688, b+1936, 368, 4153200)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gG
	Fn9870(m, b+2560, b+1920, b+1904, b+1888)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if bz == 0 {
		goto aa
	}
	if bz != 7 {
		goto x
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(iQ) != 0 {
		goto x
	}
aa:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bA
ab:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gM
	dV = Fn10129(m, b+1856, 139328, 6)
	a = m.M
	if dV != 0 {
		goto ac
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dW == 0 {
		goto ad
	}
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bB
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gO
	Fn10004(m, l0, b+864, b+848)
	a = m.M
b:
	m.G0 = b + 4832
	return
a:
	return
M:
	f = base.I32_trunc_sat_f64_u(it)
	goto N
u:
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eI
	Fn9162(m, b+2496, b+2048, 428560, 4151832)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto P
j:
	ag = 0
	iv = *(*float64)(unsafe.Add(a, uint32(l3)))
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eN == 7 {
		goto ae
	}
	h = ag
af:
	if h == 0 {
		i = ag
		goto ag
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cW
ag:
	if i == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[86])))
	if int32(uint32(I)>>16) != i {
		goto y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ah = c + cX
	ai = I & 65535
	aj = ai << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eO
	iw = *(*float64)(unsafe.Add(a, uint32(ah+aj+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iw
ah:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eS
	Fn9881(m, b+2464, b+816, b+800)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(a2+-1) {
		goto ai
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto z
	}
c:
	ap = 0
	iz = *(*float64)(unsafe.Add(a, uint32(l3)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e9 == 7 {
		goto aj
	}
	l = ap
ak:
	if l == 0 {
		n = ap
		goto al
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = c8
al:
	if n == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[87])))
	if int32(uint32(L)>>16) != n {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aq = c + c9
	ar = L & 65535
	as = ar << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fa
	iA = *(*float64)(unsafe.Add(a, uint32(aq+as+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iA
am:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fe
	Fn9881(m, b+2448, b+640, b+624)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(a9+-1) {
		goto an
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) != 1 {
		goto k
	}
l:
	ax = 0
	iD = *(*float64)(unsafe.Add(a, uint32(l3)))
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fp == 7 {
		goto ao
	}
	q = ax
ap:
	if q == 0 {
		r = ax
		goto aq
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = di
aq:
	if r == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[88])))
	if int32(uint32(O)>>16) != r {
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ay = c + dj
	az = O & 65535
	aA = az << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fq
	iE = *(*float64)(unsafe.Add(a, uint32(ay+aA+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iE
ar:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	Fn10157(m, b+2496, b+512, 130528, 4152408)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = V
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ft
	if 1 < uint64(V+-1) {
		goto as
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto C
	}
D:
	aH = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l3)))
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fL == 7 {
		goto at
	}
	v = aH
au:
	if v == 0 {
		w = aH
		goto av
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dv
av:
	if w == 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[89])))
	if int32(uint32(Q)>>16) != w {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aI = c + dw
	aJ = Q & 65535
	aK = aJ << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fM
	iL = *(*float64)(unsafe.Add(a, uint32(aI+aK+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iL
aw:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	Fn10157(m, b+2656, b+336, 111688, 4152696)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fQ
	Fn10157(m, b+2640, b+320, 368, 4152768)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(l5)))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if bl != 1 {
		goto ax
	}
	e = base.B2i32(bk == 1) & base.F64_eq(ct, cs)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_s(e)
ay:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(bm+-1) {
		goto az
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) != 1 {
		goto d
	}
e:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bn
	bo = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bo
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn9900(m, b+2576, b+224, b+208)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f4
	Fn10157(m, b+2736, b+192, 428560, 4152840)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f8
	Fn9881(m, b+2496, b+176, b+160)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = W
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = f9
	if 1 < uint64(W+-1) {
		goto aA
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto F
	}
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dJ == 0 {
		goto aB
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gl
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
Q:
	if aZ == 0 {
		goto j
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eM
	cV = Fn10003(m, b+2000)
	a = m.M
	if cV != 0 {
		goto R
	}
	goto j
ae:
	h = base.I32_trunc_sat_f64_u(iv)
	goto af
y:
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eQ
	Fn9162(m, b+2496, b+832, 105288, 4151904)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ah
d:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dK == 0 {
		goto aC
	}
	bv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gq
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
z:
	ak = 0
	ix = *(*float64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eV == 7 {
		goto aD
	}
	j = ak
aE:
	if j == 0 {
		k = ak
		goto aF
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = c1
aF:
	if k == 0 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[90])))
	if int32(uint32(J)>>16) != k {
		goto G
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	al = c + c2
	am = J & 65535
	an = am << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eW
	iy = *(*float64)(unsafe.Add(a, uint32(al+an+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iy
aG:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a3
	Fn10157(m, b+2720, b+752, 111688, 4152048)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e0
	Fn10157(m, b+2704, b+736, 368, 4152120)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ck = *(*float64)(unsafe.Add(a, uint32(l5)))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if a6 != 1 {
		goto aH
	}
	if a5 != 1 {
		goto c
	}
	if base.F64_ne(cl, ck) != 0 {
		goto c
	}
	goto e
ai:
	if a2 == 0 {
		goto c
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eU
	c0 = Fn10003(m, b+784)
	a = m.M
	if c0 == 0 {
		goto c
	}
	goto z
aD:
	j = base.I32_trunc_sat_f64_u(ix)
	goto aE
G:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eY
	Fn9162(m, b+2496, b+768, 214592, 4151976)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aG
aH:
	ao = base.I32_wrap_i64(a5)
	K = base.I32_wrap_i64(a6)
	if K&-129 != 67 {
		goto aI
	}
	if ao&-129 == 67 {
		goto aJ
	}
aI:
	if K != ao {
		goto c
	}
	if K != 4 {
		goto aK
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e4
	c6 = Fn10146(m, b+720, b+704)
	a = m.M
	if c6 != 0 {
		goto c
	}
	goto e
aJ:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e8
	c7 = Fn10130(m, b+688, b+672)
	a = m.M
	if c7 != 0 {
		goto e
	}
	goto c
aK:
	if base.I32_trunc_sat_f64_u(cl) != base.I32_trunc_sat_f64_u(ck) {
		goto c
	}
	goto e
aj:
	l = base.I32_trunc_sat_f64_u(iz)
	goto ak
A:
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fc
	Fn9162(m, b+2496, b+656, 105616, 4152192)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto am
k:
	at = 0
	iB = *(*float64)(unsafe.Add(a, uint32(l3)))
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fh == 7 {
		goto aL
	}
	o = at
aM:
	if o == 0 {
		p = at
		goto aN
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dd
aN:
	if p == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[91])))
	if int32(uint32(N)>>16) != p {
		goto H
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	au = c + de
	av = N & 65535
	aw = av << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fi
	iC = *(*float64)(unsafe.Add(a, uint32(au+aw+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iC
aO:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fm
	Fn9881(m, b+2432, b+576, b+560)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(bc+-1) {
		goto aP
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto l
	}
	goto d
an:
	if a9 == 0 {
		goto k
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fg
	dc = Fn10003(m, b+608)
	a = m.M
	if dc != 0 {
		goto l
	}
	goto k
aL:
	o = base.I32_trunc_sat_f64_u(iB)
	goto aM
H:
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fk
	Fn9162(m, b+2496, b+592, 106520, 4152264)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aO
aP:
	if bc == 0 {
		goto d
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fo
	dh = Fn10003(m, b+544)
	a = m.M
	if dh == 0 {
		goto d
	}
	goto l
ao:
	q = base.I32_trunc_sat_f64_u(iD)
	goto ap
B:
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fs
	Fn9162(m, b+2496, b+528, 214592, 4152336)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto ar
C:
	aB = c + l1
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fw
	iF = *(*float64)(unsafe.Add(a, uint32(aB)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = iF
	aC = 0
	iG = *(*float64)(unsafe.Add(a, uint32(l3)))
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fx == 7 {
		goto aQ
	}
	s = aC
aR:
	if s == 0 {
		t = aC
		goto aS
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dn
aS:
	if t == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[92])))
	if int32(uint32(P)>>16) != t {
		goto I
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aD = c + do
	aE = P & 65535
	aF = aE << 3
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fy
	iH = *(*float64)(unsafe.Add(a, uint32(aD+aF+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = iH
aT:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	Fn10157(m, b+2624, b+464, 111688, 4152552)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(l5)))
	fB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Fn9120(m, b+2592, 2)
	a = m.M
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	u = c + base.I32_trunc_sat_f64_u(iJ)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(fB)
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = iI
	dr = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dr)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if aG != 0 {
		goto aU
	}
	ds = Fn10115(m, 462080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(ds)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fE
	Fn9394(m, b+2496, b+448, 2276808, b+432)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
aV:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = E
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fK
	Fn9876(m, b+2688, b+416, b+400, b+384, b+368)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto ay
as:
	if V == 0 {
		goto D
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	dm = Fn10003(m, b+496)
	a = m.M
	if dm == 0 {
		goto D
	}
	goto C
aQ:
	s = base.I32_trunc_sat_f64_u(iG)
	goto aR
I:
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fA
	Fn9162(m, b+2496, b+480, 214592, 4152480)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aT
aU:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(aG)
	goto aV
at:
	v = base.I32_trunc_sat_f64_u(iK)
	goto au
E:
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fO
	Fn9162(m, b+2496, b+352, 214592, 4152624)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aw
ax:
	aL = base.I32_wrap_i64(bk)
	R = base.I32_wrap_i64(bl)
	if R&-129 != 67 {
		goto aW
	}
	if aL&-129 == 67 {
		fR = *(*int64)(unsafe.Add(a, uint32(b)+2648))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = fR
		fS = *(*int64)(unsafe.Add(a, uint32(b)+2640))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = fT
		fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = fU
		dA = Fn10130(m, b+272, b+256)
		a = m.M
		e = dA
		goto h
	}
aW:
	if R != aL {
		e = 0
		goto h
	}
	if R == 4 {
		fV = *(*int64)(unsafe.Add(a, uint32(b)+2648))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = fV
		fW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = fY
		dB = Fn10146(m, b+304, b+288)
		a = m.M
		e = base.B2i32(dB == 0)
		goto h
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(ct) == base.I32_trunc_sat_f64_u(cs))
	goto h
az:
	if bm == 0 {
		goto d
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f0
	dC = Fn10003(m, b+240)
	a = m.M
	if dC == 0 {
		goto d
	}
	goto e
F:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn10157(m, b+2496, b+128, 462056, 4152912)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bt
	bu = 4683505568197902336
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ge
	Fn9876(m, b+2496, b+112, b+96, b+80, b+64)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gh
	goto m
aA:
	if W == 0 {
		goto m
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gb
	dG = Fn10003(m, b+144)
	a = m.M
	if dG == 0 {
		goto m
	}
	goto F
aB:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gn
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
S:
	x = base.I32_trunc_sat_f64_u(iM)
	goto T
v:
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gu
	Fn9162(m, b+2496, b+1984, 268120, 4152984)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto V
W:
	z = base.I32_trunc_sat_f64_u(iO)
	goto X
w:
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gA
	Fn9162(m, b+2496, b+1952, 214592, 4153128)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto Z
x:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gI
	Fn10157(m, b+2752, b+1872, 139696, 4153272)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gK
	goto ab
ac:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gQ
	Fn10157(m, b+2768, b+1840, 430584, 4153344)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bD
	Fn10157(m, b+2496, b+1824, 428544, 4153416)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Z
	Fn10157(m, b+2496, b+1808, 104480, 4153488)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bF
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gS
	Fn9881(m, b+2320, b+1792, b+1776)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(bH+-1) {
		goto aX
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto n
	}
aY:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gY
	Fn10157(m, b+2496, b+1744, 214592, 4153560)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bK
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gZ
	if base.I32_wrap_i64(bK) != 9 {
		goto aZ
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g1
	Fn8799(m, b+2496, b+1712)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g3
a0:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g9
	Fn10157(m, b+2496, b+1696, 3152, 4153704)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ab
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ha
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cA = *(*float64)(unsafe.Add(a, uint32(l4)))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if ab != 1 {
		goto a1
	}
	if bL != 1 {
		goto f
	}
	if base.F64_eq(cB, cA) != 0 {
		goto i
	}
f:
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 0 {
		goto a2
	}
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hk
	Fn10004(m, l0, b+928, b+912)
	a = m.M
	goto b
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 0 {
		goto a3
	}
	bI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gW
	Fn10004(m, l0, b+896, b+880)
	a = m.M
	goto b
aX:
	if bH == 0 {
		goto n
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gU
	d1 = Fn10003(m, b+1760)
	a = m.M
	if d1 != 0 {
		goto aY
	}
	goto n
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aZ:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g5
	Fn10157(m, b+2496, b+1728, 46288, 4153632)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g7
	goto a0
i:
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bO+-1) {
		goto a4
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) != 1 {
		goto o
	}
a5:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hq
	Fn10157(m, b+2496, b+1600, 104504, 4153776)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bR
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hs
	Fn9881(m, b+2256, b+1584, b+1568)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(bT+-1) {
		goto a6
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto J
	}
p:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hA
	Fn10157(m, b+2496, b+1488, 104592, 4153848)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bW
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hC
	Fn9881(m, b+2224, b+1472, b+1456)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(bY+-1) {
		goto a7
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto K
	}
q:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hK
	Fn10157(m, b+2496, b+1376, 104688, 4153920)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b1
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hM
	Fn9881(m, b+2192, b+1360, b+1344)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(b3+-1) {
		goto a8
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto L
	}
g:
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eE == 0 {
		goto a9
	}
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ce
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ce
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = is
	Fn10004(m, l0, b+992, b+976)
	a = m.M
	goto b
a1:
	aU = base.I32_wrap_i64(bL)
	U = base.I32_wrap_i64(ab)
	if U&-129 != 67 {
		goto ba
	}
	if aU&-129 == 67 {
		goto bb
	}
ba:
	if U != aU {
		goto f
	}
	if U != 4 {
		goto bc
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = he
	d7 = Fn10146(m, b+1680, b+1664)
	a = m.M
	if d7 == 0 {
		goto i
	}
	goto f
bc:
	if base.I32_trunc_sat_f64_u(cB) == base.I32_trunc_sat_f64_u(cA) {
		goto i
	}
	goto f
bb:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hi
	d8 = Fn10130(m, b+1648, b+1632)
	a = m.M
	if d8 == 0 {
		goto f
	}
	goto i
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eb == 0 {
		goto bd
	}
	bP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bP
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bP
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ho
	Fn10004(m, l0, b+960, b+944)
	a = m.M
	goto b
a4:
	if bO == 0 {
		goto o
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hm
	ea = Fn10003(m, b+1616)
	a = m.M
	if ea != 0 {
		goto a5
	}
	goto o
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
J:
	hv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hw
	ef = Fn10129(m, b+1536, 6328, 7)
	a = m.M
	if ef == 0 {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eg == 0 {
		goto be
	}
	bU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bU
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bU
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hy
	Fn10004(m, l0, b+1520, b+1504)
	a = m.M
	goto b
a6:
	if bT == 0 {
		goto p
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hu
	ee = Fn10003(m, b+1552)
	a = m.M
	if ee == 0 {
		goto p
	}
	goto J
be:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
K:
	hF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hG
	ek = Fn10129(m, b+1424, 127608, 1)
	a = m.M
	if ek == 0 {
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if el == 0 {
		goto bf
	}
	bZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bZ
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bZ
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hI
	Fn10004(m, l0, b+1408, b+1392)
	a = m.M
	goto b
a7:
	if bY == 0 {
		goto q
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hE
	ej = Fn10003(m, b+1440)
	a = m.M
	if ej == 0 {
		goto q
	}
	goto K
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(l1)
	B = c + l1
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(B)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hP
	iR = *(*float64)(unsafe.Add(a, uint32(B)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = iR
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hR
	Fn10157(m, b+2496, b+1312, 214592, 4153992)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b4
	Fn10157(m, b+2496, b+1296, 136616, 4154064)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b6
	hS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hT
	Fn9120(m, b+2656, 2)
	a = m.M
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	C = c + base.I32_trunc_sat_f64_u(iS)
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(hU)
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = iT
	er = 1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(er)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if aV != 0 {
		goto bg
	}
	es = Fn10115(m, 462104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(es)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b8
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hX
	Fn9394(m, b+2496, b+1280, 2276880, b+1264)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
bh:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = F
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = F
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h3
	Fn9876(m, b+2160, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(b9+-1) {
		goto bi
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) != 1 {
		goto r
	}
s:
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eD == 0 {
		goto bj
	}
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cc
	cd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cc
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iq
	Fn10004(m, l0, b+1024, b+1008)
	a = m.M
	goto b
a8:
	if b3 == 0 {
		goto g
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hO
	eo = Fn10003(m, b+1328)
	a = m.M
	if eo == 0 {
		goto g
	}
	goto L
bg:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(aV)
	goto bh
r:
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(B)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = h6
	iU = *(*float64)(unsafe.Add(a, uint32(B)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = iU
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h8
	Fn10157(m, b+2608, b+1168, 214592, 4154136)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ia
	Fn10157(m, b+2496, b+1152, 136616, 4154208)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ib
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iV
	iW = *(*float64)(unsafe.Add(a, uint32(l5)))
	ic = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Fn9120(m, b+2512, 2)
	a = m.M
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	D = c + base.I32_trunc_sat_f64_u(iX)
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ic)
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = iW
	ey = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(ey)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if aW != 0 {
		goto bk
	}
	ez = Fn10115(m, 462128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ez)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ca
	id = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ig
	Fn9394(m, b+2496, b+1136, 2276952, b+1120)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
bl:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = G
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = im
	Fn9876(m, b+2112, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(cb+-1) {
		goto bm
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto g
	}
	goto s
bi:
	if b9 == 0 {
		goto r
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h5
	ev = Fn10003(m, b+1184)
	a = m.M
	if ev != 0 {
		goto s
	}
	goto r
bk:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(aW)
	goto bl
bm:
	if cb == 0 {
		goto g
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = io
	eC = Fn10003(m, b+1040)
	a = m.M
	if eC == 0 {
		goto g
	}
	goto s
bj:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn9965(m *base.Module) {
	a := m.M
	var h, i, b, j, e, f, k, c, d, l, g int32
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	if h != -1 {
		goto c
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn8692(m, b+12, b+8)
	a = m.M
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto d
	}
	g = 35132392
e:
	*(*int32)(unsafe.Add(a, _consts[96])) = g
	m.G0 = b + 16
c:
	return
a:
	Fn9820(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e + 1
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn8671(m, k)
	a = m.M
	if c == 0 {
		goto b
	}
	d = Fn8675(m, f, 4)
	a = m.M
	if d != 0 {
		goto f
	}
	Fn8673(m, c)
	a = m.M
b:
	Fn9820(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = Fn8691(m, d, c)
	a = m.M
	if l == 0 {
		g = d
		goto e
	}
	Fn8673(m, c)
	a = m.M
	Fn8673(m, d)
	a = m.M
	goto a
}
