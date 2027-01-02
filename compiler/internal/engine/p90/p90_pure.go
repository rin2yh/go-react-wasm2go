package p90

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p89"
	"unsafe"
)

func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, ac, ad, d, e, ae, g, f, h, af, ag, ah, o, i int32
	var ai, p, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, q, dc, dd, de, r, df, dg, dh, s, di, dj int32
	var dk, t, dl, dm, dn, u, do, dp, dq, dr, ds, dt, v, du, dv, dw int32
	var w, dx, dy, dz, x, dA, dB, dC, y, dD, dE, dF, z, dG, dH, dI int32
	var dJ, dK, dL, A, dM, dN, dO, B, dP, dQ, dR, C, dS, dT, dU, dV int32
	var dW, D, dX, dY, dZ, E, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, F, G, eB, H, I int32
	var eC, J, K, eD, L, N, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var c, fM, fN, O, fO, fP, fQ, P, Q, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int64
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int64
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB int64
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int64
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int64
	var la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int64
	var lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV int64
	var lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf int64
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int64
	var mw, mx, my, mz, mA, mB, R, j, mC, S, T, k, mD, U, V, l int64
	var mE, W, X, n, mF, Y, Z int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP float64
	aa = m.G0
	b = aa - 5664
	m.G0 = b
	if 33030144 <= uint32(b+3616) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ab-(b+3616)) < 131073 {
		goto b
	}
	Fn8678(m, b+3616)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	ad = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 8)
	a = m.M
	ae = Fn10113(m, d+3130, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + g
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(ae)
	Fn10056(m, e)
	a = m.M
	af = Fn10113(m, d+3065, ad)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(af)
	Fn10056(m, e)
	a = m.M
	ag = Fn10113(m, d+3084, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(ag)
	Fn10056(m, e)
	a = m.M
	ah = Fn10113(m, d+3118, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+128)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+120)) = base.F64_convert_i32_u(ah)
	Fn10056(m, e)
	a = m.M
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = fN
	o = 2
	Fn9120(m, b+3584, o)
	a = m.M
	mG = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	i = g + base.I32_trunc_sat_f64_u(mG)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ai)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	if p != 0 {
		goto c
	}
	aj = Fn10115(m, 445304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(aj)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = O
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fQ
	Fn9394(m, b+2496, b+2400, 2262336, b+2384)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = P
	Q = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Q
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = P
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fU
	Fn9304(m, b+2496, b+2368, b+2352, b+2336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if am == 6 {
		goto e
	}
	an = Fn10113(m, d+3068, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(an)
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 0 {
		goto f
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fY
	Fn9166(m, b+3600, b+2320, 107648, b+2304, 3845832, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if aq == 6 {
		goto g
	}
	ar = Fn10113(m, d+3090, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(ar)
g:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as == 0 {
		goto h
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = f2
	Fn9166(m, b+2496, b+2288, 107688, b+2272, 3846192, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = f4
	au = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if au == 6 {
		goto i
	}
	av = Fn10113(m, d+3113, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(av)
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 0 {
		goto j
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f8
	Fn9166(m, b+2496, b+2256, 102104, b+2240, 3846768, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ga
	ay = *(*int32)(unsafe.Add(a, uint32(b)+3528))
	if ay == 6 {
		goto k
	}
	az = Fn10113(m, d+3069, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(az)
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA == 0 {
		goto l
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ge
	Fn9166(m, b+2496, b+2224, 107792, b+2208, 3846912, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gg
	aC = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if aC == 6 {
		goto m
	}
	aD = Fn10113(m, d+3073, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(aD)
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto n
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gk
	Fn9166(m, b+2496, b+2192, 107744, b+2176, 3847056, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gm
	aG = *(*int32)(unsafe.Add(a, uint32(b)+3496))
	if aG == 6 {
		goto o
	}
	aH = Fn10113(m, d+3061, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(aH)
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI == 0 {
		goto p
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gr
	Fn9166(m, b+2496, b+2160, 108184, b+2144, 3848496, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gt
	aK = *(*int32)(unsafe.Add(a, uint32(b)+3480))
	if aK == 6 {
		goto q
	}
	aL = Fn10113(m, d+3108, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(aL)
q:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM == 0 {
		goto r
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gx
	Fn9166(m, b+2496, b+2128, 445352, b+2112, 3848856, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = gz
	aO = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if aO == 0 {
		goto s
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gD
	Fn9166(m, b+2496, b+2096, 445328, b+2080, 3848928, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+3464))
	if aQ == 6 {
		goto t
	}
	aR = Fn10113(m, d+3099, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(aR)
t:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS == 0 {
		goto u
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gH
	Fn9166(m, b+2496, b+2064, 108240, b+2048, 3850224, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gJ
	aU = *(*int32)(unsafe.Add(a, uint32(b)+3448))
	if aU == 6 {
		goto v
	}
	aV = Fn10113(m, d+3063, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(aV)
v:
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW == 0 {
		goto w
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gN
	Fn9166(m, b+2496, b+2032, 108304, b+2016, 3850512, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gP
	aY = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if aY == 6 {
		goto x
	}
	aZ = Fn10113(m, d+3083, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(aZ)
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 == 0 {
		goto y
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gT
	Fn9166(m, b+2496, b+2000, 108368, b+1984, 3851664, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gV
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	if a2 == 6 {
		goto z
	}
	a3 = Fn10113(m, d+3058, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(a3)
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto A
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gZ
	Fn9166(m, b+2496, b+1968, 100056, b+1952, 3852168, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = g1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+3400))
	if a6 == 6 {
		goto B
	}
	a7 = Fn10113(m, d+3059, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(a7)
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 == 0 {
		goto C
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g5
	Fn9166(m, b+2496, b+1936, 108440, b+1920, 3852456, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = g7
	g8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = g8
	mH = *(*float64)(unsafe.Add(a, uint32(f)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = mH
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba == 0 {
		goto D
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hc
	Fn9166(m, b+2496, b+1904, 108528, b+1888, 3853032, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = he
	bc = *(*int32)(unsafe.Add(a, uint32(b)+3384))
	if bc == 6 {
		goto E
	}
	bd = Fn10113(m, d+3117, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(bd)
E:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be == 0 {
		goto F
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hi
	Fn9166(m, b+2496, b+1872, 100080, b+1856, 3853968, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hk
	bg = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	if bg == 6 {
		goto G
	}
	bh = Fn10113(m, d+3120, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(bh)
G:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto H
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ho
	Fn9166(m, b+2496, b+1840, 108592, b+1824, 3854544, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hq
	bk = *(*int32)(unsafe.Add(a, uint32(b)+3352))
	if bk == 6 {
		goto I
	}
	bl = Fn10113(m, d+3128, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(bl)
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm == 0 {
		goto J
	}
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hu
	Fn9166(m, b+2496, b+1808, 107344, b+1792, 3855120, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hw
	bo = *(*int32)(unsafe.Add(a, uint32(b)+3336))
	if bo == 6 {
		goto K
	}
	bp = Fn10113(m, d+3126, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(bp)
K:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq == 0 {
		goto L
	}
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hA
	Fn9166(m, b+2496, b+1776, 108744, b+1760, 3855480, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hC
	bs = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if bs == 6 {
		goto M
	}
	bt = Fn10113(m, d+3082, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(bt)
M:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu == 0 {
		goto N
	}
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hG
	Fn9166(m, b+2496, b+1744, 108800, b+1728, 3855624, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hI
	bw = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if bw == 6 {
		goto O
	}
	bx = Fn10113(m, d+3125, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(bx)
O:
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by == 0 {
		goto P
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hM
	Fn9166(m, b+2496, b+1712, 100280, b+1696, 3856848, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hO
	bA = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if bA == 6 {
		goto Q
	}
	bB = Fn10113(m, d+3124, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(bB)
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC == 0 {
		goto R
	}
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hS
	Fn9166(m, b+2496, b+1680, 108880, b+1664, 3857856, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hU
	bE = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if bE == 6 {
		goto S
	}
	bF = Fn10113(m, d+3067, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(bF)
S:
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG == 0 {
		goto T
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hY
	Fn9166(m, b+2496, b+1648, 108920, b+1632, 3858864, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = h0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+3256))
	if bI == 6 {
		goto U
	}
	bJ = Fn10113(m, d+3103, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(bJ)
U:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK == 0 {
		goto V
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h4
	Fn9166(m, b+2496, b+1616, 108976, b+1600, 3859368, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = h6
	bM = *(*int32)(unsafe.Add(a, uint32(b)+3240))
	if bM == 6 {
		goto W
	}
	bN = Fn10113(m, d+3100, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(bN)
W:
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bO == 0 {
		goto X
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ia
	Fn9166(m, b+2496, b+1584, 109024, b+1568, 3859656, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ic
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if bQ == 6 {
		goto Y
	}
	bR = Fn10113(m, d+3116, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(bR)
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS == 0 {
		goto Z
	}
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ih
	Fn9166(m, b+2496, b+1552, 102592, b+1536, 3860232, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ij
	bU = *(*int32)(unsafe.Add(a, uint32(b)+3208))
	if bU == 6 {
		goto aa
	}
	bV = Fn10113(m, d+3110, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(bV)
aa:
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bW == 0 {
		goto ab
	}
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = in
	Fn9166(m, b+2496, b+1520, 109096, b+1504, 3860448, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ip
	bY = *(*int32)(unsafe.Add(a, uint32(b)+3192))
	if bY == 6 {
		goto ac
	}
	bZ = Fn10113(m, d+3109, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(bZ)
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 == 0 {
		goto ad
	}
	iq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = it
	Fn9166(m, b+2496, b+1488, 99944, b+1472, 3861744, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iv
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if b2 == 6 {
		goto ae
	}
	b3 = Fn10113(m, d+3096, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(b3)
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 == 0 {
		goto af
	}
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iz
	Fn9166(m, b+2496, b+1456, 109176, b+1440, 3862536, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iB
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if b6 == 6 {
		goto ag
	}
	b7 = Fn10113(m, d+3080, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(b7)
ag:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 == 0 {
		goto ah
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iF
	Fn9166(m, b+2496, b+1424, 107912, b+1408, 3862680, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iH
	ca = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if ca == 6 {
		goto ai
	}
	cb = Fn10113(m, d+3107, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(cb)
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc == 0 {
		goto aj
	}
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iL
	Fn9166(m, b+2496, b+1392, 108032, b+1376, 3862896, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iN
	ce = *(*int32)(unsafe.Add(a, uint32(b)+3128))
	if ce == 6 {
		goto ak
	}
	cf = Fn10113(m, d+3104, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(cf)
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cg == 0 {
		goto al
	}
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iR
	Fn9166(m, b+2496, b+1360, 109272, b+1344, 3865272, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iT
	ci = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if ci == 6 {
		goto am
	}
	cj = Fn10113(m, d+3066, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(cj)
am:
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck == 0 {
		goto an
	}
	iU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iX
	Fn9166(m, b+2496, b+1328, 109312, b+1312, 3866280, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iZ
	cm = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if cm == 6 {
		goto ao
	}
	cn = Fn10113(m, d+3122, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(cn)
ao:
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co == 0 {
		goto ap
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i3
	Fn9166(m, b+2496, b+1296, 98272, b+1280, 3866496, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = i5
	cq = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if cq == 6 {
		goto aq
	}
	cr = Fn10113(m, d+3121, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(cr)
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cs == 0 {
		goto ar
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i9
	Fn9166(m, b+2496, b+1264, 99704, b+1248, 3868008, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jb
	cu = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if cu == 6 {
		goto as
	}
	cv = Fn10113(m, d+3094, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(cv)
as:
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw == 0 {
		goto at
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jf
	Fn9166(m, b+2496, b+1232, 109416, b+1216, 3868656, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jh
	cy = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if cy == 6 {
		goto au
	}
	cz = Fn10113(m, d+3129, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(cz)
au:
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA == 0 {
		goto av
	}
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jl
	Fn9166(m, b+2496, b+1200, 107368, b+1184, 3869376, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jn
	cC = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if cC == 6 {
		goto aw
	}
	cD = Fn10113(m, d+3079, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(cD)
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cE == 0 {
		goto ax
	}
	jo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jr
	Fn9166(m, b+2496, b+1168, 107960, b+1152, 3869520, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jt
	cG = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if cG == 6 {
		goto ay
	}
	cH = Fn10113(m, d+3127, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(cH)
ay:
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cI == 0 {
		goto az
	}
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jx
	Fn9166(m, b+2496, b+1136, 102624, b+1120, 3869880, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jz
	cK = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if cK == 6 {
		goto aA
	}
	cL = Fn10113(m, d+3078, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(cL)
aA:
	cM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cM == 0 {
		goto aB
	}
	jA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jD
	Fn9166(m, b+2496, b+1104, 107984, b+1088, 3870024, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jF
	cO = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if cO == 6 {
		goto aC
	}
	cP = Fn10113(m, d+3071, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(cP)
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cQ == 0 {
		goto aD
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jJ
	Fn9166(m, b+2496, b+1072, 107816, b+1056, 3870168, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jL
	cS = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if cS == 6 {
		goto aE
	}
	cT = Fn10113(m, d+3072, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(cT)
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cU == 0 {
		goto aF
	}
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jP
	Fn9166(m, b+2496, b+1040, 107840, b+1024, 3870312, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jR
	cW = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if cW == 6 {
		goto aG
	}
	cX = Fn10113(m, d+3092, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(cX)
aG:
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY == 0 {
		goto aH
	}
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jV
	Fn9166(m, b+2496, b+1008, 109632, b+992, 3870600, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jX
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if c0 == 6 {
		goto aI
	}
	c1 = Fn10113(m, d+3057, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(c1)
aI:
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c2 == 0 {
		goto aJ
	}
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j1
	Fn9166(m, b+2496, b+976, 105472, b+960, 3871680, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = j3
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if c4 == 6 {
		goto aK
	}
	c5 = Fn10113(m, d+3101, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(c5)
aK:
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c6 == 0 {
		goto aL
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j7
	Fn9166(m, b+2496, b+944, 109720, b+928, 3872040, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = j9
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if c8 == 6 {
		goto aM
	}
	c9 = Fn10113(m, d+3064, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(c9)
aM:
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da == 0 {
		goto aN
	}
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kd
	Fn9166(m, b+2496, b+912, 109776, b+896, 3872544, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kf
	q = 0
	dc = Fn10113(m, d+3060, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd == q {
		goto aO
	}
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kj
	Fn9166(m, b+2496, b+880, 108488, b+864, 3872976, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kl
	r = 0
	df = Fn10113(m, d+3093, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(df)
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dg == r {
		goto aP
	}
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kp
	Fn9166(m, b+2496, b+848, 109840, b+832, 3873264, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kr
	s = 0
	di = Fn10113(m, d+3114, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(di)
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dj == s {
		goto aQ
	}
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kv
	Fn9166(m, b+2496, b+816, 102128, b+800, 3873840, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kx
	t = 0
	dl = Fn10113(m, d+3074, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dm == t {
		goto aR
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kB
	Fn9166(m, b+2496, b+784, 107864, b+768, 3873984, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kD
	u = 0
	do = Fn10113(m, d+3075, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(do)
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dp == u {
		goto aS
	}
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kH
	Fn9166(m, b+2496, b+752, 107888, b+736, 3874128, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kJ
	dr = Fn10113(m, d+3106, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ds == 0 {
		goto aT
	}
	kK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kN
	Fn9166(m, b+2496, b+720, 108072, b+704, 3874488, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kP
	v = 0
	du = Fn10113(m, d+3081, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(du)
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dv == v {
		goto aU
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kT
	Fn9166(m, b+2496, b+688, 108056, b+672, 3874632, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kV
	w = 0
	dx = Fn10113(m, d+3091, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dy == w {
		goto aV
	}
	kW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kZ
	Fn9166(m, b+2496, b+656, 110008, b+640, 3875064, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = k1
	x = 0
	dA = Fn10113(m, d+3112, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dB == x {
		goto aW
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k5
	Fn9166(m, b+2496, b+624, 99976, b+608, 3876216, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = k7
	y = 0
	dD = Fn10113(m, d+3053, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dE == y {
		goto aX
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lb
	Fn9166(m, b+2496, b+592, 110224, b+576, 3876936, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ld
	z = 0
	dG = Fn10113(m, d+3115, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dH == z {
		goto aY
	}
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lh
	Fn9166(m, b+2496, b+560, 101840, b+544, 3877512, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lj
	dJ = Fn10113(m, d+3088, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dK == 0 {
		goto aZ
	}
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ln
	Fn9166(m, b+2496, b+528, 110112, b+512, 3877728, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lp
	A = 0
	dM = Fn10113(m, d+3102, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dN == A {
		goto a0
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lt
	Fn9166(m, b+2496, b+496, 110088, b+480, 3878160, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lv
	B = 0
	dP = Fn10113(m, d+3056, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dQ == B {
		goto a1
	}
	lw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lz
	Fn9166(m, b+2496, b+464, 110368, b+448, 3879888, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lB
	C = 0
	dS = Fn10113(m, d+3054, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dT == C {
		goto a2
	}
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lF
	Fn9166(m, b+2496, b+432, 110496, b+416, 3881040, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = lH
	dV = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if dV == 0 {
		goto a3
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lL
	Fn9166(m, b+2496, b+400, 110424, b+384, 3881112, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	D = 0
	dX = Fn10113(m, d+3086, D)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dY == D {
		goto a4
	}
	lM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lP
	Fn9166(m, b+2496, b+368, 110064, b+352, 3882048, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lR
	E = 0
	d0 = Fn10113(m, d+3087, E)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d1 == E {
		goto a5
	}
	lS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lV
	Fn9166(m, b+2496, b+336, 110136, b+320, 3882552, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lX
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if d3 == 6 {
		goto a6
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = Fn10113(m, d5+3085, d4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(d6)
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 0 {
		goto a7
	}
	lY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l5
	Fn9166(m, b+2496, b+304, 110040, b+288, 3882912, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = l7
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if d9 == 6 {
		goto a8
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = Fn10113(m, eb+3077, ea)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(ec)
a8:
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ed == 0 {
		goto a9
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mb
	Fn9166(m, b+2496, b+272, 107936, b+256, 3883056, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = md
	ef = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	if ef == 6 {
		goto ba
	}
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = Fn10113(m, eg+3095, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(eh)
ba:
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ei == 0 {
		goto bb
	}
	me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mh
	Fn9166(m, b+2496, b+240, 110152, b+224, 3883128, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mj
	ek = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if ek == 6 {
		goto bc
	}
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	en = Fn10113(m, em+3070, el)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(en)
bc:
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eo == 0 {
		goto bd
	}
	mk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mn
	Fn9166(m, b+2496, b+208, 107768, b+192, 3883272, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mp
	eq = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if eq == 6 {
		goto be
	}
	er = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	et = Fn10113(m, es+3076, er)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(et)
be:
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eu == 0 {
		goto bf
	}
	mq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mt
	Fn9166(m, b+2496, b+176, 108008, b+160, 3883416, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mv
	ew = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if ew == 6 {
		goto bg
	}
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = Fn10113(m, ex+3131, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(ey)
bg:
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ez == 0 {
		goto bh
	}
	mw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mz
	Fn9166(m, b+2496, b+144, 445456, b+128, 3885072, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(F)
	G = g + F
	R = int64(*(*uint8)(unsafe.Add(a, uint32(G)+2016)))
	mI = *(*float64)(unsafe.Add(a, uint32(G)+2008))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = R
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn9881(m, b+2496, b+112, b+96)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	S = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = mJ
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto bi
	}
	Fn10056(m, e)
	a = m.M
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(H)
	I = g + H
	T = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2032)))
	mK = *(*float64)(unsafe.Add(a, uint32(I)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = T
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mD
	Fn9881(m, b+2496, b+80, b+64)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	mL = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	U = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = mL
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto bj
	}
	Fn10056(m, e)
	a = m.M
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(J)
	K = g + J
	V = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2048)))
	mM = *(*float64)(unsafe.Add(a, uint32(K)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = V
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mE
	Fn9881(m, b+2496, b+48, b+32)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	mN = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	W = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(f)+88)) = mN
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto bk
	}
	Fn10056(m, e)
	a = m.M
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(L)
	N = g + L
	X = int64(*(*uint8)(unsafe.Add(a, uint32(N)+2064)))
	mO = *(*float64)(unsafe.Add(a, uint32(N)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = X
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mF
	Fn9881(m, b+2496, b+16, b)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	mP = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*uint8)(unsafe.Add(a, uint32(f)+112)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = mP
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto bl
	}
	Fn10056(m, e)
	a = m.M
bl:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 5664
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
bh:
	Fn10017(m, 42, 96824)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn10017(m, 42, 96824)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10017(m, 42, 96824)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn10017(m, 42, 96824)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn10017(m, 42, 96824)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn10017(m, 42, 96824)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn10017(m, 42, 96824)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn10017(m, 42, 96824)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn10017(m, 42, 96824)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn10017(m, 42, 96824)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn10017(m, 42, 96824)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 96824)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn10017(m, 42, 96824)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn10017(m, 42, 96824)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn10017(m, 42, 96824)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 96824)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96824)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 42, 96824)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn10017(m, 42, 96824)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cS, b, cT, cU, cV, cW, aB, c, o, cX, p, S, cY, aC, aD, aE int32
	var cZ, c0, c1, c2, aF, q, c3, r, T, c4, aG, aH, aI, c5, c6, aJ int32
	var s, c7, t, U, c8, aK, aL, aM, c9, da, aN, u, db, v, V, dc int32
	var aO, aP, aQ, dd, de, df, aR, aS, aT, aU, w, dg, x, W, dh, aV int32
	var aW, aX, di, dj, dk, dl, dm, dn, do, dp, aY, y, dq, z, X, dr int32
	var aZ, a0, a1, ds, dt, du, dv, dw, dx, dy, a2, a3, Y, e, a4, dz int32
	var dA, a5, dB, Z, dC, dD, dE, a6, dF, dG, dH, A, n, dI, a7, aa int32
	var k, dJ, dK, dL, a8, a9, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var ba, dW, bb, dX, bc, B, dY, C, ab, dZ, bd, be, bf, d0, bg, d1 int32
	var D, d2, bh, d3, d4, d5, d6, d7, bi, E, d8, F, ac, d9, bj, bk int32
	var bl, ea, bm, G, eb, H, ad, ec, bn, bo, bp, ed, ee, ef, bq, I int32
	var eg, J, ae, eh, br, bs, bt, ei, ej, bu, K, ek, L, af, el, bv int32
	var bw, bx, em, by, N, en, O, ag, eo, bz, bA, bB, ep, eq, er, es int32
	var d, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, bC, bD, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, ah, ai, P, Q, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, aj, eZ, e0, e1, e2, e3, e4, e5, ak int64
	var e6, bE, bF, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, bG, bH, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, bI, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, bJ, bK, fA, fB, bL, f, fC, fD, fE, bM, fF, bN, bO int64
	var fG, fH, fI, fJ, g, fK, fL, fM, fN, h, bP, bQ, fO, fP, fQ, fR int64
	var fS, bR, bS, fT, bT, fU, bU, al, am, bV, fV, fW, bW, bX, an, bY int64
	var R, i, ao, bZ, b0, fX, fY, fZ, f0, f1, f2, f3, f4, b1, b2, f5 int64
	var f6, b3, b4, b5, f7, f8, f9, ga, b6, b7, gb, gc, gd, ge, b8, b9 int64
	var gf, ca, cb, gg, gh, cc, j, gi, ap, cd, gj, gk, aq, ar, as, gl int64
	var ce, cf, cg, gm, gn, gp, gq, gr, gs, gt, gu, gv, ch, ci, gw, cj int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, ck, cl, gQ, gR, gS, gT, gU, gV, cm, cn, co, cp, cq int64
	var cr, gW, gX, gY, gZ, g0, g1, cs, ct, g2, g3, g4, g5, g6, g7, at int64
	var au, cu, cv, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, cw, cx, hi int64
	var hj, hk, hl, hm, hn, cy, cz, av, aw, cA, cB, cC, cD, ho, hp, hq int64
	var hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, cE, cF, hC, hD, hE, l, cG, ax, cH, cI float64
	var ay, cJ, hF, hG, hH, hI, hJ, cK, hK, hL, cL, cM, hM, hN, hO, hP float64
	var hQ, cN, hR, hS, cO, hT, az, aA, hU, cP, cQ, hV, hW, hX, hY, hZ float64
	var h0, h1, h2, cR, h3, h4, h5, h6, h7, h8 float64
	cS = m.G0
	b = cS - 4000
	m.G0 = b
	if 33030144 <= uint32(b+1936) {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cT-(b+1936)) < 131073 {
		goto m
	}
	Fn8678(m, b+1936)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
m:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV == 0 {
		goto L
	}
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ew
	Fn9166(m, b+1920, b+1360, 139232, b+1344, 3376968, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ey
	aB = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	hw = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto M
	}
	o = aB
N:
	if o == 0 {
		p = aB
		goto O
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cX
O:
	if p == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[4])))
	if int32(uint32(S)>>16) != p {
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aC = c + cY
	aD = S & 65535
	aE = aD << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eA
	hx = *(*float64)(unsafe.Add(a, uint32(aC+aE+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = hx
P:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eE
	Fn9881(m, b+1888, b+1312, b+1296)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if c1 == 0 {
		goto Q
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eI
	Fn9166(m, b+1872, b+1280, 139248, b+1264, 3377112, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eK
	aF = 0
	hy = *(*float64)(unsafe.Add(a, uint32(l2)))
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eL == 7 {
		goto R
	}
	q = aF
S:
	if q == 0 {
		r = aF
		goto T
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = c3
T:
	if r == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[5])))
	if int32(uint32(T)>>16) != r {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aG = c + c4
	aH = T & 65535
	aI = aH << 3
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eM
	hz = *(*float64)(unsafe.Add(a, uint32(aG+aI+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = hz
U:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ah
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = P
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ai
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = P
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eU
	Fn9924(m, b+3984, b+1232, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aJ = 0
	hA = *(*float64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eV == 7 {
		goto V
	}
	s = aJ
W:
	if s == 0 {
		t = aJ
		goto X
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = c7
X:
	if t == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[6])))
	if int32(uint32(U)>>16) != t {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aK = c + c8
	aL = U & 65535
	aM = aL << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eW
	hB = *(*float64)(unsafe.Add(a, uint32(aK+aM+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = hB
Y:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aj
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eZ
	if 1 < uint64(aj+-1) {
		goto Z
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto q
	}
d:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	cR = *(*float64)(unsafe.Add(a, uint32(l4)))
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ct != 1 {
		goto aa
	}
	if base.F64_eq(cR, float64(141)) != 0 {
		goto r
	}
s:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hd
	bu = 0
	h5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if he == 7 {
		goto ab
	}
	K = bu
ac:
	if K == 0 {
		L = bu
		goto ad
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = ek
ad:
	if L == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[7])))
	if int32(uint32(af)>>16) != L {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bv = c + el
	bw = af & 65535
	bx = bw << 3
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = hf
	h6 = *(*float64)(unsafe.Add(a, uint32(bv+bx+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = h6
ae:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cw
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hj
	by = 0
	h7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hk == 7 {
		goto af
	}
	N = by
ag:
	if N == 0 {
		O = by
		goto ah
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = en
ah:
	if O == 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[8])))
	if int32(uint32(ag)>>16) != O {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bz = c + eo
	bA = ag & 65535
	bB = bA << 3
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = hl
	h8 = *(*float64)(unsafe.Add(a, uint32(bz+bB+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = h8
v:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cy
	Fn10157(m, b+3984, b+192, 262944, 3378336)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aw
	cA = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cA
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	Fn5571(m, b+1808, l1, b+176, b+160)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cC
	cD = 4681488514116747264
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cD
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hv
	Fn9933(m, l0, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
ai:
	m.G0 = b + 4000
	return
a:
	return
b:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gL
	bi = 0
	hZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gM == 7 {
		goto aj
	}
	E = bi
ak:
	if E == 0 {
		F = bi
		goto al
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = d8
al:
	if F == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[9])))
	if int32(uint32(ac)>>16) != F {
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bj = c + d9
	bk = ac & 65535
	bl = bk << 3
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = gN
	h0 = *(*float64)(unsafe.Add(a, uint32(bj+bl+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = h0
am:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ck
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gR
	bm = 0
	h1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gS == 7 {
		goto an
	}
	G = bm
ao:
	if G == 0 {
		H = bm
		goto ap
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = eb
ap:
	if H == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[10])))
	if int32(uint32(ad)>>16) != H {
		goto x
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bn = c + ec
	bo = ad & 65535
	bp = bo << 3
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = gT
	h2 = *(*float64)(unsafe.Add(a, uint32(bn+bp+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = h2
aq:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	Fn10157(m, b+3984, b+720, 263608, 3378048)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	cq = 4688783773767041024
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cq
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cr
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cp
	Fn9933(m, b+3984, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto d
L:
	Fn10017(m, 42, 96824)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	o = base.I32_trunc_sat_f64_u(hw)
	goto N
n:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eC
	Fn9162(m, b+3984, b+1328, 293312, 3377040)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto P
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	q = base.I32_trunc_sat_f64_u(hy)
	goto S
o:
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eO
	Fn9162(m, b+3984, b+1248, 244712, 3377184)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto U
V:
	s = base.I32_trunc_sat_f64_u(hA)
	goto W
p:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eY
	Fn9162(m, b+3984, b+1136, 261352, 3377256)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto Y
q:
	aN = 0
	hC = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto ar
	}
	u = aN
as:
	if u == 0 {
		v = aN
		goto at
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = db
at:
	if v == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[11])))
	if int32(uint32(V)>>16) != v {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aO = c + dc
	aP = V & 65535
	aQ = aP << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = e3
	hD = *(*float64)(unsafe.Add(a, uint32(aO+aQ+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = hD
au:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ak
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e6
	if base.I32_wrap_i64(ak) != 4 {
		goto av
	}
	bE = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bF
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bF
	Fn9070(m, b+3984, 6, b+1072, b+1056)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fa
	hE = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	ay = hE
aw:
	cJ = float64(0)
	if base.F64_gt(ay, cJ)|base.F64_lt(ay, cJ) != 0 {
		goto b
	}
	aU = 0
	hF = *(*float64)(unsafe.Add(a, uint32(l2)))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fd == 7 {
		goto ax
	}
	w = aU
ay:
	if w == 0 {
		x = aU
		goto az
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dg
az:
	if x == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[12])))
	if int32(uint32(W)>>16) != x {
		goto z
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aV = c + dh
	aW = W & 65535
	aX = aW << 3
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = fe
	hG = *(*float64)(unsafe.Add(a, uint32(aV+aX+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = hG
aA:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bG
	Fn10157(m, b+1856, b+1024, 261368, 3377472)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	switch dk + -11 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fo
	Fn10157(m, b+3984, b+976, 293344, 3377544)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fq
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = 0
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bI
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if fr != bI {
		goto aD
	}
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_gt(hH, float64(0)) != 0 {
		goto B
	}
	goto b
Z:
	if aj == 0 {
		goto d
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e1
	da = Fn10003(m, b+1120)
	a = m.M
	if da == 0 {
		goto d
	}
	goto q
ar:
	u = base.I32_trunc_sat_f64_u(hC)
	goto as
y:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e5
	Fn9162(m, b+3984, b+1104, 244056, 3377328)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto au
av:
	if ak == 1 {
		aR = b + 1904
		goto aE
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fc
	Fn9067(m, b+3984, b+1088)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aR = b + 3984
aE:
	l = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	cI = base.F64_convert_i32_u(aT & 64)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = cI
	ay = cI
	goto aw
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aS = 0
		goto aH
	}
	cG = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cG)), l)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto aI
	}
	cH = ax
aJ:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
aH:
	aT = aS
	goto aG
aI:
	cH = base.F64_add(ax, cG)
	goto aJ
ax:
	w = base.I32_trunc_sat_f64_u(hF)
	goto ay
z:
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fg
	Fn9162(m, b+3984, b+1040, 268120, 3377400)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aA
aB:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fk
	Fn8796(m, b+3984, b+1008)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fm
	goto A
aC:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fi
	Fn8760(m, b+1840, b+992)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto A
B:
	aY = 0
	hI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fw == 7 {
		goto aK
	}
	y = aY
aL:
	if y == 0 {
		z = aY
		goto aM
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dq
aM:
	if z == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[13])))
	if int32(uint32(X)>>16) != z {
		goto C
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aZ = c + dr
	a0 = X & 65535
	a1 = a0 << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = fx
	hJ = *(*float64)(unsafe.Add(a, uint32(aZ+a1+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = hJ
aN:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bJ
	Fn10157(m, b+3984, b+912, 261368, 3377688)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fB
	du = *(*int32)(unsafe.Add(a, _consts[14]))
	if du != 0 {
		cK = float64(87744)
		goto aO
	}
	dv = Fn9340(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	cK = base.F64_convert_i32_u(dv)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cK
	bL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bL
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bL
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fE
	Fn9128(m, b+3984, b+896, b+880, b+864, b+848)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bM
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fF
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bN
	bO = bM & 4294967295
	if bO == 72 {
		goto aP
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fH
	Fn9115(m, b+1824, b+832)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fJ
	Fn10116(m, b+816)
	a = m.M
aP:
	a2 = c + l1
	hK = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	a3 = base.I32_trunc_sat_f64_u(hK)
	Y = c + a3
	e = 0
aQ:
	if bO != 72 {
		goto aR
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a4 <= e {
		goto e
	}
	if uint32(a4) <= uint32(e) {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dz) <= uint32(e) {
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+dA+e<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = g
g:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fT
	if base.I32_wrap_i64(bS) != 0 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(a3)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fU
	Fn9424(m, b+1776, b+624, e)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
aT:
	A = e + 1
h:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bU
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = am
	n = base.I32_wrap_i64(am)
	if uint32(n+-80) < 12 {
		ao = al
		goto D
	}
	hN = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bV = 0
	if n == 72 {
		R = bV
		goto E
	}
	if n == 195 {
		R = bV
		goto E
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fW
	Fn9115(m, b+3984, b+608)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bW
	Fn10116(m, b+592)
	a = m.M
	hO = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	a7 = base.I32_trunc_sat_f64_u(hO)
	an = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	bY = an & 4294967295
	if bY != 0 {
		goto F
	}
	if a7 != 0 {
		goto F
	}
	R = an
E:
	if n != 72 {
		ao = R
		goto D
	}
	aa = base.I32_trunc_sat_f64_u(hN)
	k = c + aa
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if dJ == 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dK == 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+dL)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = i
j:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b9
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gf
	ca = b9 & 4294967295
	if ca != 0 {
		cc = ca
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aa)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cb
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gg
	Fn9424(m, b+1760, b+576, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	cc = gh
aV:
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dT = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(dT) < 2 {
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(dU) < 2 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+dV)+8))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto aW
	}
	aq = 1
	az = base.F64_reinterpret_i64(j)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = az
	ar = cc
	as = R
	aA = hR
H:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	hU = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bb = 0
	ce = ar
	cf = as
	cP = aA
	cg = gl
	cQ = hU
aX:
	if cf != 0 {
		goto aY
	}
	if bb == 0 {
		goto aZ
	}
aY:
	Fn10117(m)
	a = m.M
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gn
	Fn9116(m, b+3984, b+384)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
aZ:
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gq
	bc = 0
	hV = *(*float64)(unsafe.Add(a, uint32(l2)))
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gr == 7 {
		goto a0
	}
	B = bc
a1:
	if B == 0 {
		C = bc
		goto a2
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dY
a2:
	if C == 0 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+3377760+C<<2&28)))
	if int32(uint32(ab)>>16) != C {
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bd = c + dZ
	be = ab & 65535
	bf = be << 3
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	bg = bd + bf + ab&65528 + 8
	ch = gs
a3:
	hW = *(*float64)(unsafe.Add(a, uint32(bg)))
	hX = *(*float64)(unsafe.Add(a, uint32(a2)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = hW
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ci
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gw
	Fn10157(m, b+1712, b+352, 236472, 3377832)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = cQ
	Fn9120(m, b+1680, 2)
	a = m.M
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	D = c + base.I32_trunc_sat_f64_u(hY)
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ce)
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = cP
	d2 = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(d2)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if bh != 0 {
		goto a4
	}
	d3 = Fn10115(m, 293352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(d3)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cj
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gz
	Fn9394(m, b+3984, b+336, 2221080, b+320)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
a5:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gC
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gJ
	Fn9933(m, b+3984, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	e = A
	goto aQ
aD:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fv
	do = Fn10149(m, b+960, b+944)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != 1 {
		goto b
	}
	goto B
aK:
	y = base.I32_trunc_sat_f64_u(hI)
	goto aL
C:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fz
	Fn9162(m, b+3984, b+928, 268120, 3377616)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aN
f:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = bR
	goto g
e:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if fQ != 0 {
		goto a6
	}
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(hM) == 0 {
		goto b
	}
a6:
	Fn10117(m)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fS
	Fn9116(m, b+3984, b+768)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
aR:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fL
	Fn9207(m, b+3984, b+800)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fN
	hL = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	Z = c + base.I32_trunc_sat_f64_u(hL)
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(dC) < 3 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(dD) <= 2 {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+dE)+16))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = h
l:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bQ+-1) {
		goto a8
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) != 1 {
		A = e
		goto h
	}
	goto e
aS:
	if g&4398046511104 != 0 {
		a5 = b + 3984
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
k:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bP
	goto l
a7:
	if h&4398046511104 != 0 {
		a6 = b + 1552
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
a8:
	if bQ == 0 {
		A = e
		goto h
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fP
	dF = Fn10003(m, b+784)
	a = m.M
	if dF == 0 {
		A = e
		goto h
	}
	goto e
i:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = b8
	goto j
J:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if a9 != 67 {
		goto a9
	}
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b4
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b5
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	Fn9060(m, b+3984, b+416, b+400)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ga
	ar = b3
	as = ao
	aA = cN
	goto H
ba:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b1
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b2
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	Fn9060(m, b+3984, b+480, b+464)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto J
F:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f0
	Fn9207(m, b+3984, b+544)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	hP = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	Fn9207(m, b+3984, b+528)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	bb = base.B2i32(bY == 0) | base.B2i32(a7 != 0)
	ce = f3
	cf = an
	cP = hP
	cg = f4
	cQ = hQ
	goto aX
D:
	a9 = n & -129
	if a9 == 67 {
		goto ba
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bZ
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b0
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	Fn9878(m, b+3984, b+512, b+496)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto J
aU:
	if i&4398046511104 != 0 {
		a8 = b + 3984
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
a9:
	b6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b6
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b7
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	Fn9878(m, b+3984, b+448, b+432)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ge
	ar = b3
	as = ao
	aA = cN
	goto H
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aa)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cd
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gj
	Fn9424(m, b+3984, b+560, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	hT = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	aq = gk
	az = hT
	goto G
aW:
	if j&4398046511104 == 0 {
		goto bb
	}
	ba = b + 3984
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	hS = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	ap = gi
	cO = hS
bc:
	if base.I32_wrap_i64(ap) != 0 {
		aq = ap
		az = cO
		goto G
	}
	goto c
bb:
	ap = int64(uint64(j)>>43) & 255
	cO = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto bc
a0:
	B = base.I32_trunc_sat_f64_u(hV)
	goto a1
I:
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gu
	Fn9162(m, b+3984, b+368, 245448, 3377760)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	bg = b + 3984
	ch = gv
	goto a3
a4:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(bh)
	goto a5
aj:
	E = base.I32_trunc_sat_f64_u(hZ)
	goto ak
w:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gP
	Fn9162(m, b+3984, b+752, 267784, 3377904)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto am
an:
	G = base.I32_trunc_sat_f64_u(h1)
	goto ao
x:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gV
	Fn9162(m, b+3984, b+736, 245536, 3377976)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aq
r:
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g3
	bq = 0
	h3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g4 == 7 {
		goto bd
	}
	I = bq
be:
	if I == 0 {
		J = bq
		goto bf
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = eg
bf:
	if J == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[16])))
	if int32(uint32(ae)>>16) != J {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	br = c + eh
	bs = ae & 65535
	bt = bs << 3
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = g5
	h4 = *(*float64)(unsafe.Add(a, uint32(br+bt+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = h4
bg:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = au
	cu = 4681488514116747264
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hb
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto ai
aa:
	if base.I32_wrap_i64(ct) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(cR) != 141 {
		goto s
	}
	goto r
bd:
	I = base.I32_trunc_sat_f64_u(h3)
	goto be
K:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g7
	Fn9162(m, b+3984, b+64, 245008, 3378120)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bg
ab:
	K = base.I32_trunc_sat_f64_u(h5)
	goto ac
t:
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hh
	Fn9162(m, b+3984, b+224, 244400, 3378192)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto ae
af:
	N = base.I32_trunc_sat_f64_u(h7)
	goto ag
u:
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hn
	Fn9162(m, b+3984, b+208, 245536, 3378264)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn5388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var db, a, dc, dd, e, f, d, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var al, C, dD, dE, dF, dG, am, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, an, ao, dS, dT, dU, ap, aq, D, j, dV, dW, dX, dY, g int32
	var ar, dZ, k, d0, as, at, d1, d2, d3, d4, d5, d6, d7, d8, d9, au int32
	var av, ea, eb, ec, aw, ax, ed, ee, ef, eg, ay, eh, ei, ej, ek, el int32
	var em, en, az, aA, eo, ep, eq, aB, aC, er, es, et, eu, aD, ev, ew int32
	var ex, ey, ez, eA, eB, eC, aE, aF, aG, l, eD, n, E, eE, aH, aI int32
	var aJ, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var F, eU, eV, eW, eX, eY, aK, eZ, aL, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, aM, aN, fd, fe, ff, aO, aP, G, o, fg int32
	var fh, fi, fj, h, aQ, fk, p, fl, fm, aR, aS, fn, fo, fp, fq, aT int32
	var aU, aV, fr, fs, ft, fu, aW, aX, fv, fw, fx, fy, fz, fA, fB, aY int32
	var aZ, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var c, a0, a1, a2, fR, fS, q, fT, fU, fV, fW, fX, H, fY, fZ, f0 int64
	var I, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, a3, a4, gb, gc, a5 int64
	var gd, ge, gf, gg, a6, a7, gh, gi, a8, a9, gj, gk, gl, gm, ba, bb int64
	var gn, gp, bc, gq, gr, gs, gt, bd, be, gu, gv, bf, gw, gx, gy, gz int64
	var bg, bh, bi, bj, gA, J, K, gB, gC, gD, gE, gF, gG, gH, gI, L int64
	var N, bk, bl, gJ, gK, gL, gM, bm, bn, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, O, bo, g3, g4, g5, g6, g7 int64
	var g8, bp, g9, ha, hb, hc, hd, bq, he, hf, hg, hh, br, bs, bt, hi int64
	var hj, hk, hl, hm, hn, ho, hp, bu, bv, r, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, bw, hA, P, Q, bx, by, hB, hC, hD, hE, bz, s int64
	var hF, hG, hH, hI, hJ, bA, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bB int64
	var hT, hU, R, S, bC, hV, hW, hX, hY, hZ, h0, h1, h2, bD, h3, T int64
	var U, bE, bF, h4, h5, h6, h7, bG, h8, bH, bI, h9, ia, bJ, t, bK int64
	var ib, ic, bL, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, bM, bN, iB, iC, iD, iE int64
	var iF, iG, iH, iI, bO, iJ, V, W, bP, bQ, iK, iL, iM, iN, bR, iO int64
	var bS, bT, iP, iQ, bU, u, bV, iR, iS, bW, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, bX, bY, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, bZ int64
	var b0, js, jt, ju, jv, jw, b1, b2, jx, jy, jz, jA, v, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, w, b3, b4 int64
	var jR, jS, jT, jU, b5, b6, jV, jW, jX, jY, b7, b8, jZ, j0, j1, j2 int64
	var j3, j4, b9, ca, X, Y, j5, j6, j7, j8, j9, ka, x, kb, kc, kd int64
	var ke, kf, kg, i, cb, cc, cd, ce, cf, kh, ki, kj, kk, kl, km, y int64
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, cg, kx, ky, ch, ci, cj int64
	var ck, kz, kA, kB, kC, kD, kE, cl, cm, kF, kG, kH, kI, kJ, kK, kL int64
	var kM, z, kN, kO, kP, kQ, kR, kS, kT, kU, Z, kV, kW, kX, kY, kZ int64
	var cn, co, cp, k0, aa, ab, cq, cr, k1, k2, k3, k4, k5, k6, cs, A int64
	var k7, k8, k9, la, lb, ct, lc, ld, le, lf, lg, lh, li, lj, lk, ac int64
	var ll, cu, lm, ln, lo, cv, lp, ad, ae, af, ag, lq, lr, ls, lt, lu int64
	var lv, cw, cx, cy, cz, lw, lx, cA, ly, lz, cB, lA, ah, ai, cC, cD int64
	var lB, lC, lD, lE, cE, cF, lF, lG, cG, cH, cI, cJ, lH, lI, lJ, lK int64
	var lL, lM, lN, lO, lP, lQ, lR, lS, aj, ak, lT, lU, lV, lW, cK, cL int64
	var cM, cN, B, cO, cP, lX, lY, cQ int64
	var lZ, l4, l5, cR, l6, l7, cS, cT, cU, cV, cW, cX, cY, cZ, l8, l9 float64
	var c0, c1, c2, c3, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml float64
	var mm, mn, c4, c5, c6, c7, mo, mp, c8, mq, mr, c9, da, ms float64
	db = m.G0
	a = db - 6640
	m.G0 = a
	if 33030144 <= uint32(a+4576) {
		goto m
	}
	dc = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(dc-(a+4576)) < 131073 {
		goto m
	}
	Fn8678(m, a+4576)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = Fn10114(m, l1, 6)
	b = m.M
	d = e + f
	lZ = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(d)+88)) = lZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+96)) = uint8(a0)
	if uint32(base.I32_wrap_i64(a0)) < 3 {
		goto C
	}
	Fn10056(m, f)
	b = m.M
C:
	l4 = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = l4
	a1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(a1)
	if uint32(base.I32_wrap_i64(a1)) < 3 {
		goto D
	}
	Fn10056(m, f)
	b = m.M
D:
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if a2 == 0 {
		goto n
	}
	if a2 != 7 {
		goto E
	}
	l5 = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(l5) == 0 {
		goto n
	}
E:
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = fS
	Fn10157(m, a+4560, a+3488, 268120, 4277544)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	cR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(q)
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = cR
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto F
	}
	Fn10056(m, f)
	b = m.M
F:
	fT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = fU
	Fn10157(m, a+4544, a+3472, 457640, 4277616)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = fW
	Fn10157(m, a+4512, a+3456, 136616, 4277688)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*uint8)(unsafe.Add(b, uint32(d)+48)) = uint8(H)
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fX
	l6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = l6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = H
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto G
	}
	Fn10056(m, f)
	b = m.M
G:
	fY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = fZ
	Fn10157(m, a+4480, a+3440, 136600, 4277760)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*uint8)(unsafe.Add(b, uint32(d)+64)) = uint8(I)
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = f0
	l7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(b, uint32(d)+56)) = l7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = I
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto H
	}
	Fn10056(m, f)
	b = m.M
H:
	f1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = f2
	Fn10157(m, a+4448, a+3424, 471752, 4277832)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = f6
	Fn10157(m, a+4416, a+3408, 471880, 4277904)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ga
	Fn10157(m, a+6624, a+3392, 214592, 4277976)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = a4
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = a3
	Fn9886(m, a+3888, a+3376, a+3360)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	if 1 < uint64(a5+-1) {
		goto I
	}
	cS = *(*float64)(unsafe.Add(b, uint32(a)+3888))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		goto d
	}
b:
	cQ = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cQ
	*(*int64)(unsafe.Add(b, uint32(l0))) = cQ
	m.G0 = a + 6640
	return
a:
	return
J:
	Fn10017(m, 42, 96824)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 97192)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = jY
	Fn10157(m, a+6624, a+1232, 217480, 4280784)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = b7
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = j0
	Fn9881(m, a+4000, a+1216, a+1200)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = j2
	Fn9551(m, a+6624, a+1184)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = j4
	eT = 0
	F = *(*int32)(unsafe.Add(b, _consts[0]))
	eU = Fn10113(m, F+3921, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_u(eU)
	mm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	eV = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(mm))+12))
	if eV == eT {
		goto L
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b9
	Fn10157(m, a+6624, a+1168, 129848, 4281072)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = X
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = j8
	Fn9870(m, a+6624, a+1152, a+1136, a+1120)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ka
M:
	i = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = i
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = i
	if i == 0 {
		goto p
	}
	mn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	aK = base.I32_trunc_sat_f64_u(mn)
	if i != 7 {
		goto N
	}
	if aK == 0 {
		goto p
	}
N:
	eZ = Fn10113(m, F+3922, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_u(eZ)
	aL = base.I32_wrap_i64(i)
	if aL == 81 {
		goto O
	}
	if aL != 72 {
		goto P
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(e+aK)+12))
	if e0 == 0 {
		goto Q
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cc
	Fn10157(m, a+4368, a+912, 296120, 4281144)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ce
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = kk
	Fn9870(m, a+6624, a+896, a+880, a+864)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = km
R:
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ku
q:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = Z
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = kV
	if 1 < uint64(Z+-1) {
		goto S
	}
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) == 1 {
		goto r
	}
f:
	aT = 0
	aU = Fn10106(m, aT, 2)
	b = m.M
	aV = e + aU
	*(*int32)(unsafe.Add(b, uint32(aV))) = aT
	c8 = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(b, uint32(d)+72)) = c8
	fr = 72
	*(*uint8)(unsafe.Add(b, uint32(d)+80)) = uint8(fr)
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = c8
	Fn10056(m, f)
	b = m.M
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ac
	ll = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ll
	if ac == 0 {
		goto o
	}
	if ac != 7 {
		goto T
	}
	mq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	if base.I32_trunc_sat_f64_u(mq) == 0 {
		goto o
	}
T:
	fs = Fn10113(m, F+3923, f)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_u(fs)
	cu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cu
	lm = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = lo
	Fn9892(m, a+6624, a+480, a+464)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(b, uint32(aV)))
	if fu == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = 37
	aW = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_convert_i32_u(aW)
	aX = e + aW
	cv = int64(*(*uint8)(unsafe.Add(b, uint32(aX)+32)))
	mr = *(*float64)(unsafe.Add(b, uint32(aX)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = mr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cv
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = lp
	Fn10157(m, a+6624, a+448, 128816, 4282080)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ad
	Fn10157(m, a+6624, a+432, 188448, 4282152)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = af
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = lt
	Fn9870(m, a+3936, a+416, a+400, a+384)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = lv
	Fn10157(m, a+6624, a+368, 428544, 4282224)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cw
	Fn10157(m, a+6624, a+352, 102664, 4282296)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cy
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = lx
	Fn9881(m, a+3536, a+336, a+320)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if 1 < uint64(cA+-1) {
		goto U
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto g
	}
h:
	lP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = lS
	Fn10157(m, a+6624, a+128, 455472, 4282800)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	lT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = lW
	Fn9870(m, a+6624, a+112, a+96, a+80)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cL
	cM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = cM
	cN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cK
	Fn9878(m, a+3920, a+64, a+48)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = B
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cO
	lX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a))) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = lY
	Fn9870(m, a+6624, a+32, a+16, a)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto b
s:
	Fn10017(m, 42, 96968)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 96824)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96968)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = gg
	Fn10157(m, a+6624, a+3328, 214592, 4278048)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = a7
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = gi
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = a6
	Fn9887(m, a+6624, a+3312, a+3296)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = a8
	a9 = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = a9
	gj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	gk = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = a9
	Fn9900(m, a+4400, a+3280, a+3264)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = gm
	Fn10157(m, a+6624, a+3248, 105616, 4278120)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ba
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = gp
	Fn9881(m, a+3856, a+3232, a+3216)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	if 1 < uint64(bc+-1) {
		goto X
	}
	cU = *(*float64)(unsafe.Add(b, uint32(a)+3856))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) != 1 {
		goto i
	}
	goto b
I:
	if a5 == 0 {
		goto d
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ge
	dm = Fn10003(m, a+3344)
	b = m.M
	if dm != 0 {
		goto b
	}
	goto d
i:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gt
	Fn10157(m, a+6624, a+3184, 104176, 4278192)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bd
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = gv
	Fn9881(m, a+3840, a+3168, a+3152)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	if 1 < uint64(bf+-1) {
		goto Y
	}
	cW = *(*float64)(unsafe.Add(b, uint32(a)+3840))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto t
	}
	goto e
X:
	if bc == 0 {
		goto i
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = gr
	ds = Fn10003(m, a+3200)
	b = m.M
	if ds != 0 {
		goto b
	}
	goto i
t:
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = gz
	Fn10157(m, a+6624, a+3120, 214592, 4278264)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bg
	Fn10157(m, a+6624, a+3104, 368, 4278336)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = cR
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = q
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gA
	Fn10157(m, a+6624, a+3088, 433120, 4278408)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = J
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gE
	Fn9870(m, a+6624, a+3072, a+3056, a+3040)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = gI
	Fn10157(m, a+6624, a+3024, 268120, 4278480)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = L
	Fn10157(m, a+4352, a+3008, 433120, 4278552)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bk
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gM
	Fn9870(m, a+3824, a+2992, a+2976, a+2960)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	cZ = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if bn != 1 {
		goto Z
	}
	if bm != 1 {
		goto b
	}
	if base.F64_eq(cY, cZ) != 0 {
		goto c
	}
	goto b
Y:
	if bf == 0 {
		goto e
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = gx
	dv = Fn10003(m, a+3136)
	b = m.M
	if dv == 0 {
		goto e
	}
	goto t
c:
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = gY
	Fn9900(m, a+4320, a+2880, a+2864)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = g2
	Fn9900(m, a+4304, a+2848, a+2832)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	if O == 0 {
		goto aa
	}
	l8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	am = base.I32_trunc_sat_f64_u(l8)
	if O != 7 {
		goto u
	}
	if am != 0 {
		goto u
	}
aa:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bo
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = 0
	bp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bp
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	if g9 != bp {
		goto ac
	}
	l9 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	if base.F64_gt(l9, float64(0)) == 0 {
		goto v
	}
j:
	hg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = hh
	Fn10157(m, a+6624, a+2752, 214592, 4278624)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = br
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	if 1 < uint64(bt+-1) {
		goto ad
	}
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) == 1 {
		goto w
	}
k:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if bB == 0 {
		goto s
	}
	if bB != 7 {
		goto ae
	}
	mc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(mc) == 0 {
		goto s
	}
ae:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = hU
	Fn10157(m, a+6624, a+2400, 131160, 4279128)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = S
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = R
	d6 = Fn10129(m, a+2384, 127784, 1)
	b = m.M
	if d6 == 0 {
		goto af
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = hW
x:
	jo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = jr
	Fn10157(m, a+6624, a+1520, 435256, 4280496)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 37
	aE = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(aE)
	aF = e + aE
	js = int64(*(*uint8)(unsafe.Add(b, uint32(aF)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = js
	mj = *(*float64)(unsafe.Add(b, uint32(aF)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = mj
	aG = 0
	mk = *(*float64)(unsafe.Add(b, uint32(l2)))
	jt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if jt == 7 {
		goto ag
	}
	l = aG
ah:
	if l == 0 {
		n = aG
		goto ai
	}
	eD = int32(*(*uint16)(unsafe.Add(b, uint32(e+l)+6)))
	n = eD
ai:
	if n == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(b, uint32(e+n<<2&28)+uint32(_consts[79])))
	if int32(uint32(E)>>16) != n {
		goto y
	}
	eE = *(*int32)(unsafe.Add(b, uint32(e+l)+12))
	aH = e + eE
	aI = E & 65535
	aJ = aI << 3
	ju = int64(*(*uint8)(unsafe.Add(b, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = ju
	ml = *(*float64)(unsafe.Add(b, uint32(aH+aJ+E&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = ml
aj:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = b1
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = jA
	Fn10157(m, a+4256, a+1488, 268120, 4280640)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = v
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = jK
	Fn9924(m, a+4240, a+1472, a+1456, a+1440, a+1424, a+1408, a+1392)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	jO = *(*int64)(unsafe.Add(b, uint32(l3)))
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = jQ
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = jO
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = jN
	Fn9870(m, a+6624, a+1376, a+1360, a+1344)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = w
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = b4
	jR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = jS
	Fn9870(m, a+6624, a+1328, a+1312, a+1296)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = jU
	Fn10157(m, a+6624, a+1280, 211104, 4280712)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b5
	jV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = jW
	Fn9881(m, a+6624, a+1264, a+1248)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto b
Z:
	al = base.I32_wrap_i64(bm)
	C = base.I32_wrap_i64(bn)
	if C&-129 != 67 {
		goto ak
	}
	if al&-129 == 67 {
		goto al
	}
ak:
	if C != al {
		goto b
	}
	if C != 4 {
		goto am
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gQ
	dD = Fn10146(m, a+2944, a+2928)
	b = m.M
	if dD == 0 {
		goto c
	}
	goto b
al:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = gU
	dE = Fn10130(m, a+2912, a+2896)
	b = m.M
	if dE == 0 {
		goto b
	}
	goto c
am:
	if base.I32_trunc_sat_f64_u(cY) == base.I32_trunc_sat_f64_u(cZ) {
		goto c
	}
	goto b
u:
	if base.I32_wrap_i64(O) != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 1
	dH = *(*int32)(unsafe.Add(b, uint32(e+am)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_u(dH)
ao:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = g8
	goto ab
an:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = g4
	Fn9872(m, a+6624, a+2816)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = g6
	goto ao
v:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	if 1 < uint64(bq+-1) {
		goto ap
	}
	c0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto j
	}
	goto b
ac:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = hd
	dJ = Fn10149(m, a+2800, a+2784)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 1 {
		goto j
	}
	goto v
ap:
	if bq == 0 {
		goto b
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = hf
	dL = Fn10003(m, a+2768)
	b = m.M
	if dL == 0 {
		goto b
	}
	goto j
w:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hp
	Fn10157(m, a+6624, a+2720, 214592, 4278696)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = bv
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = r
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bu
	Fn9876(m, a+4368, a+2704, a+2688, a+2672, a+2656)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if dQ == 0 {
		goto W
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = hx
	Fn9166(m, a+6624, a+2640, 127160, a+2624, 4278768, 1)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = hz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 37
	an = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_u(an)
	ao = e + an
	bw = int64(*(*uint8)(unsafe.Add(b, uint32(ao)+32)))
	ma = *(*float64)(unsafe.Add(b, uint32(ao)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ma
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bw
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = hA
	Fn10157(m, a+6624, a+2608, 128816, 4278840)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = P
	Fn10157(m, a+6624, a+2592, 188448, 4278912)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bx
	dU = 2
	ap = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(ap<<1)+uint32(_consts[81]))))
	D = ap * 12
	j = *(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[82])))
	dV = *(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[83])))
	if uint32(dV) <= uint32(j) {
		goto aq
	}
	*(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[82]))) = j + aq
	dW = *(*int32)(unsafe.Add(b, _consts[84]))
	dX = 72
	*(*uint8)(unsafe.Add(b, uint32(dW+int32(uint32(j)>>4)))) = uint8(dX)
	g = j
ar:
	ar = 0
	dZ = *(*int32)(unsafe.Add(b, _consts[1]))
	k = dZ + g
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = ar
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = dU
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(b, uint32(k))) = ar
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hC
	Fn10157(m, a+4272, a+2576, 131176, 4278984)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hE
	Fn10112(m, g, 0, a+2560)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = 37
	as = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = base.F64_convert_i32_u(as)
	at = e + as
	bz = int64(*(*uint8)(unsafe.Add(b, uint32(at)+80)))
	mb = *(*float64)(unsafe.Add(b, uint32(at)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = mb
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = s
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hH
	Fn9870(m, a+3792, a+2544, a+2528, a+2512)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = hJ
	Fn10112(m, g, 1, a+2496)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = base.F64_convert_i32_u(g)
	bA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bA
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hO
	Fn9870(m, a+4208, a+2480, a+2464, a+2448)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if d3 == 0 {
		goto V
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hS
	Fn9166(m, a+4192, a+2432, 131176, a+2416, 4279056, 1)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto k
ad:
	if bt == 0 {
		goto k
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = hj
	dN = Fn10003(m, a+2736)
	b = m.M
	if dN == 0 {
		goto k
	}
	goto w
aq:
	dY = Fn10019(m, aq, 72)
	b = m.M
	g = dY
	goto ar
af:
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = hY
	d7 = Fn10129(m, a+2368, 289920, 3)
	b = m.M
	if d7 != 0 {
		goto z
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = h0
	d8 = Fn10129(m, a+2352, 289912, 3)
	b = m.M
	if d8 != 0 {
		goto z
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = h2
	d9 = Fn10129(m, a+2336, 289928, 3)
	b = m.M
	if d9 == 0 {
		goto as
	}
z:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 37
	au = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_u(au)
	av = e + au
	bD = int64(*(*uint8)(unsafe.Add(b, uint32(av)+32)))
	md = *(*float64)(unsafe.Add(b, uint32(av)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = md
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bD
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = h3
	Fn10157(m, a+6624, a+2320, 128816, 4279200)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = T
	Fn10157(m, a+6624, a+2304, 178848, 4279272)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bE
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = h5
	Fn10157(m, a+4336, a+2288, 127160, 4279344)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = h7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = 37
	aw = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = base.F64_convert_i32_u(aw)
	ax = e + aw
	bG = int64(*(*uint8)(unsafe.Add(b, uint32(ax)+32)))
	me = *(*float64)(unsafe.Add(b, uint32(ax)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = me
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = bG
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = h8
	Fn10157(m, a+4224, a+2272, 128816, 4279416)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bH
	Fn10157(m, a+6624, a+2256, 185784, 4279488)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = ia
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bJ
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = t
	bK = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bK
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ic
	Fn9874(m, a+4128, a+2240, a+2224, a+2208)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(b, uint32(d)))
	ay = e + eg
	mf = *(*float64)(unsafe.Add(b, uint32(ay)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = mf
	bL = int64(*(*uint8)(unsafe.Add(b, uint32(ay)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bL
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = id
	Fn10157(m, a+4096, a+2192, 128816, 4279560)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ig
	Fn10157(m, a+4080, a+2176, 216848, 4279632)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ii
	Fn10157(m, a+4064, a+2160, 127160, 4279704)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = io
	Fn9870(m, a+4048, a+2144, a+2128, a+2112)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = iq
	Fn10157(m, a+4032, a+2096, 131176, 4279776)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = iA
	Fn9933(m, a+4016, a+2080, a+2064, a+2048, a+2032, a+2016)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bM
	bN = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bM
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = iI
	Fn9933(m, a+4160, a+2000, a+1984, a+1968, a+1952, a+1936)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto x
as:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 37
	az = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = base.F64_convert_i32_u(az)
	aA = e + az
	bO = int64(*(*uint8)(unsafe.Add(b, uint32(aA)+32)))
	mg = *(*float64)(unsafe.Add(b, uint32(aA)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = mg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bO
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = iJ
	Fn10157(m, a+6624, a+1920, 128816, 4279848)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = V
	Fn10157(m, a+6624, a+1904, 178848, 4279920)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bP
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = iL
	Fn10157(m, a+4336, a+1888, 127160, 4279992)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = 37
	aB = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = base.F64_convert_i32_u(aB)
	aC = e + aB
	bR = int64(*(*uint8)(unsafe.Add(b, uint32(aC)+32)))
	mh = *(*float64)(unsafe.Add(b, uint32(aC)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = mh
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = bR
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = iO
	Fn10157(m, a+4224, a+1872, 128816, 4280064)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bS
	Fn10157(m, a+6624, a+1856, 179096, 4280136)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = iQ
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bU
	u = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = u
	bV = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bV
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = iS
	Fn9874(m, a+4128, a+1840, a+1824, a+1808)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(b, uint32(d)))
	aD = e + eu
	mi = *(*float64)(unsafe.Add(b, uint32(aD)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = mi
	bW = int64(*(*uint8)(unsafe.Add(b, uint32(aD)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bW
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = iT
	Fn10157(m, a+4096, a+1792, 128816, 4280208)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = iV
	Fn10157(m, a+4080, a+1776, 216848, 4280280)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = iX
	Fn10157(m, a+4064, a+1760, 127160, 4280352)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = i3
	Fn9870(m, a+4048, a+1744, a+1728, a+1712)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = i5
	Fn10157(m, a+4032, a+1696, 131176, 4280424)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = jf
	Fn9933(m, a+4016, a+1680, a+1664, a+1648, a+1632, a+1616)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = bX
	bY = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bX
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = jn
	Fn9933(m, a+4160, a+1600, a+1584, a+1568, a+1552, a+1536)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto x
ag:
	l = base.I32_trunc_sat_f64_u(mk)
	goto ah
y:
	jv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = jw
	Fn9162(m, a+6624, a+1504, 318152, 4280568)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto aj
L:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = x
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ke
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = x
	Fn8724(m, a+6624, a+1104, a+1088, a+1072)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = kg
	goto M
A:
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = kU
	goto q
l:
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = z
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = kQ
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = z
	Fn9626(m, a+6624, a+960, a+944, a+928)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = kS
	goto A
p:
	Fn10017(m, 42, 97192)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cl
	Fn10157(m, a+3904, a+800, 296120, 6242136)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = kK
	Fn9870(m, a+6624, a+784, a+768, a+752)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = kM
	goto q
O:
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = kw
	Fn8778(m, a+3600, a+1056)
	b = m.M
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if 1 < uint64(cg+-1) {
		goto at
	}
	c4 = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) == 1 {
		goto B
	}
	goto l
Q:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = y
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = kq
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = y
	Fn8725(m, a+6624, a+848, a+832, a+816)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ks
	goto R
B:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ch
	Fn10157(m, a+4368, a+1024, 296120, 4281216)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cj
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = kC
	Fn9870(m, a+6624, a+1008, a+992, a+976)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = kE
	goto A
at:
	if cg == 0 {
		goto l
	}
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ky
	e4 = Fn10003(m, a+1040)
	b = m.M
	if e4 == 0 {
		goto l
	}
	goto B
r:
	kY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = kZ
	Fn10157(m, a+6624, a+720, 214592, 4281288)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = co
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 37
	aM = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_u(aM)
	aN = e + aM
	cp = int64(*(*uint8)(unsafe.Add(b, uint32(aN)+32)))
	mo = *(*float64)(unsafe.Add(b, uint32(aN)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = mo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cp
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = k0
	Fn10157(m, a+6624, a+704, 128816, 4281360)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aa
	Fn10157(m, a+6624, a+688, 188448, 4281432)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cq
	ff = 2
	aO = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(aO<<1)+uint32(_consts[81]))))
	G = aO * 12
	o = *(*int32)(unsafe.Add(b, uint32(G)+uint32(_consts[82])))
	fg = *(*int32)(unsafe.Add(b, uint32(G)+uint32(_consts[83])))
	if uint32(fg) <= uint32(o) {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(G)+uint32(_consts[82]))) = o + aP
	fh = *(*int32)(unsafe.Add(b, _consts[84]))
	fi = 72
	*(*uint8)(unsafe.Add(b, uint32(fh+int32(uint32(o)>>4)))) = uint8(fi)
	h = o
av:
	aQ = 0
	fk = *(*int32)(unsafe.Add(b, _consts[1]))
	p = fk + h
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = aQ
	*(*int32)(unsafe.Add(b, uint32(p)+8)) = ff
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = h + 16
	*(*int32)(unsafe.Add(b, uint32(p))) = aQ
	k1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = k2
	Fn10157(m, a+4272, a+672, 214592, 4281504)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = k4
	Fn10157(m, a+4256, a+656, 131176, 4281576)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = k6
	Fn10112(m, h, 0, a+640)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = 37
	aR = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = base.F64_convert_i32_u(aR)
	aS = e + aR
	cs = int64(*(*uint8)(unsafe.Add(b, uint32(aS)+80)))
	mp = *(*float64)(unsafe.Add(b, uint32(aS)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = mp
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = A
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = k9
	Fn9870(m, a+3568, a+624, a+608, a+592)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = lb
	Fn10112(m, h, 1, a+576)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = base.F64_convert_i32_u(h)
	ct = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ct
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = lg
	Fn9870(m, a+4192, a+560, a+544, a+528)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if fp == 0 {
		goto K
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = lk
	Fn9166(m, a+4144, a+512, 131176, a+496, 4281648, 1)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto f
S:
	if Z == 0 {
		goto f
	}
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = kX
	fb = Fn10003(m, a+736)
	b = m.M
	if fb == 0 {
		goto f
	}
	goto r
au:
	fj = Fn10019(m, aP, 72)
	b = m.M
	h = fj
	goto av
g:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = 37
	aY = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_u(aY)
	aZ = e + aY
	cB = int64(*(*uint8)(unsafe.Add(b, uint32(aZ)+32)))
	ms = *(*float64)(unsafe.Add(b, uint32(aZ)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = ms
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cB
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = lA
	Fn10157(m, a+6624, a+288, 128816, 4282368)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ah
	Fn10157(m, a+6624, a+272, 182800, 4282440)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cC
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = lE
	Fn9870(m, a+6624, a+256, a+240, a+224)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = cE
	lF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = lG
	Fn10157(m, a+6624, a+208, 428544, 4282512)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cG
	Fn10157(m, a+6624, a+192, 214592, 4282584)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cI
	Fn10157(m, a+6624, a+176, 434784, 4282656)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = lI
	fI = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if fI == 0 {
		goto J
	}
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = lM
	Fn9166(m, a+6624, a+160, 434784, a+144, 4282728, 1)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = lO
	goto h
U:
	if cA == 0 {
		goto h
	}
	ly = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = lz
	fB = Fn10003(m, a+304)
	b = m.M
	if fB == 0 {
		goto h
	}
	goto g
	goto g
}
func Fn5757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, N, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int64
	var gp, gq, gr, aI, bO, bP, bQ, gs, gt, bR, gu, gv, gw, ad, gx, gy int64
	var bS, bT, bU, bV, gz, aJ, gA, gB, gC, gD, gE, gF, ae, gG, gH, gI int64
	var gJ, gK, gL, bW, gM, gN, gO, gP, gQ, gR, gS, bX, u, bY, bZ, gT int64
	var gU, gV, gW, gX, gY, b0, gZ, g0, b1, g1, g2, g3, g4, g5, af, b2 int64
	var b3, b4, b5, g6, aK, g7, g8, g9, ha, hb, hc, b6, b7, ag, hd, he int64
	var hf, hg, hh, hi, b8, hj, hk, hl, hm, hn, ho, hp, hq, hr, b9, v int64
	var ca, cb, hs, ht, hu, hv, hw, hx, hy, hz, hA, ah, cc, cd, ce, cf int64
	var hB, aL, hC, hD, hE, hF, hG, hH, cg, ch, ai, hI, hJ, hK, hL, hM int64
	var hN, ci, hO, hP, hQ, hR, hS, hT, hU, hV, hW, cj, w, ck, cl, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, aj, cm, cn, co, cp, h6, aM, h7 int64
	var h8, h9, ia, ib, ic, cq, cr, ak, id, ie, ig, ih, ii, ij, cs, ik int64
	var il, im, in, io, ip, iq, ir, is, ct, x, cu, cv, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, cw, iD, iE, cx, iF, iG, iH, iI, iJ, al int64
	var cy, cz, cA, cB, iK, aN, iL, iM, iN, iO, iP, iQ, cC, cD, am, iR int64
	var iS, iT, iU, iV, iW, cE, iX, iY, iZ, i0, i1, i2, i3, cF, y, cG int64
	var cH, i4, i5, i6, i7, i8, i9, ja, jb, jc, an, cI, cJ, cK, cL, jd int64
	var aO, je, jf, jg, jh, ji, jj, cM, cN, ao, jk, jl, jm, jn, jo, jp int64
	var cO, jq, jr, js, jt, ju, jv, jw, jx, jy, cP, z, cQ, cR, jz, jA int64
	var jB, jC, jD, jE, jF, jG, cS, jH, jI, cT, jJ, jK, aP, cU, jL, jM int64
	var cV, cW, cX, A, B, jN, jO, jP, jQ, C, cY, cZ, jR, jS, c0, c1 int64
	var jT, c2, jU, aQ, aR, jV, c3, c4, aS, ap, c5, c6, c7, jW, aT, jX int64
	var jY, jZ, j0, j1, j2, aq, j3, j4, j5, j6, j7, j8, c8, c9, j9, ka int64
	var kb, aU, kc, kd, ke, kf, D, da, db, kg, kh, ki, kj, ar, kk, kl int64
	var km, kn, ko, kp, kq, kr, ks, kt, as, dc, dd, de, df, ku, aV, kv int64
	var kw, kx, ky, kz, kA, dg, dh, at, kB, kC, kD, kE, kF, kG, di, kH int64
	var kI, kJ, kK, kL, kM, kN, kO, kP, dj, E, dk, dl, kQ, kR, kS, kT int64
	var kU, kV, kW, kX, kY, K, dm, dn, do, dp, kZ, aW, k0, k1, k2, k3 int64
	var k4, k5, dq, dr, au, k6, k7, k8, k9, la, lb, ds, lc, ld, le, lf int64
	var lg, lh, li, lj, lk, dt, F, du, dv, ll, lm, ln, lo, dw, lp, lq int64
	var lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG int64
	var lH, lI, dx int64
	var lJ, b, dy, d, lK, lL, dz, i, j, k, l, lM, lN, av, lO, lP int32
	var lQ, aw, lR, lS, f, G, dA, lT, lU, dB, aX, lV, dC, lW, dD, lX int32
	var dE, aY, ax, lY, lZ, l2, dF, l3, dG, dH, dI, dJ, aZ, dK, l4, dL int32
	var dM, dN, l5, a0, l6, l7, a1, dO, dP, dQ, dR, l8, dS, a2, l9, ma int32
	var mb, dT, mc, md, me, dU, dV, mf, dW, mg, mh, dX, a3, mi, mj, mk int32
	var dY, a4, ml, dZ, d0, d1, d2, a5, d3, mm, d4, d5, d6, mn, a6, mo int32
	var mp, a7, H, ay, a8, az, mq, a9, ba, mr, ms, mt, d7, mu, d8, mv int32
	var mw, d9, mx, ea, bb, my, mz, mA, mB, eb, ec, ed, ee, bc, ef, mC int32
	var eg, eh, ei, mD, bd, mE, mF, be, I, aA, bf, aB, mG, bg, bh, mH int32
	var mI, mJ, ej, mK, ek, mL, mM, el, mN, em, bi, mO, mP, mQ, mR, en int32
	var eo, ep, eq, bj, er, mS, es, et, eu, mT, bk, mU, mV, bl, ev, ew int32
	var ex, ey, mW, ez, bm, mX, mY, mZ, eA, m0, m1, m2, eB, eC, m3, eD int32
	var m4, m5, eE, bn, m6, m7, m8, eF, bo, m9, eG, eH, eI, eJ, bp, eK int32
	var na, eL, eM, eN, nb, bq, nc, nd, br, J, aC, bs, aD, ne, bt, bu int32
	var nf, ng, nh, eO, ni, eP, nj, nk, eQ, nl, eR, bv, nm, nn, no, np int32
	var eS, eT, eU, eV, bw, eW, nq, eX, eY, eZ, nr, bx, ns, nt, by, e0 int32
	var e1, e2, e3, nu, e4, bz, nv, nw, nx, e5, ny, nz, nA, nB, e6, g int32
	var O, P, e7, t, Q, aE, bA, nC, aF, e, nD, nE, e8, nF, nG, e9 int32
	var nH, bB, nI, nJ, nK, fa, nL, nM, R, nN, nO, nP, nQ, nR, nS, fb int32
	var fc, nT, fd, fe, ff, nU, bC, nV, nW, bD, aG, nX, bE, nY, nZ, n0 int32
	var fg, n1, L, S, n2, n3, fh, bF, n4, n5, n6, n7, fi, fj, fk, fl int32
	var bG, fm, n8, fn, fo, fp, n9, bH, oa, ob, bI, fq, fr, fs, ft, oc int32
	var fu, bJ, od, oe, of, fv, og, h, n, fw, oh, oi, oj, ok, T, ol int32
	var fx, fy, fz, fA, bK, fB, om, fC, fD, fE, on, bL, oo, op, bM, fF int32
	var fG, fH, fI, oq, fJ, bN, or, os, ot, fK, ou, o, p, q, r, s int32
	var U, ov, fL, ow, fM, fN, ox, oy int32
	var oz, oA, aH, oB, fO, oC, oD, fP, fQ, oE, V, oF, oG, fR, fS, oH float64
	var W, oI, oJ, fT, fU, oK, X, oL, oM, fV, fW, oN, Y, oO, oP, fX float64
	var fY, oQ, Z, oR, oS, fZ, f0, f1, oT, f2, f3, oU, aa, oV, oW, f4 float64
	var f5, oX, oY, ab, oZ, o0, f6, f7, o1, ac, o2, o3, f8, f9 float64
	_ = lP
	c = 0
	lJ = m.G0
	b = lJ - 2992
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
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
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dy != 0 {
		goto ay
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= lK {
		goto az
	}
	aI = -2251799813685248
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
J:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bO
	Fn10157(m, b+2960, b+1832, 139696, 5097696)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if aw|128 == 195 {
		goto aB
	}
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[1]))
	h = lR
	n = lS
c:
	fw = n + d
	kY = int64(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kY
	o1 = *(*float64)(unsafe.Add(a, uint32(fw)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = o1
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = K
	oh = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	dn = dm + -1
	if 3 < uint64(dn) {
		goto o
	}
	switch base.I32_wrap_i64(dn) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aC
	}
	do = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(do) {
		goto aD
	}
	dp = do
aE:
	aW = dp
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aW
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k5
	Fn9927(m, b+2752, 2, oh+7352, b+152, d, b+136, b+120, 1, b+1896)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dr
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	Fn9870(m, b+1880, b+104, b+88, b+72)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k9
	Fn9115(m, b+2752, b+56)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = lb
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ds
	T = 0
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ol != 9 {
		bM = T
		fF = d
		fG = T
		fH = h
		fI = T
		goto aF
	}
	fx = d
	fy = T
	fz = T
	fA = h
aG:
	bK = l1 + 64
aH:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = fB
	om = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if om == fB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	lc = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if lc == 38 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
aK:
	bL = bK
aL:
	ld = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = le
	oo = *(*int32)(unsafe.Add(a, _consts[87]))
	op = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if op == 9 {
		goto aH
	}
	bM = oo
	fF = fx
	fG = fy
	fH = fA
	fI = fz
aF:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = li
	Fn9150(m, b+2752, b+40, b+24, bM)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = lk
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	bN = fJ + base.I32_trunc_sat_f64_u(o3)
	or = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(or) < 3 {
		goto aM
	}
	os = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if 2 < uint32(os) {
		goto aN
	}
aM:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dt
f:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	if 1 < uint64(dv+-1) {
		goto aO
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1848))
	f9 = float64(0)
	if base.F64_gt(f8, f9)|base.F64_lt(f8, f9) == 1 {
		goto p
	}
L:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = lq
	o = 9
	p = fF
	q = fG
	r = fI
	s = fH
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = o
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = lA
	*(*int32)(unsafe.Add(a, uint32(l1)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+300)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+304)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+308)) = q
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = lG
	U = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if U == 0 {
		goto q
	}
	ov = 0
	fL = *(*int32)(unsafe.Add(a, _consts[88]))
	if fL == ov {
		goto q
	}
	if uint32(U) < uint32(fL) {
		goto aP
	}
	ow = *(*int32)(unsafe.Add(a, _consts[89]))
	fM = int32(uint32(U) >> 5)
	fN = ow + fM&134217472 + fM&224
	lH = *(*int64)(unsafe.Add(a, uint32(fN)))
	lI = *(*int64)(unsafe.Add(a, uint32(fN)+16))
	if lH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(U)>>4)))%64))&(lI^-1) == 0 {
		goto q
	}
aP:
	ox = *(*int32)(unsafe.Add(a, _consts[90]))
	oy = 1
	*(*uint8)(unsafe.Add(a, uint32(ox+int32(uint32(U)>>9)))) = uint8(oy)
q:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
b:
	m.G0 = b + 2992
	return
e:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
	goto b
r:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(Q))) = kX
	o = 4
	p = g
	q = O
	r = P
	s = aG
	goto d
M:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kN
	Fn9150(m, b+2752, b+424, b+408, bI)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kP
	fu = *(*int32)(unsafe.Add(a, _consts[1]))
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bJ = fu + base.I32_trunc_sat_f64_u(o0)
	od = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(od) < 3 {
		goto aQ
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if 2 < uint32(oe) {
		goto aR
	}
aQ:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dj
g:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	if 1 < uint64(dl+-1) {
		goto aS
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2216))
	f7 = float64(0)
	if base.F64_gt(f6, f7)|base.F64_lt(f6, f7) == 1 {
		goto N
	}
O:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = kV
	o = 5
	p = fq
	q = fr
	r = fs
	s = ft
	goto d
P:
	bG = l1 + 64
aT:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = fm
	n8 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if n8 == fm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	kH = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if kH == 38 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
aW:
	bH = bG
aX:
	kI = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = kJ
	oa = *(*int32)(unsafe.Add(a, _consts[87]))
	ob = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ob == 5 {
		goto aT
	}
	bI = oa
	fq = fi
	fr = fj
	fs = fk
	ft = fl
	goto M
Q:
	Q = l1 + 64
	aE = t + g
	bA = t + P
	nC = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = nC + 7799
	e = e7
	A = cX
aY:
	nD = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if nD == 4 {
		fb = e
		c9 = A
		goto R
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if nE != 72 {
		goto aZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if e8 <= e {
		L = O
		S = e
		ar = A
		goto h
	}
	if uint32(e8) <= uint32(e) {
		goto s
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(nF) <= uint32(e) {
		goto s
	}
	nG = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	B = *(*int64)(unsafe.Add(a, uint32(t+nG+e<<3)))
	if B == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(B) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = B
t:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c1
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jT
	if base.I32_wrap_i64(c1) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2408)) = base.F64_convert_i32_u(P)
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c2
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jU
	Fn9424(m, b+2864, b+760, e)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
a1:
	R = e + 1
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(g)
	jV = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jV
	oU = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = oU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	Fn10157(m, b+2752, b+744, 3152, 5098056)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_wrap_i64(A) == 6 {
		aS = A
		goto a2
	}
	c4 = 6
	nO = Fn10113(m, aF, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c4
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(nO)
	aS = c4
a2:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ap
	c5 = c3 + -1
	if 3 < uint64(c5) {
		goto v
	}
	switch base.I32_wrap_i64(c5) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto a3
	}
	c6 = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(c6) {
		goto a4
	}
	c7 = c6
a5:
	aT = c7
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aT
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j2
	Fn9927(m, b+2816, 2, aF, b+728, g, b+712, b+696, 1, b+2352)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j6
	Fn9870(m, b+2336, b+680, b+664, b+648)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j8
	Fn9115(m, b+2800, b+632)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c8
	nS = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if nS != 4 {
		bD = 0
		aG = R
		aU = aS
		goto a6
	}
	fb = R
	c9 = aS
R:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = fc
	nT = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if nT == fc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if j9 == 38 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
a9:
	bC = Q
ba:
	ka = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kb
	nV = *(*int32)(unsafe.Add(a, _consts[87]))
	nW = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if nW == 4 {
		goto R
	}
	bD = nV
	aG = fb
	aU = c9
a6:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kf
	Fn9150(m, b+2768, b+616, b+600, bD)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bE = t + base.I32_trunc_sat_f64_u(oW)
	nY = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(nY) < 3 {
		goto w
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if uint32(nZ) <= 2 {
		goto w
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	D = *(*int64)(unsafe.Add(a, uint32(t+n0)+16))
	if D == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(D) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = D
x:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(db+-1) {
		goto bc
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	f5 = float64(0)
	if base.F64_gt(f4, f5)|base.F64_lt(f4, f5) == 1 {
		goto T
	}
	goto r
bd:
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cS
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jI
	cT = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cS
	nz = Fn10130(m, b+872, b+856)
	a = m.M
	if nz == 0 {
		h = aX
		n = f
		goto c
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jK
	Fn10157(m, b+2752, b+840, 622176, 5097984)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aP
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cU
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = f1
	if base.I32_wrap_i64(cU) == 72 {
		goto be
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jM
	Fn9115(m, b+2752, b+824)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cV
	Fn10116(m, b+808)
	a = m.M
be:
	e6 = 0
	g = d
	O = e6
	P = base.I32_trunc_sat_f64_u(f1)
	e7 = e6
	t = f
	cX = aP
	goto Q
y:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = jG
	o = 2
	p = J
	q = aC
	r = bs
	s = aD
	goto d
U:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jw
	Fn9150(m, b+2752, b+920, b+904, by)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jy
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	oS = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bz = e4 + base.I32_trunc_sat_f64_u(oS)
	nv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(nv) < 3 {
		goto bf
	}
	nw = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if 2 < uint32(nw) {
		goto bg
	}
bf:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cP
i:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	if 1 < uint64(cR+-1) {
		goto bh
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	f0 = float64(0)
	if base.F64_gt(fZ, f0)|base.F64_lt(fZ, f0) == 1 {
		goto V
	}
W:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = jE
	o = 3
	p = e0
	q = e1
	r = e2
	s = e3
	goto d
X:
	bw = l1 + 64
bi:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = eW
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if nq == eW {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	jq = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if jq == 38 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
bl:
	bx = bw
bm:
	jr = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = js
	ns = *(*int32)(unsafe.Add(a, _consts[87]))
	nt = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if nt == 3 {
		goto bi
	}
	by = ns
	e0 = eS
	e1 = eT
	e2 = eU
	e3 = eV
	goto U
Y:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i3
	Fn9150(m, b+2848, b+1096, b+1080, br)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	oP = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bu = bt + base.I32_trunc_sat_f64_u(oP)
	nf = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(nf) < 3 {
		goto bn
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if 2 < uint32(ng) {
		goto bo
	}
bn:
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cF
j:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(cH+-1) {
		goto bp
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	fY = float64(0)
	if base.F64_gt(fX, fY)|base.F64_lt(fX, fY) == 1 {
		goto Z
	}
	goto y
aa:
	bp = l1 + 64
bq:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = eK
	na = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if na == eK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	iX = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if iX == 38 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
bt:
	bq = bp
bu:
	iY = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iZ
	nc = *(*int32)(unsafe.Add(a, _consts[87]))
	nd = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if nd == 2 {
		goto bq
	}
	br = nc
	J = eG
	aC = eH
	bs = eI
	aD = eJ
	goto Y
bv:
	if aw != 195 {
		goto bw
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	eB = m1
bx:
	eC = 17
	if eB != 76 {
		h = eC
		n = f
		goto c
	}
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cw
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iE
	cx = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cw
	m3 = Fn10130(m, b+1256, b+1240)
	a = m.M
	if m3 == 0 {
		h = eC
		n = f
		goto c
	}
	eD = f + d
	iF = int64(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = iF
	oN = *(*float64)(unsafe.Add(a, uint32(eD)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = oN
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iH
	Fn10157(m, b+2752, b+1224, 127160, 5097840)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iJ
	m5 = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = m5 + 7799
	bn = Fn10113(m, eE, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bn)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = al
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	cz = cy + -1
	if 3 < uint64(cz) {
		goto z
	}
	switch base.I32_wrap_i64(cz) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto by
	}
	cA = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(cA) {
		goto bz
	}
	cB = cA
bA:
	aN = cB
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aN
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iQ
	Fn9927(m, b+2752, 2, eE, b+1208, d, b+1192, b+1176, 1, b+2560)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cD
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = am
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cD
	Fn9870(m, b+2544, b+1160, b+1144, b+1128)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iU
	Fn9115(m, b+2752, b+1112)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iW
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cE
	eF = 17
	bo = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if m9 != 2 {
		br = bo
		J = d
		aC = bo
		bs = bn
		aD = eF
		goto Y
	}
	eG = d
	eH = bo
	eI = bn
	eJ = eF
	goto aa
A:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = iC
	o = 6
	p = H
	q = ay
	r = a8
	s = az
	goto d
B:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = iA
	o = 7
	p = I
	q = aA
	r = bf
	s = aB
	goto d
ac:
	in = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iq
	Fn9150(m, b+2752, b+1304, b+1288, bl)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = is
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	oM = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bm = ez + base.I32_trunc_sat_f64_u(oM)
	mX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(mX) < 3 {
		goto bB
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if 2 < uint32(mY) {
		goto bC
	}
bB:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ct
k:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(cv+-1) {
		goto bD
	}
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	fW = float64(0)
	if base.F64_gt(fV, fW)|base.F64_lt(fV, fW) == 1 {
		goto ad
	}
ae:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = iy
	o = 8
	p = ev
	q = ew
	r = ex
	s = ey
	goto d
af:
	bj = l1 + 64
bE:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = er
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if mS == er {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ik = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if ik == 38 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
bH:
	bk = bj
bI:
	il = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = il
	im = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = im
	mU = *(*int32)(unsafe.Add(a, _consts[87]))
	mV = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if mV == 8 {
		goto bE
	}
	bl = mU
	ev = en
	ew = eo
	ex = ep
	ey = eq
	goto ac
ag:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hU
	Fn9150(m, b+2752, b+1480, b+1464, be)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hW
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bh = bg + base.I32_trunc_sat_f64_u(oJ)
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(mH) < 3 {
		goto bJ
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 2 < uint32(mI) {
		goto bK
	}
bJ:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cj
l:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	if 1 < uint64(cl+-1) {
		goto bL
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	fU = float64(0)
	if base.F64_gt(fT, fU)|base.F64_lt(fT, fU) == 1 {
		goto ah
	}
	goto B
ai:
	bc = l1 + 64
bM:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ef
	mC = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if mC == ef {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	hO = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if hO == 38 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
bP:
	bd = bc
bQ:
	hP = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hQ
	mE = *(*int32)(unsafe.Add(a, _consts[87]))
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if mF == 7 {
		goto bM
	}
	be = mE
	I = eb
	aA = ec
	bf = ed
	aB = ee
	goto ag
aj:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hp
	Fn9150(m, b+2752, b+1656, b+1640, a7)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hr
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	oG = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	ba = a9 + base.I32_trunc_sat_f64_u(oG)
	mr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(mr) < 3 {
		goto bR
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if 2 < uint32(ms) {
		goto bS
	}
bR:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = b9
m:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(cb+-1) {
		goto bT
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) == 1 {
		goto ak
	}
	goto A
al:
	a5 = l1 + 64
bU:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d3
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if mm == d3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	hj = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if hj == 38 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
bX:
	a6 = a5
bY:
	hk = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hl
	mo = *(*int32)(unsafe.Add(a, _consts[87]))
	mp = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if mp == 6 {
		goto bU
	}
	a7 = mo
	H = dZ
	ay = d0
	a8 = d1
	az = d2
	goto aj
bZ:
	if aw != 195 {
		goto b0
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	dU = md
b1:
	dV = 21
	if dU != 67 {
		h = dV
		n = f
		goto c
	}
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b0
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g0
	b1 = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b0
	mf = Fn10130(m, b+1816, b+1800)
	a = m.M
	if mf == 0 {
		h = dV
		n = f
		goto c
	}
	dW = f + d
	g1 = int64(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = g1
	oE = *(*float64)(unsafe.Add(a, uint32(dW)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = oE
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g3
	Fn10157(m, b+2752, b+1784, 97168, 5098200)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = g5
	mh = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = mh + 7799
	a3 = Fn10113(m, dX, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(a3)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = af
	V = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	b3 = b2 + -1
	if 3 < uint64(b3) {
		goto C
	}
	switch base.I32_wrap_i64(b3) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto b2
	}
	b4 = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(b4) {
		goto b3
	}
	b5 = b4
b4:
	aK = b5
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aK
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hc
	Fn9927(m, b+2752, 2, dX, b+1768, d, b+1752, b+1736, 1, b+2176)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = b7
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ag
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b7
	Fn9870(m, b+2160, b+1720, b+1704, b+1688)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hg
	Fn9115(m, b+2752, b+1672)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hi
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b8
	dY = 21
	a4 = 0
	ml = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ml != 6 {
		a7 = a4
		H = d
		ay = a4
		a8 = a3
		az = dY
		goto aj
	}
	dZ = d
	d0 = a4
	d1 = a3
	d2 = dY
	goto al
an:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gS
	Fn9150(m, b+2848, b+200, b+184, a1)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	oD = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	a2 = dS + base.I32_trunc_sat_f64_u(oD)
	l9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(l9) < 3 {
		goto b5
	}
	ma = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if 2 < uint32(ma) {
		goto b6
	}
b5:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bX
n:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	if 1 < uint64(bZ+-1) {
		goto b7
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+2600))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto ao
	}
ap:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = gY
	o = 1
	p = dO
	q = dP
	r = dQ
	s = dR
	goto d
aq:
	aZ = l1 + 64
b8:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = dK
	l4 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if l4 == dK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if gM == 38 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 1
cb:
	a0 = aZ
cc:
	gN = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gO
	l6 = *(*int32)(unsafe.Add(a, _consts[87]))
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if l7 == 1 {
		goto b8
	}
	a1 = l6
	dO = dG
	dP = dH
	dQ = dI
	dR = dJ
	goto an
ay:
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gq
	i = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	switch dy + -1 {
	case 0:
		dG = l
		dH = i
		dI = j
		dJ = k
		goto aq
	case 1:
		eG = l
		eH = i
		eI = j
		eJ = k
		goto aa
	case 2:
		eS = l
		eT = i
		eU = j
		eV = k
		goto X
	case 3:
		goto cd
	case 4:
		fi = l
		fj = i
		fk = j
		fl = k
		goto P
	case 5:
		dZ = l
		d0 = i
		d1 = j
		d2 = k
		goto al
	case 6:
		eb = l
		ec = i
		ed = j
		ee = k
		goto ai
	case 7:
		en = l
		eo = i
		ep = j
		eq = k
		goto af
	case 8:
		fx = l
		fy = i
		fz = j
		fA = k
		goto aG
	default:
	}
	lN = m.G0
	av = lN - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(av))) = 33554836
	lO = *(*int32)(unsafe.Add(a, _consts[91]))
	lP = Fn9991(m, lO, 33554854, av)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	lL = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	N = *(*int64)(unsafe.Add(a, uint32(l1+lL)+168))
	if !(18444492273895866367 < uint64(N)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2752)) = N
		goto J
	}
	if N&4398046511104 == 0 {
		aI = N
		goto aA
	}
	dz = b + 2752
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(dz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
	goto J
cd:
	lM = *(*int32)(unsafe.Add(a, _consts[1]))
	gr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2920)))
	g = l
	O = i
	P = j
	e7 = k
	t = lM
	cX = gr
	goto Q
a:
	return
aB:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	oz = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	G = f + base.I32_trunc_sat_f64_u(oz)
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	switch dA + -17 {
	case 0:
		goto bv
	case 1:
	default:
		h = dA
		n = f
		goto c
	case 4:
		goto bZ
	}
	if aw != 195 {
		goto ce
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	dB = lT
cf:
	aX = 18
	switch dB&65535 + -79 {
	case 0:
		goto cg
	default:
		h = aX
		n = f
		goto c
	case 4:
		goto bd
	}
ce:
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	dB = lU
	goto cf
cg:
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bQ
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gt
	bR = 4693597023356583936
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	lV = Fn10130(m, b+376, b+360)
	a = m.M
	if lV == 0 {
		h = aX
		n = f
		goto c
	}
	dC = f + d
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gu
	oA = *(*float64)(unsafe.Add(a, uint32(dC)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = oA
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gw
	Fn10157(m, b+2928, b+344, 3152, 5097768)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	dD = 0
	lX = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = lX + 7799
	aY = Fn10113(m, dE, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(aY)
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gy
	ax = b + 328
	bS = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	bT = bS + -1
	if 3 < uint64(bT) {
		goto ar
	}
	switch base.I32_wrap_i64(bT) {
	default:
	case 1, 2:
		goto ar
	case 3:
		goto ch
	}
	bU = *(*int64)(unsafe.Add(a, uint32(ax)))
	if 18444492273895866367 < uint64(bU) {
		goto ci
	}
	bV = bU
cj:
	aJ = bV
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aJ
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gF
	Fn9927(m, b+2896, 2, dE, b+312, d, b+296, b+280, 1, b+2648)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gJ
	Fn9870(m, b+2632, b+264, b+248, b+232)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gL
	Fn9115(m, b+2880, b+216)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bW
	dF = 18
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if l3 != 1 {
		a1 = 0
		dO = d
		dP = dD
		dQ = aY
		dR = dF
		goto an
	}
	dG = d
	dH = dD
	dI = aY
	dJ = dF
	goto aq
at:
	aJ = bS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(fO)) | -2251799813685248
	goto as
ar:
	oB = *(*float64)(unsafe.Add(a, uint32(ax)))
	fO = oB
	goto at
ch:
	aH = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_ge(aH, float64(0)) == 0 {
		goto ck
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) != 0 {
		fO = aH
		goto at
	}
ck:
	gz = Fn9997(m, aH)
	a = m.M
	aJ = gz
	goto as
ci:
	bV = 9221120237041090560
	goto cj
b9:
	l5 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = l5
	goto cb
ca:
	oC = *(*float64)(unsafe.Add(a, uint32(aZ)))
	dL = base.I32_trunc_sat_f64_u(oC)
	if dL != 0 {
		goto cl
	}
	dM = 2
cm:
	*(*int32)(unsafe.Add(a, _consts[87])) = dM
	if dL != 0 {
		goto cn
	}
	dN = l1 + 48
co:
	a0 = dN
	goto cc
cl:
	dM = 1
	goto cm
cn:
	dN = aZ
	goto co
b6:
	mb = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	u = *(*int64)(unsafe.Add(a, uint32(dS+mb)+16))
	if u == 0 {
		bY = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bY
		*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bY
		goto n
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2600)) = u
		goto n
	}
	if u&4398046511104 != 0 {
		dT = b + 2600
		*(*int64)(unsafe.Add(a, uint32(dT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2600)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
ao:
	if a1 != 2 {
		goto e
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gW
	goto b
b7:
	if bZ == 0 {
		goto ap
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gU
	mc = Fn10003(m, b+168)
	a = m.M
	if mc == 0 {
		goto ap
	}
	goto ao
b0:
	me = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	dU = me
	goto b1
C:
	aK = b2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto am
b2:
	if base.F64_ge(V, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto C
	}
cp:
	g6 = Fn9997(m, V)
	a = m.M
	aK = g6
	goto am
b3:
	b5 = 9221120237041090560
	goto b4
bV:
	mn = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = mn
	goto bX
bW:
	oF = *(*float64)(unsafe.Add(a, uint32(a5)))
	d4 = base.I32_trunc_sat_f64_u(oF)
	if d4 != 0 {
		goto cq
	}
	d5 = 2
cr:
	*(*int32)(unsafe.Add(a, _consts[87])) = d5
	if d4 != 0 {
		goto cs
	}
	d6 = l1 + 48
ct:
	a6 = d6
	goto bY
cq:
	d5 = 1
	goto cr
cs:
	d6 = a5
	goto ct
bS:
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	v = *(*int64)(unsafe.Add(a, uint32(a9+mt)+16))
	if v == 0 {
		ca = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ca
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ca
		goto m
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = v
		goto m
	}
	if v&4398046511104 != 0 {
		d7 = b + 2128
		*(*int64)(unsafe.Add(a, uint32(d7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto m
ak:
	if a7 != 2 {
		goto cu
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hv
	goto b
bT:
	if cb == 0 {
		goto A
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ht
	mu = Fn10003(m, b+1624)
	a = m.M
	if mu == 0 {
		goto A
	}
	goto ak
cu:
	d8 = a9 + H
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hw
	oH = *(*float64)(unsafe.Add(a, uint32(d8)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = oH
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hy
	Fn10157(m, b+2752, b+1608, 127032, 5098272)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hA
	mw = *(*int32)(unsafe.Add(a, _consts[0]))
	d9 = mw + 7799
	mx = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if mx == 6 {
		bb = a8
		goto cv
	}
	ea = Fn10113(m, d9, H)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(ea)
	bb = ea
cv:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ah
	W = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	cd = cc + -1
	if 3 < uint64(cd) {
		goto D
	}
	switch base.I32_wrap_i64(cd) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto cw
	}
	ce = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(ce) {
		goto cx
	}
	cf = ce
cy:
	aL = cf
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aL
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hH
	Fn9927(m, b+2752, 2, d9, b+1592, H, b+1576, b+1560, 1, b+2088)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ch
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ai
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ch
	Fn9870(m, b+2072, b+1544, b+1528, b+1512)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hL
	Fn9115(m, b+2752, b+1496)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hN
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ci
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if mB != 7 {
		be = 0
		I = H
		aA = ay
		bf = bb
		aB = az
		goto ag
	}
	eb = H
	ec = ay
	ed = bb
	ee = az
	goto ai
D:
	aL = cc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto au
cw:
	if base.F64_ge(W, float64(0)) == 0 {
		goto cz
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto D
	}
cz:
	hB = Fn9997(m, W)
	a = m.M
	aL = hB
	goto au
cx:
	cf = 9221120237041090560
	goto cy
bN:
	mD = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = mD
	goto bP
bO:
	oI = *(*float64)(unsafe.Add(a, uint32(bc)))
	eg = base.I32_trunc_sat_f64_u(oI)
	if eg != 0 {
		goto cA
	}
	eh = 2
cB:
	*(*int32)(unsafe.Add(a, _consts[87])) = eh
	if eg != 0 {
		goto cC
	}
	ei = l1 + 48
cD:
	bd = ei
	goto bQ
cA:
	eh = 1
	goto cB
cC:
	ei = bc
	goto cD
bK:
	mJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	w = *(*int64)(unsafe.Add(a, uint32(bg+mJ)+16))
	if w == 0 {
		ck = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ck
		*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ck
		goto l
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2040)) = w
		goto l
	}
	if w&4398046511104 != 0 {
		ej = b + 2040
		*(*int64)(unsafe.Add(a, uint32(ej)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ej))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2040)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto l
ah:
	if be != 2 {
		goto cE
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h0
	goto b
bL:
	if cl == 0 {
		goto B
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hY
	mK = Fn10003(m, b+1448)
	a = m.M
	if mK == 0 {
		goto B
	}
	goto ah
cE:
	ek = bg + I
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = h1
	oK = *(*float64)(unsafe.Add(a, uint32(ek)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = oK
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h3
	Fn10157(m, b+2752, b+1432, 127056, 5098344)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h5
	mM = *(*int32)(unsafe.Add(a, _consts[0]))
	el = mM + 7799
	mN = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if mN == 6 {
		bi = bf
		goto cF
	}
	em = Fn10113(m, el, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(em)
	bi = em
cF:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aj
	X = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	cn = cm + -1
	if 3 < uint64(cn) {
		goto E
	}
	switch base.I32_wrap_i64(cn) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto cG
	}
	co = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(co) {
		goto cH
	}
	cp = co
cI:
	aM = cp
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aM
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ic
	Fn9927(m, b+2752, 2, el, b+1416, I, b+1400, b+1384, 1, b+2000)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cr
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ak
	id = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cr
	Fn9870(m, b+1984, b+1368, b+1352, b+1336)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ih
	Fn9115(m, b+2752, b+1320)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ij
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cs
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if mR != 8 {
		bl = 0
		ev = I
		ew = aA
		ex = bi
		ey = aB
		goto ac
	}
	en = I
	eo = aA
	ep = bi
	eq = aB
	goto af
E:
	aM = cm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto av
cG:
	if base.F64_ge(X, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto E
	}
cJ:
	h6 = Fn9997(m, X)
	a = m.M
	aM = h6
	goto av
cH:
	cp = 9221120237041090560
	goto cI
bF:
	mT = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = mT
	goto bH
bG:
	oL = *(*float64)(unsafe.Add(a, uint32(bj)))
	es = base.I32_trunc_sat_f64_u(oL)
	if es != 0 {
		goto cK
	}
	et = 2
cL:
	*(*int32)(unsafe.Add(a, _consts[87])) = et
	if es != 0 {
		goto cM
	}
	eu = l1 + 48
cN:
	bk = eu
	goto bI
cK:
	et = 1
	goto cL
cM:
	eu = bj
	goto cN
bC:
	mZ = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	x = *(*int64)(unsafe.Add(a, uint32(ez+mZ)+16))
	if x == 0 {
		cu = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cu
		*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cu
		goto k
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1952)) = x
		goto k
	}
	if x&4398046511104 != 0 {
		eA = b + 1952
		*(*int64)(unsafe.Add(a, uint32(eA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto k
ad:
	if bl != 2 {
		goto e
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iw
	goto b
bD:
	if cv == 0 {
		goto ae
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iu
	m0 = Fn10003(m, b+1272)
	a = m.M
	if m0 == 0 {
		goto ae
	}
	goto ad
bw:
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	eB = m2
	goto bx
z:
	aN = cy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto ab
by:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto cO
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto z
	}
cO:
	iK = Fn9997(m, Y)
	a = m.M
	aN = iK
	goto ab
bz:
	cB = 9221120237041090560
	goto bA
br:
	nb = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = nb
	goto bt
bs:
	oO = *(*float64)(unsafe.Add(a, uint32(bp)))
	eL = base.I32_trunc_sat_f64_u(oO)
	if eL != 0 {
		goto cP
	}
	eM = 2
cQ:
	*(*int32)(unsafe.Add(a, _consts[87])) = eM
	if eL != 0 {
		goto cR
	}
	eN = l1 + 48
cS:
	bq = eN
	goto bu
cP:
	eM = 1
	goto cQ
cR:
	eN = bp
	goto cS
bo:
	nh = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	y = *(*int64)(unsafe.Add(a, uint32(bt+nh)+16))
	if y == 0 {
		cG = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cG
		*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cG
		goto j
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2512)) = y
		goto j
	}
	if y&4398046511104 != 0 {
		eO = b + 2512
		*(*int64)(unsafe.Add(a, uint32(eO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto j
Z:
	if br != 2 {
		goto cT
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i7
	goto b
bp:
	if cH == 0 {
		goto y
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i5
	ni = Fn10003(m, b+1064)
	a = m.M
	if ni == 0 {
		goto y
	}
	goto Z
cT:
	eP = bt + J
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i8
	oQ = *(*float64)(unsafe.Add(a, uint32(eP)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = oQ
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ja
	Fn10157(m, b+2752, b+1048, 131176, 5097912)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jc
	nk = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = nk + 7799
	nl = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if nl == 6 {
		bv = bs
		goto cU
	}
	eR = Fn10113(m, eQ, J)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(eR)
	bv = eR
cU:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = an
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	cJ = cI + -1
	if 3 < uint64(cJ) {
		goto F
	}
	switch base.I32_wrap_i64(cJ) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto cV
	}
	cK = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(cK) {
		goto cW
	}
	cL = cK
cX:
	aO = cL
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aO
	je = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jj
	Fn9927(m, b+2752, 2, eQ, b+1032, J, b+1016, b+1000, 1, b+2472)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cN
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ao
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	Fn9870(m, b+2456, b+984, b+968, b+952)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jn
	Fn9115(m, b+2752, b+936)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jp
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cO
	np = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if np != 3 {
		by = 0
		e0 = J
		e1 = aC
		e2 = bv
		e3 = aD
		goto U
	}
	eS = J
	eT = aC
	eU = bv
	eV = aD
	goto X
F:
	aO = cI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto aw
cV:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto cY
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto F
	}
cY:
	jd = Fn9997(m, Z)
	a = m.M
	aO = jd
	goto aw
cW:
	cL = 9221120237041090560
	goto cX
bj:
	nr = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = nr
	goto bl
bk:
	oR = *(*float64)(unsafe.Add(a, uint32(bw)))
	eX = base.I32_trunc_sat_f64_u(oR)
	if eX != 0 {
		goto cZ
	}
	eY = 2
c0:
	*(*int32)(unsafe.Add(a, _consts[87])) = eY
	if eX != 0 {
		goto c1
	}
	eZ = l1 + 48
c2:
	bx = eZ
	goto bm
cZ:
	eY = 1
	goto c0
c1:
	eZ = bw
	goto c2
bg:
	nx = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	z = *(*int64)(unsafe.Add(a, uint32(e4+nx)+16))
	if z == 0 {
		cQ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cQ
		*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cQ
		goto i
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2424)) = z
		goto i
	}
	if z&4398046511104 != 0 {
		e5 = b + 2424
		*(*int64)(unsafe.Add(a, uint32(e5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2424)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto i
V:
	if by != 2 {
		goto e
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jC
	goto b
bh:
	if cR == 0 {
		goto W
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jA
	ny = Fn10003(m, b+888)
	a = m.M
	if ny == 0 {
		goto W
	}
	goto V
h:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if kk != 0 {
		goto c3
	}
	oX = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.I32_trunc_sat_f64_u(oX) == 0 {
		goto c4
	}
c3:
	Fn10117(m)
	a = m.M
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = km
	Fn9116(m, b+2752, b+568)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
c4:
	if L != 2 {
		goto c5
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	goto b
c6:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kj
	L = 2
	S = aG
	ar = aU
	goto h
s:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c0
	goto t
aZ:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jO
	Fn9207(m, b+2752, b+792)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jQ
	oT = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bB = t + base.I32_trunc_sat_f64_u(oT)
	nI = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(nI) < 3 {
		goto G
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if uint32(nJ) <= 2 {
		goto G
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	C = *(*int64)(unsafe.Add(a, uint32(t+nK)+16))
	if C == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(C) {
		goto c7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = C
H:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	if 1 < uint64(cZ+-1) {
		goto c8
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2392))
	f3 = float64(0)
	if base.F64_gt(f2, f3)|base.F64_lt(f2, f3) != 1 {
		R = e
		goto u
	}
	L = O
	S = e
	ar = A
	goto h
a0:
	if B&4398046511104 != 0 {
		e9 = b + 2752
		*(*int64)(unsafe.Add(a, uint32(e9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto t
G:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cY
	goto H
c7:
	if C&4398046511104 != 0 {
		fa = b + 2392
		*(*int64)(unsafe.Add(a, uint32(fa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2392)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto H
c8:
	if cZ == 0 {
		R = e
		goto u
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jS
	nL = Fn10003(m, b+776)
	a = m.M
	if nL != 0 {
		L = O
		S = e
		ar = A
		goto h
	}
	R = e
	goto u
v:
	aT = c3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto S
a3:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto c9
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto v
	}
c9:
	jW = Fn9997(m, aa)
	a = m.M
	aT = jW
	goto S
a4:
	c7 = 9221120237041090560
	goto a5
a7:
	nU = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = nU
	goto a9
a8:
	oV = *(*float64)(unsafe.Add(a, uint32(Q)))
	fd = base.I32_trunc_sat_f64_u(oV)
	if fd != 0 {
		goto da
	}
	fe = 2
db:
	*(*int32)(unsafe.Add(a, _consts[87])) = fe
	if fd != 0 {
		goto dc
	}
	ff = l1 + 48
dd:
	bC = ff
	goto ba
da:
	fe = 1
	goto db
dc:
	ff = Q
	goto dd
w:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = da
	goto x
bb:
	if D&4398046511104 != 0 {
		fg = b + 2304
		*(*int64)(unsafe.Add(a, uint32(fg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto x
T:
	if bD != 2 {
		e = aG
		A = aU
		goto aY
	}
	goto c6
bc:
	if db == 0 {
		goto r
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kh
	n1 = Fn10003(m, b+584)
	a = m.M
	if n1 == 0 {
		goto r
	}
	goto T
c5:
	kp = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kp
	oY = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = oY
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kr
	Fn10157(m, b+2752, b+552, 3152, 5098128)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kt
	if base.I32_wrap_i64(ar) == 6 {
		bF = P
		goto de
	}
	fh = Fn10113(m, aF, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(fh)
	bF = fh
de:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = as
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	dd = dc + -1
	if 3 < uint64(dd) {
		goto I
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto df
	}
	de = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(de) {
		goto dg
	}
	df = de
dh:
	aV = df
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aV
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kA
	Fn9927(m, b+2752, 2, aF, b+536, g, b+520, b+504, 1, b+2264)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dh
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dh
	Fn9870(m, b+2248, b+488, b+472, b+456)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kE
	Fn9115(m, b+2752, b+440)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kG
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = di
	n7 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n7 != 5 {
		bI = 0
		fq = g
		fr = L
		fs = bF
		ft = S
		goto M
	}
	fi = g
	fj = L
	fk = bF
	fl = S
	goto P
I:
	aV = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto ax
df:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto di
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto I
	}
di:
	ku = Fn9997(m, ab)
	a = m.M
	aV = ku
	goto ax
dg:
	df = 9221120237041090560
	goto dh
aU:
	n9 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = n9
	goto aW
aV:
	oZ = *(*float64)(unsafe.Add(a, uint32(bG)))
	fn = base.I32_trunc_sat_f64_u(oZ)
	if fn != 0 {
		goto dj
	}
	fo = 2
dk:
	*(*int32)(unsafe.Add(a, _consts[87])) = fo
	if fn != 0 {
		goto dl
	}
	fp = l1 + 48
dm:
	bH = fp
	goto aX
dj:
	fo = 1
	goto dk
dl:
	fp = bG
	goto dm
aR:
	of = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(fu+of)+16))
	if E == 0 {
		dk = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dk
		*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dk
		goto g
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2216)) = E
		goto g
	}
	if E&4398046511104 != 0 {
		fv = b + 2216
		*(*int64)(unsafe.Add(a, uint32(fv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto g
N:
	if bI != 2 {
		goto e
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kT
	goto b
aS:
	if dl == 0 {
		goto O
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kR
	og = Fn10003(m, b+392)
	a = m.M
	if og == 0 {
		goto O
	}
	goto N
o:
	aW = dm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto K
aC:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto dn
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto o
	}
dn:
	kZ = Fn9997(m, ac)
	a = m.M
	aW = kZ
	goto K
aD:
	dp = 9221120237041090560
	goto aE
aI:
	on = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = on
	goto aK
aJ:
	o2 = *(*float64)(unsafe.Add(a, uint32(bK)))
	fC = base.I32_trunc_sat_f64_u(o2)
	if fC != 0 {
		goto do
	}
	fD = 2
dp:
	*(*int32)(unsafe.Add(a, _consts[87])) = fD
	if fC != 0 {
		goto dq
	}
	fE = l1 + 48
dr:
	bL = fE
	goto aL
do:
	fD = 1
	goto dp
dq:
	fE = bK
	goto dr
aN:
	ot = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	F = *(*int64)(unsafe.Add(a, uint32(fJ+ot)+16))
	if F == 0 {
		du = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1856)) = du
		*(*int64)(unsafe.Add(a, uint32(b)+1848)) = du
		goto f
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1848)) = F
		goto f
	}
	if F&4398046511104 != 0 {
		fK = b + 1848
		*(*int64)(unsafe.Add(a, uint32(fK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1848)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto f
p:
	if bM != 2 {
		goto e
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lo
	goto b
aO:
	if dv == 0 {
		goto L
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lm
	ou = Fn10003(m, b+8)
	a = m.M
	if ou == 0 {
		goto L
	}
	goto p
	goto p
}
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e0, b, e1, e2, e3, e4, e5, e6, e7, aS, c, g, e8, h, ai, e9 int32
	var aT, aU, aV, fa, fb, fc, aW, i, fd, j, aj, fe, aX, aY, aZ, ff int32
	var fg, a0, k, fh, l, ak, fi, a1, a2, a3, fj, fk, fl, a4, n, fm int32
	var o, al, fn, a5, a6, a7, fo, fp, fq, a8, p, fr, q, am, fs, a9 int32
	var ba, bb, ft, fu, fv, bc, r, fw, s, an, fx, bd, be, bf, fy, fz int32
	var fA, fB, bg, t, fC, u, ao, fD, bh, bi, bj, fE, fF, bk, v, fG int32
	var w, ap, fH, bl, bm, bn, fI, fJ, fK, bo, x, fL, y, aq, fM, bp int32
	var bq, br, fN, fO, fP, bs, z, fQ, A, ar, fR, bt, bu, bv, fS, fT int32
	var fU, fV, bw, B, fW, C, as, fX, bx, by, bz, fY, fZ, bA, D, f0 int32
	var E, at, f1, bB, bC, bD, f2, f3, bE, F, f4, G, au, f5, bF, bG int32
	var bH, f6, f7, bI, bJ, f8, f9, ga, gb, bK, H, gc, I, av, gd, bL int32
	var bM, bN, ge, gf, bO, J, gg, K, aw, gh, bP, bQ, bR, gi, gj, gk int32
	var bS, L, gl, N, ax, gm, bT, bU, bV, gn, gp, gq, gr, gs, bW, O int32
	var gt, P, ay, gu, bX, bY, bZ, gv, gw, b0, gx, b1, Q, gy, R, az int32
	var gz, b2, b3, b4, gA, gB, b5, b6, gC, b7, b8, gD, gE, e, gF, gG int32
	var gH, gI, b9, S, gJ, T, aA, gK, ca, cb, cc, gL, gM, gN, gO, cd int32
	var U, gP, V, aB, gQ, ce, cf, cg, gR, gS, ch, W, gT, X, aC, gU int32
	var ci, cj, ck, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, cl, g6 int32
	var g7, g8, Y, g9, cm, ha, hb, hc, hd, he, hf, hg, cn, Z, hh, aa int32
	var aD, hi, co, cp, cq, hj, hk, cr, ab, hl, ac, aE, hm, cs, ct, cu int32
	var hn, ho, hp, hq, hr, cv, ad, hs, ae, aF, ht, cw, cx, cy, hu, hv int32
	var hw int32
	var d, cz, hx, hy, cA, hz, cB, hA, hB, cC, hC, hD, hE, hF, hG, cD int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, aG, aH, cE, cF int64
	var hT, hU, cG, hV, hW, hX, hY, hZ, h0, cH, cI, h1, h2, h3, h4, h5 int64
	var h6, h7, h8, aI, aJ, cJ, cK, h9, ia, cL, ib, ic, id, ie, ig, ih int64
	var cM, cN, ii, ij, cO, ik, il, im, in, io, ip, cP, cQ, iq, ir, is int64
	var it, iu, iv, cR, cS, iw, ix, cT, iy, iz, iA, iB, cU, iC, iD, iE int64
	var iF, iG, iH, cV, cW, iI, iJ, iK, iL, iM, iN, cX, cY, iO, iP, iQ int64
	var iR, iS, iT, iU, iV, cZ, iW, iX, iY, iZ, i0, i1, c0, c1, c2, c3 int64
	var i2, i3, i4, i5, c4, c5, i6, i7, i8, i9, c6, ja, jb, c7, jc, jd int64
	var je, jf, jg, jh, c8, c9, ji, jj, jk, jl, jm, jn, jo, jp, da, db int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, dc, dd, jC, jD int64
	var de, jE, jF, df, jG, jH, dg, dh, jI, jJ, di, jK, jL, jM, jN, jO int64
	var jP, aK, aL, dj, dk, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, aM int64
	var aN, dl, dm, j0, j1, dn, j2, j3, j4, j5, j6, j7, j8, j9, do, dp int64
	var ka, kb, kc, kd, ke, kf, af, ag, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq, kr, dq, dr, ks, kt, ku, kv, ds, kw, kx, ky, kz, kA int64
	var kB, kC, kD, dt, du, dv, kE, kF, dw, dx, kG, kH, kI, dy, dz, kJ int64
	var kK, kL, dA, dB, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX int64
	var kY, kZ, k0, k1, k2, k3, dC, k4, k5, aO, k6, aP, k7, k8, k9, la int64
	var lb, lc, ld, le, lf, lg, lh, aQ, aR, dD, dE, li, lj, dF, lk, ll int64
	var lm, ln, lo, lp, dG, lq, lr, ls, lt, lu, lv, dH, dI, lw, lx, ly int64
	var lz, lA, lB, dJ, dK, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, lP, dL, lQ, lR, dM, lS, lT, lU, lV, lW, lX, dN, dO, dP int64
	var dQ, lY, lZ, l6, l7, dR, dS, dT, l8, dU, dV, l9, ma, mb, mc, md int64
	var me, mf, mg, dW, mh, mi, mj, dX, mk, ml, mm, mn, mo, mp, mq, mr int64
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, dY int64
	var dZ, mH, mI, mJ, mK, mL, mM, d0, d1, mN, mO, mP, mQ, mR, mS, mT int64
	var mU, mV, mW, d2, d3, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, d4, nf, ng, nh, ni, nj, nk, nl, nm int64
	var d5, d6, nn, no, np, nq, d7, d8, d9, nr, ns, nt, nu, nv, ea int64
	var eb, ec, ed, ee, ef, eg, nw, nx, eh, ei, ny, nz, nA, nB, ej, ek float64
	var nC, nD, el, em, nE, nF, nG, nH, en, eo, ep, eq, nI, nJ, nK, nL float64
	var er, es, nM, nN, nO, nP, et, eu, ev, ew, nQ, nR, nS, nT, nU, nV float64
	var ex, ey, ez, eA, eB, eC, eD, nW, nX, nY, nZ, eE, eF, n0, n1, n2 float64
	var n3, ah, eG, eH, n4, n5, eI, eJ, n6, n7, f, eK, eL, eM, eN, eO float64
	var n8, n9, eP, eQ, eR, eS, oa, ob, oc, od, eT, eU, eV, eW, oe, of float64
	var og, oh, oi, oj, ok, eX, eY, ol, om, eZ float64
	e0 = m.G0
	b = e0 - 5248
	m.G0 = b
	if 33030144 <= uint32(b+3200) {
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(e1-(b+3200)) < 131073 {
		goto m
	}
	Fn8678(m, b+3200)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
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
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cz+-1) {
		goto ap
	}
	eb = *(*float64)(unsafe.Add(a, uint32(l4)))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) != 1 {
		goto f
	}
aq:
	ed = float64(136616)
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ed
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cA
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hz
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cB+-1) {
		goto as
	}
	ee = *(*float64)(unsafe.Add(a, uint32(l4)))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) != 1 {
		goto g
	}
at:
	eg = float64(147544)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eg
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cC
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hD
	Fn9878(m, b+3136, b+2528, b+2512)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cD
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hI
	Fn10157(m, b+3168, b+2496, 128032, 3623712)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hK
	Fn10157(m, b+3088, b+2480, 128016, 3623784)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hO
	aS = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	nw = *(*float64)(unsafe.Add(a, uint32(l2)))
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hP == 7 {
		goto av
	}
	g = aS
aw:
	if g == 0 {
		h = aS
		goto ax
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = e8
ax:
	if h == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[92])))
	if int32(uint32(ai)>>16) != h {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aT = c + e9
	aU = ai & 65535
	aV = aU << 3
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hQ
	nx = *(*float64)(unsafe.Add(a, uint32(aT+aV+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nx
ay:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aG
	cE = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cE
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aG
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hT
	Fn9870(m, b+2832, b+2448, b+2432, b+2416)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(cG+-1) {
		goto az
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) == 1 {
		goto o
	}
p:
	bE = 0
	nU = *(*float64)(unsafe.Add(a, uint32(l2)))
	jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jy == 7 {
		goto aA
	}
	F = bE
aB:
	if F == 0 {
		G = bE
		goto aC
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = f4
aC:
	if G == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[93])))
	if int32(uint32(au)>>16) != G {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bF = c + f5
	bG = au & 65535
	bH = bG << 3
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jz
	nV = *(*float64)(unsafe.Add(a, uint32(bF+bH+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nV
aD:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dc
	jC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jD
	Fn9881(m, b+2768, b+1712, b+1696)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if 1 < uint64(de+-1) {
		goto aE
	}
	bI = 1
	ex = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	ey = float64(0)
	if base.F64_gt(ex, ey)|base.F64_lt(ex, ey) == bI {
		goto r
	}
	f = float64(1)
	e = bI
b:
	kS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kX
	Fn9873(m, b+2848, b+1104, b+1088, b+1072)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k3
	Fn9873(m, b+2848, b+1056, b+1040, b+1024)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dC+-1) {
		goto aF
	}
	eK = *(*float64)(unsafe.Add(a, uint32(l4)))
	eL = float64(0)
	if base.F64_gt(eK, eL)|base.F64_lt(eK, eL) != 1 {
		goto h
	}
aG:
	eM = float64(148536)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eM
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aO
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k6
	if e != 0 {
		goto aI
	}
	eN = float64(97528)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = eN
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aP
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aP
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 195
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aP
	Fn9873(m, b+2848, b+992, b+976, b+960)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	eO = float64(0)
	if base.F64_gt(f, eO)|base.F64_lt(f, eO) != 1 {
		goto d
	}
	lc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ld
	b9 = 0
	n8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	le = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if le == 7 {
		goto aK
	}
	S = b9
aL:
	if S == 0 {
		T = b9
		goto aM
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = gJ
aM:
	if T == 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[94])))
	if int32(uint32(aA)>>16) != T {
		goto s
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	ca = c + gK
	cb = aA & 65535
	cc = cb << 3
	lf = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lf
	n9 = *(*float64)(unsafe.Add(a, uint32(ca+cc+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = n9
aN:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aQ
	dD = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dD
	dE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	li = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = li
	Fn9870(m, b+2640, b+928, b+912, b+896)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(dF+-1) {
		goto aO
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	eQ = float64(0)
	if base.F64_gt(eP, eQ)|base.F64_lt(eP, eQ) == 1 {
		goto t
	}
d:
	lM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lP
	Fn9878(m, b+2608, b+704, b+688)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(dL+-1) {
		goto aP
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) != 1 {
		goto i
	}
u:
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(d4+-1) {
		goto aQ
	}
	eX = *(*float64)(unsafe.Add(a, uint32(l4)))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) == 1 {
		goto v
	}
j:
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	m.G0 = b + 5248
	return
a:
	return
f:
	ed = float64(147544)
	goto ar
ap:
	if cz == 0 {
		goto f
	}
	hx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hy
	e3 = Fn10003(m, b+2560)
	a = m.M
	if e3 != 0 {
		goto aq
	}
	goto f
g:
	eg = float64(136600)
	goto au
as:
	if cB == 0 {
		goto g
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hB
	e4 = Fn10003(m, b+2544)
	a = m.M
	if e4 != 0 {
		goto at
	}
	goto g
av:
	g = base.I32_trunc_sat_f64_u(nw)
	goto aw
n:
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hS
	Fn9162(m, b+2848, b+2464, 267832, 3623856)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto ay
w:
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ds+-1) {
		goto aR
	}
	eG = *(*float64)(unsafe.Add(a, uint32(l5)))
	eH = float64(0)
	if base.F64_gt(eG, eH)|base.F64_lt(eG, eH) == 1 {
		goto x
	}
aS:
	f = ah
	e = 0
	goto b
c:
	ah = float64(1)
	goto w
o:
	aW = 0
	ny = *(*float64)(unsafe.Add(a, uint32(l2)))
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hX == 7 {
		goto aT
	}
	i = aW
aU:
	if i == 0 {
		j = aW
		goto aV
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = fd
aV:
	if j == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[95])))
	if int32(uint32(aj)>>16) != j {
		goto y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aX = c + fe
	aY = aj & 65535
	aZ = aY << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hY
	nz = *(*float64)(unsafe.Add(a, uint32(aX+aZ+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nz
aW:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cH
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h2
	Fn9881(m, b+3056, b+2368, b+2352)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = h4
	a0 = 0
	nA = *(*float64)(unsafe.Add(a, uint32(l2)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h5 == 7 {
		goto aX
	}
	k = a0
aY:
	if k == 0 {
		l = a0
		goto aZ
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = fh
aZ:
	if l == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[96])))
	if int32(uint32(ak)>>16) != l {
		goto z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a1 = c + fi
	a2 = ak & 65535
	a3 = a2 << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = h6
	nB = *(*float64)(unsafe.Add(a, uint32(a1+a3+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nB
a0:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aI
	cJ = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cJ
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aI
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h9
	Fn9870(m, b+2800, b+2320, b+2304, b+2288)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(cL+-1) {
		goto a1
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ek = float64(0)
	if base.F64_gt(ej, ek)|base.F64_lt(ej, ek) == 1 {
		goto A
	}
B:
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cZ+-1) {
		goto a2
	}
	er = *(*float64)(unsafe.Add(a, uint32(l4)))
	es = float64(0)
	if base.F64_gt(er, es)|base.F64_lt(er, es) == 1 {
		goto C
	}
D:
	bs = 0
	nO = *(*float64)(unsafe.Add(a, uint32(l2)))
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i2 == 7 {
		goto a3
	}
	z = bs
a4:
	if z == 0 {
		A = bs
		goto a5
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fQ
a5:
	if A == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[97])))
	if int32(uint32(ar)>>16) != A {
		goto E
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bt = c + fR
	bu = ar & 65535
	bv = bu << 3
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = i3
	nP = *(*float64)(unsafe.Add(a, uint32(bt+bv+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nP
a6:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c4
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i7
	Fn9881(m, b+2848, b+1888, b+1872)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = i9
a7:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(c6+-1) {
		goto a8
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	eu = float64(0)
	if base.F64_gt(et, eu)|base.F64_lt(et, eu) == 1 {
		goto F
	}
G:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jx
	goto c
az:
	if cG == 0 {
		goto p
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hW
	fc = Fn10003(m, b+2400)
	a = m.M
	if fc == 0 {
		goto p
	}
	goto o
aT:
	i = base.I32_trunc_sat_f64_u(ny)
	goto aU
y:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h0
	Fn9162(m, b+2848, b+2384, 269720, 3623928)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto aW
aX:
	k = base.I32_trunc_sat_f64_u(nA)
	goto aY
z:
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h8
	Fn9162(m, b+2848, b+2336, 267832, 3624000)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto a0
H:
	f = float64(0)
	e = 1
	goto b
A:
	a4 = 0
	nC = *(*float64)(unsafe.Add(a, uint32(l2)))
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if id == 7 {
		goto a9
	}
	n = a4
ba:
	if n == 0 {
		o = a4
		goto bb
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = fm
bb:
	if o == 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[98])))
	if int32(uint32(al)>>16) != o {
		goto I
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	a5 = c + fn
	a6 = al & 65535
	a7 = a6 << 3
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ie
	nD = *(*float64)(unsafe.Add(a, uint32(a5+a7+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nD
bc:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cM
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ij
	Fn9881(m, b+2992, b+2240, b+2224)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cO+-1) {
		goto bd
	}
	el = *(*float64)(unsafe.Add(a, uint32(l4)))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto J
	}
K:
	bc = 0
	nG = *(*float64)(unsafe.Add(a, uint32(l2)))
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if is == 7 {
		goto be
	}
	r = bc
bf:
	if r == 0 {
		s = bc
		goto bg
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = fw
bg:
	if s == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[99])))
	if int32(uint32(an)>>16) != s {
		goto L
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bd = c + fx
	be = an & 65535
	bf = be << 3
	it = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = it
	nH = *(*float64)(unsafe.Add(a, uint32(bd+bf+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nH
bh:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cR
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ix
	Fn9881(m, b+2976, b+2128, b+2112)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
bi:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(cT+-1) {
		goto bj
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	eo = float64(0)
	if base.F64_gt(en, eo)|base.F64_lt(en, eo) == 1 {
		goto M
	}
N:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iV
	goto H
a1:
	if cL == 0 {
		goto B
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ic
	fl = Fn10003(m, b+2272)
	a = m.M
	if fl == 0 {
		goto B
	}
	goto A
a9:
	n = base.I32_trunc_sat_f64_u(nC)
	goto ba
I:
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ih
	Fn9162(m, b+2848, b+2256, 269720, 3624072)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto bc
J:
	a8 = 0
	nE = *(*float64)(unsafe.Add(a, uint32(l2)))
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if im == 7 {
		goto bk
	}
	p = a8
bl:
	if p == 0 {
		q = a8
		goto bm
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = fr
bm:
	if q == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[100])))
	if int32(uint32(am)>>16) != q {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a9 = c + fs
	ba = am & 65535
	bb = ba << 3
	in = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = in
	nF = *(*float64)(unsafe.Add(a, uint32(a9+bb+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nF
bn:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cP
	Fn10157(m, b+2944, b+2176, 97528, 3624216)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ir
	Fn7716(m, b+2976, b+2160)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto bi
bd:
	if cO == 0 {
		goto K
	}
	ik = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = il
	fq = Fn10003(m, b+2208)
	a = m.M
	if fq == 0 {
		goto K
	}
	goto J
bk:
	p = base.I32_trunc_sat_f64_u(nE)
	goto bl
O:
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ip
	Fn9162(m, b+2848, b+2192, 245536, 3624144)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto bn
be:
	r = base.I32_trunc_sat_f64_u(nG)
	goto bf
L:
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iv
	Fn9162(m, b+2848, b+2144, 309856, 3624288)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto bh
M:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iB
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cU+-1) {
		goto bo
	}
	ep = *(*float64)(unsafe.Add(a, uint32(l4)))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) == 1 {
		goto P
	}
Q:
	bk = 0
	nK = *(*float64)(unsafe.Add(a, uint32(l2)))
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iK == 7 {
		goto bp
	}
	v = bk
bq:
	if v == 0 {
		w = bk
		goto br
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = fG
br:
	if w == 0 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[101])))
	if int32(uint32(ap)>>16) != w {
		goto R
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bl = c + fH
	bm = ap & 65535
	bn = bm << 3
	iL = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iL
	nL = *(*float64)(unsafe.Add(a, uint32(bl+bn+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nL
bs:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cX
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iP
	Fn9881(m, b+2848, b+2000, b+1984)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iR
bt:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iT
	ah = float64(0)
	goto w
bj:
	if cT == 0 {
		goto N
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iz
	fA = Fn10003(m, b+2096)
	a = m.M
	if fA == 0 {
		goto N
	}
	goto M
P:
	bg = 0
	nI = *(*float64)(unsafe.Add(a, uint32(l2)))
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iE == 7 {
		goto bu
	}
	t = bg
bv:
	if t == 0 {
		u = bg
		goto bw
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = fC
bw:
	if u == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[102])))
	if int32(uint32(ao)>>16) != u {
		goto S
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bh = c + fD
	bi = ao & 65535
	bj = bi << 3
	iF = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iF
	nJ = *(*float64)(unsafe.Add(a, uint32(bh+bj+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nJ
bx:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cV
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iJ
	Fn9881(m, b+2960, b+2048, b+2032)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto bt
bo:
	if cU == 0 {
		goto Q
	}
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iD
	fB = Fn10003(m, b+2080)
	a = m.M
	if fB == 0 {
		goto Q
	}
	goto P
bu:
	t = base.I32_trunc_sat_f64_u(nI)
	goto bv
S:
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iH
	Fn9162(m, b+2848, b+2064, 269720, 3624360)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto bx
bp:
	v = base.I32_trunc_sat_f64_u(nK)
	goto bq
R:
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iN
	Fn9162(m, b+2848, b+2016, 295712, 3624432)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bs
C:
	bo = 0
	nM = *(*float64)(unsafe.Add(a, uint32(l2)))
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iY == 7 {
		goto by
	}
	x = bo
bz:
	if x == 0 {
		y = bo
		goto bA
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fL
bA:
	if y == 0 {
		goto T
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[103])))
	if int32(uint32(aq)>>16) != y {
		goto T
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bp = c + fM
	bq = aq & 65535
	br = bq << 3
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iZ
	nN = *(*float64)(unsafe.Add(a, uint32(bp+br+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nN
bB:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c0
	Fn10157(m, b+2848, b+1936, 97528, 3624576)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c2
	Fn7716(m, b+2976, b+1920)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto a7
a2:
	if cZ == 0 {
		goto D
	}
	iW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iX
	fK = Fn10003(m, b+1968)
	a = m.M
	if fK == 0 {
		goto D
	}
	goto C
by:
	x = base.I32_trunc_sat_f64_u(nM)
	goto bz
T:
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = i1
	Fn9162(m, b+2848, b+1952, 245536, 3624504)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto bB
a3:
	z = base.I32_trunc_sat_f64_u(nO)
	goto a4
E:
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i5
	Fn9162(m, b+2848, b+1904, 309856, 3624648)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto a6
F:
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(c7+-1) {
		goto bC
	}
	ev = *(*float64)(unsafe.Add(a, uint32(l4)))
	ew = float64(0)
	if base.F64_gt(ev, ew)|base.F64_lt(ev, ew) == 1 {
		goto U
	}
V:
	bA = 0
	nS = *(*float64)(unsafe.Add(a, uint32(l2)))
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jm == 7 {
		goto bD
	}
	D = bA
bE:
	if D == 0 {
		E = bA
		goto bF
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = f0
bF:
	if E == 0 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[104])))
	if int32(uint32(at)>>16) != E {
		goto W
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bB = c + f1
	bC = at & 65535
	bD = bC << 3
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jn
	nT = *(*float64)(unsafe.Add(a, uint32(bB+bD+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nT
bG:
	da = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = da
	jq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jr
	Fn9881(m, b+2848, b+1760, b+1744)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jt
bH:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jv
	goto H
a8:
	if c6 == 0 {
		goto G
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jb
	fU = Fn10003(m, b+1856)
	a = m.M
	if fU == 0 {
		goto G
	}
	goto F
U:
	bw = 0
	nQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if je == 7 {
		goto bI
	}
	B = bw
bJ:
	if B == 0 {
		C = bw
		goto bK
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = fW
bK:
	if C == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[105])))
	if int32(uint32(as)>>16) != C {
		goto X
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bx = c + fX
	by = as & 65535
	bz = by << 3
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jf
	nR = *(*float64)(unsafe.Add(a, uint32(bx+bz+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nR
bL:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c8
	ji = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jj
	Fn9881(m, b+2848, b+1808, b+1792)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jl
	goto bH
bC:
	if c7 == 0 {
		goto V
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jd
	fV = Fn10003(m, b+1840)
	a = m.M
	if fV == 0 {
		goto V
	}
	goto U
bI:
	B = base.I32_trunc_sat_f64_u(nQ)
	goto bJ
X:
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jh
	Fn9162(m, b+2848, b+1824, 269720, 3624720)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bL
bD:
	D = base.I32_trunc_sat_f64_u(nS)
	goto bE
W:
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jp
	Fn9162(m, b+2848, b+1776, 295712, 3624792)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto bG
aA:
	F = base.I32_trunc_sat_f64_u(nU)
	goto aB
q:
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jB
	Fn9162(m, b+2848, b+1728, 309856, 3624864)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto aD
r:
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(df+-1) {
		goto bM
	}
	eA = *(*float64)(unsafe.Add(a, uint32(l4)))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) == 1 {
		goto Y
	}
e:
	bW = 0
	n2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ko == 7 {
		goto bN
	}
	O = bW
bO:
	if O == 0 {
		P = bW
		goto bP
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = gt
bP:
	if P == 0 {
		goto Z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[106])))
	if int32(uint32(ay)>>16) != P {
		goto Z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bX = c + gu
	bY = ay & 65535
	bZ = bY << 3
	kp = int64(*(*uint8)(unsafe.Add(a, uint32(bX+bY+bZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kp
	n3 = *(*float64)(unsafe.Add(a, uint32(bX+bZ+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = n3
bQ:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dq
	ks = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kt
	Fn9881(m, b+2848, b+1280, b+1264)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kv
	goto c
aE:
	ez = float64(1)
	bJ = 1
	if de == 0 {
		f = ez
		e = bJ
		goto b
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jF
	f8 = Fn10003(m, b+1680)
	a = m.M
	if f8 == 0 {
		f = ez
		e = bJ
		goto b
	}
	goto r
Y:
	dg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dg
	dh = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dh
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dg
	Fn9906(m, b+2752, b+1648, b+1632)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(di+-1) {
		goto bR
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		goto e
	}
aa:
	bK = 0
	nW = *(*float64)(unsafe.Add(a, uint32(l2)))
	jM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jM == 7 {
		goto bS
	}
	H = bK
bT:
	if H == 0 {
		I = bK
		goto bU
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = gc
bU:
	if I == 0 {
		goto ab
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[107])))
	if int32(uint32(av)>>16) != I {
		goto ab
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bL = c + gd
	bM = av & 65535
	bN = bM << 3
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jN
	nX = *(*float64)(unsafe.Add(a, uint32(bL+bN+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nX
bV:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aK
	dj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dj
	dk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aL
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jQ
	Fn9870(m, b+2848, b+1584, b+1568, b+1552)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = jV
	bO = 0
	nY = *(*float64)(unsafe.Add(a, uint32(l2)))
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jW == 7 {
		goto bW
	}
	J = bO
bX:
	if J == 0 {
		K = bO
		goto bY
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = gg
bY:
	if K == 0 {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[108])))
	if int32(uint32(aw)>>16) != K {
		goto ac
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bP = c + gh
	bQ = aw & 65535
	bR = bQ << 3
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jX
	nZ = *(*float64)(unsafe.Add(a, uint32(bP+bR+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = nZ
bZ:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aM
	dl = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dl
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aM
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j0
	Fn9870(m, b+2704, b+1520, b+1504, b+1488)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(dn+-1) {
		goto b0
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) != 1 {
		goto k
	}
	goto c
bM:
	if df == 0 {
		goto e
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jH
	f9 = Fn10003(m, b+1664)
	a = m.M
	if f9 == 0 {
		goto e
	}
	goto Y
bR:
	if di == 0 {
		goto aa
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jL
	gb = Fn10003(m, b+1616)
	a = m.M
	if gb != 0 {
		goto e
	}
	goto aa
bS:
	H = base.I32_trunc_sat_f64_u(nW)
	goto bT
ab:
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jP
	Fn9162(m, b+2848, b+1600, 269720, 3624936)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto bV
bW:
	J = base.I32_trunc_sat_f64_u(nY)
	goto bX
ac:
	jY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jZ
	Fn9162(m, b+2848, b+1536, 267832, 3625008)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto bZ
k:
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = j5
	bS = 0
	n0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j6 == 7 {
		goto b1
	}
	L = bS
b2:
	if L == 0 {
		N = bS
		goto b3
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = gl
b3:
	if N == 0 {
		goto ad
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[109])))
	if int32(uint32(ax)>>16) != N {
		goto ad
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bT = c + gm
	bU = ax & 65535
	bV = bU << 3
	j7 = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = j7
	n1 = *(*float64)(unsafe.Add(a, uint32(bT+bV+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = n1
b4:
	do = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = do
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kb
	Fn10157(m, b+2912, b+1440, 368, 3625152)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kd
	Fn10157(m, b+2896, b+1424, 128032, 3625224)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kf
	Fn10157(m, b+2880, b+1408, 128016, 3625296)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ag
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kj = *(*int64)(unsafe.Add(a, uint32(l2)))
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ki
	km = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ag
	Fn9924(m, b+2848, b+1392, b+1376, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto c
b0:
	if dn == 0 {
		goto k
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j3
	gk = Fn10003(m, b+1472)
	a = m.M
	if gk != 0 {
		goto c
	}
	goto k
b1:
	L = base.I32_trunc_sat_f64_u(n0)
	goto b2
ad:
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j9
	Fn9162(m, b+2848, b+1456, 280808, 3625080)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto b4
bN:
	O = base.I32_trunc_sat_f64_u(n2)
	goto bO
Z:
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kr
	Fn9162(m, b+2848, b+1296, 295712, 3625368)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto bQ
x:
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kz
	b1 = 0
	n4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kA == 7 {
		goto b5
	}
	Q = b1
b6:
	if Q == 0 {
		R = b1
		goto b7
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = gy
b7:
	if R == 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[110])))
	if int32(uint32(az)>>16) != R {
		goto ae
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	b2 = c + gz
	b3 = az & 65535
	b4 = b3 << 3
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kB
	n5 = *(*float64)(unsafe.Add(a, uint32(b2+b4+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = n5
b8:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dt
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dv+-1) {
		goto b9
	}
	eI = *(*float64)(unsafe.Add(a, uint32(l4)))
	eJ = float64(0)
	if base.F64_gt(eI, eJ)|base.F64_lt(eI, eJ) == 1 {
		goto af
	}
ag:
	dy = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(l1)
	b7 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	b8 = c + b7
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(b8)+1232)))
	n7 = *(*float64)(unsafe.Add(a, uint32(b8)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dz
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kJ
	Fn10157(m, b+2848, b+1184, 302944, 3625584)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kL
ca:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dB
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kO
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kR
	Fn9876(m, b+2848, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto aS
aR:
	b0 = 0
	if ds == 0 {
		f = ah
		e = b0
		goto b
	}
	kw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kx
	gx = Fn10003(m, b+1248)
	a = m.M
	if gx == 0 {
		f = ah
		e = b0
		goto b
	}
	goto x
b5:
	Q = base.I32_trunc_sat_f64_u(n4)
	goto b6
ae:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kD
	Fn9162(m, b+2848, b+1232, 245448, 3625440)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b8
af:
	dw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(l1)
	b5 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	b6 = c + b5
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(b6)+1232)))
	n6 = *(*float64)(unsafe.Add(a, uint32(b6)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dx
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kG
	Fn10157(m, b+2848, b+1200, 302984, 3625512)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kI
	goto ca
b9:
	if dv == 0 {
		goto ag
	}
	kE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kF
	gB = Fn10003(m, b+1216)
	a = m.M
	if gB == 0 {
		goto ag
	}
	goto af
h:
	eM = float64(146680)
	goto aH
aF:
	if dC == 0 {
		goto h
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = k5
	gH = Fn10003(m, b+1008)
	a = m.M
	if gH != 0 {
		goto aG
	}
	goto h
aI:
	eN = float64(3152)
	goto aJ
aK:
	S = base.I32_trunc_sat_f64_u(n8)
	goto aL
s:
	lg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lh
	Fn9162(m, b+2848, b+944, 267904, 3625656)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto aN
t:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = lp
	dG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dG+-1) {
		goto cb
	}
	eR = *(*float64)(unsafe.Add(a, uint32(l4)))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto ah
	}
ai:
	ch = 0
	oc = *(*float64)(unsafe.Add(a, uint32(l2)))
	ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ly == 7 {
		goto cc
	}
	W = ch
cd:
	if W == 0 {
		X = ch
		goto ce
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = gT
ce:
	if X == 0 {
		goto aj
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[111])))
	if int32(uint32(aC)>>16) != X {
		goto aj
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	ci = c + gU
	cj = aC & 65535
	ck = cj << 3
	lz = int64(*(*uint8)(unsafe.Add(a, uint32(ci+cj+ck&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lz
	od = *(*float64)(unsafe.Add(a, uint32(ci+ck+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = od
cf:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dJ
	lC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lD
	Fn9881(m, b+2848, b+784, b+768)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lF
cg:
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lL
	Fn9873(m, b+2848, b+752, b+736, b+720)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto d
aO:
	if dF == 0 {
		goto d
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ll
	gN = Fn10003(m, b+880)
	a = m.M
	if gN == 0 {
		goto d
	}
	goto t
ah:
	cd = 0
	oa = *(*float64)(unsafe.Add(a, uint32(l2)))
	ls = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ls == 7 {
		goto ch
	}
	U = cd
ci:
	if U == 0 {
		V = cd
		goto cj
	}
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = gP
cj:
	if V == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[112])))
	if int32(uint32(aB)>>16) != V {
		goto ak
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	ce = c + gQ
	cf = aB & 65535
	cg = cf << 3
	lt = int64(*(*uint8)(unsafe.Add(a, uint32(ce+cf+cg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lt
	ob = *(*float64)(unsafe.Add(a, uint32(ce+cg+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = ob
ck:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dH
	lw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lx
	Fn9881(m, b+3072, b+832, b+816)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto cg
cb:
	if dG == 0 {
		goto ai
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lr
	gO = Fn10003(m, b+864)
	a = m.M
	if gO == 0 {
		goto ai
	}
	goto ah
ch:
	U = base.I32_trunc_sat_f64_u(oa)
	goto ci
ak:
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lv
	Fn9162(m, b+2848, b+848, 269720, 3625728)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto ck
cc:
	W = base.I32_trunc_sat_f64_u(oc)
	goto cd
aj:
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lB
	Fn9162(m, b+2848, b+800, 295712, 3625800)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto cf
i:
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dM+-1) {
		goto cl
	}
	eV = *(*float64)(unsafe.Add(a, uint32(l4)))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) == 1 {
		goto al
	}
l:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mG
	Fn9878(m, b+2848, b+368, b+352)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dY
	Fn10157(m, b+3040, b+336, 97528, 3626160)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mI
	hg = Fn10129(m, b+320, 102208, 10)
	a = m.M
	if hg != 0 {
		goto cm
	}
	cn = 0
	oh = *(*float64)(unsafe.Add(a, uint32(l2)))
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mJ == 7 {
		goto cn
	}
	Z = cn
co:
	if Z == 0 {
		aa = cn
		goto cp
	}
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = hh
cp:
	if aa == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[113])))
	if int32(uint32(aD)>>16) != aa {
		goto am
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	co = c + hi
	cp = aD & 65535
	cq = cp << 3
	mK = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = mK
	oi = *(*float64)(unsafe.Add(a, uint32(co+cq+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = oi
cq:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d0
	mN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mQ
	Fn9878(m, b+2848, b+240, b+224)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = mS
cr:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = m5
	Fn9870(m, b+3024, b+208, b+192, b+176)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ne
	Fn9873(m, b+2848, b+160, b+144, b+128)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto u
aP:
	if dL == 0 {
		goto i
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lR
	gZ = Fn10003(m, b+672)
	a = m.M
	if gZ != 0 {
		goto u
	}
	goto i
al:
	lU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lX
	Fn9878(m, b+2848, b+640, b+624)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dN
	Fn10157(m, b+2848, b+608, 97528, 3625872)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dP
	g3 = Fn10129(m, b+592, 102208, 10)
	a = m.M
	if g3 != 0 {
		goto l
	}
	lY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l7
	Fn10155(m, b+2848, b+576, 245448, 3625944, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dR
	g5 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	cl = c + g5
	oe = *(*float64)(unsafe.Add(a, uint32(cl)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = oe
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(cl)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dT
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l8
	Fn10157(m, b+2848, b+560, 235184, 3626016)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dU
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = me
	Fn9878(m, b+2928, b+544, b+528)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mg
	Fn10157(m, b+2848, b+512, 3152, 3626088)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dW
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = mh
	of = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	Fn9120(m, b+2848, 2)
	a = m.M
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mj
	og = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	Y = c + base.I32_trunc_sat_f64_u(og)
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(dW)
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = of
	g9 = 1
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(g9)
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	if cm != 0 {
		goto cs
	}
	ha = Fn10115(m, 309888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(ha)
	dX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dX
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mm
	Fn9394(m, b+2848, b+496, 2225112, b+480)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
ct:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mq = *(*int64)(unsafe.Add(a, uint32(l2)))
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mp
	mt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mw
	Fn9933(m, b+2576, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = my
	Fn10015(m, b+384)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	if dM == 0 {
		goto l
	}
	lS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lT
	g0 = Fn10003(m, b+656)
	a = m.M
	if g0 == 0 {
		goto l
	}
	goto al
cs:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(cm)
	goto ct
cm:
	cr = 0
	oj = *(*float64)(unsafe.Add(a, uint32(l2)))
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mT == 7 {
		goto cu
	}
	ab = cr
cv:
	if ab == 0 {
		ac = cr
		goto cw
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = hl
cw:
	if ac == 0 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[115])))
	if int32(uint32(aE)>>16) != ac {
		goto an
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	cs = c + hm
	ct = aE & 65535
	cu = ct << 3
	mU = int64(*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = mU
	ok = *(*float64)(unsafe.Add(a, uint32(cs+cu+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = ok
cx:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d2
	mX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = m0
	Fn9878(m, b+2848, b+288, b+272)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = m2
	goto cr
cn:
	Z = base.I32_trunc_sat_f64_u(oh)
	goto co
am:
	mL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mM
	Fn9162(m, b+2848, b+256, 245720, 3626232)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto cq
cu:
	ab = base.I32_trunc_sat_f64_u(oj)
	goto cv
an:
	mV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mW
	Fn9162(m, b+2848, b+304, 245696, 3626304)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto cx
v:
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ni
	cv = 0
	ol = *(*float64)(unsafe.Add(a, uint32(l2)))
	nj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nj == 7 {
		goto cy
	}
	ad = cv
cz:
	if ad == 0 {
		ae = cv
		goto cA
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad)+6)))
	ae = hs
cA:
	if ae == 0 {
		goto ao
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[116])))
	if int32(uint32(aF)>>16) != ae {
		goto ao
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c+ad)+12))
	cw = c + ht
	cx = aF & 65535
	cy = cx << 3
	nk = int64(*(*uint8)(unsafe.Add(a, uint32(cw+cx+cy&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = nk
	om = *(*float64)(unsafe.Add(a, uint32(cw+cy+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = om
cB:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d5
	nn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nq
	Fn9878(m, b+2848, b+80, b+64)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d8
	if e != 0 {
		goto cC
	}
	eZ = float64(4098)
cD:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = eZ
	d9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d9
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b))) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nt
	Fn9876(m, b+2848, b+48, b+32, b+16, b)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto j
aQ:
	if d4 == 0 {
		goto j
	}
	nf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ng
	hr = Fn10003(m, b+112)
	a = m.M
	if hr == 0 {
		goto j
	}
	goto v
cy:
	ad = base.I32_trunc_sat_f64_u(ol)
	goto cz
ao:
	nl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nm
	Fn9162(m, b+2848, b+96, 270080, 3626376)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto cB
cC:
	eZ = float64(4096)
	goto cD
}
