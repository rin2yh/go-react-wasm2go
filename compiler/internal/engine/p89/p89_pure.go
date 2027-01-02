package p89

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p88"
	"unsafe"
)

func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, f, i, d, al, g, e, h, am, an, ao, ap, aq int32
	var ar, as, t, l, at, u, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var v, j, cY, w, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, x, k int32
	var dF, y, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, z, ed, ee, ef, eg, eh, A, ei, ej, ek, el, em, en int32
	var B, eo, ep, eq, C, er, es, et, eu, ev, ew, ex, D, E, ey, F int32
	var G, ez, H, I, eA, J, K, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var c, fI, fJ, L, fK, fL, fM, N, O, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv int64
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, P, Q, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, R, jy, jz, jA, S, T, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int64
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, U, kG, kH, kI, V int64
	var W, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX int64
	var kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld int64
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int64
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ int64
	var l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj int64
	var mk, ml, mm, mn, mo, mp, mq, mr, X, n, ms, Y, o, mt, Z, aa int64
	var p, mu, ab, ac, q, mv, ad, ae, mw, mx, r, my, mz, mA, s, mB int64
	var af int64
	var mC, mD, ag, mE, mF, ah, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP float64
	var mQ, mR, mS, mT float64
	ai = m.G0
	b = ai - 5696
	m.G0 = b
	if 33030144 <= uint32(b+3648) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aj-(b+3648)) < 131073 {
		goto b
	}
	Fn8678(m, b+3648)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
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
	f = Fn10114(m, l1, 13)
	a = m.M
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	al = Fn10113(m, d+3234, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + g
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(al)
	Fn10056(m, f)
	a = m.M
	am = Fn10113(m, d+3236, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(am)
	Fn10056(m, f)
	a = m.M
	an = Fn10113(m, d+3248, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(an)
	Fn10056(m, f)
	a = m.M
	ao = Fn10113(m, d+3252, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = base.F64_convert_i32_u(ao)
	Fn10056(m, f)
	a = m.M
	ap = Fn10113(m, d+3229, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = base.F64_convert_i32_u(ap)
	Fn10056(m, f)
	a = m.M
	aq = Fn10113(m, d+3235, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+192)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+184)) = base.F64_convert_i32_u(aq)
	Fn10056(m, f)
	a = m.M
	ar = Fn10113(m, d+3237, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+160)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+152)) = base.F64_convert_i32_u(ar)
	Fn10056(m, f)
	a = m.M
	as = Fn10113(m, d+3262, i)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+208)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+200)) = base.F64_convert_i32_u(as)
	Fn10056(m, f)
	a = m.M
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fJ
	t = 2
	Fn9120(m, b+3616, t)
	a = m.M
	mC = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	l = g + base.I32_trunc_sat_f64_u(mC)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(at)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	if u != 0 {
		goto d
	}
	au = Fn10115(m, 448040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(au)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = L
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fM
	Fn9394(m, b+2624, b+2464, 2263416, b+2448)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = N
	O = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = O
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = N
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fQ
	Fn9304(m, b+2624, b+2432, b+2416, b+2400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	if ax == 6 {
		goto f
	}
	ay = Fn10113(m, d+3200, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(ay)
f:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto g
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fU
	Fn9166(m, b+3632, b+2384, 97592, b+2368, 3918048, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if aB == 6 {
		goto h
	}
	aC = Fn10113(m, d+3201, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(aC)
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD == 0 {
		goto i
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fY
	Fn9166(m, b+2624, b+2352, 97792, b+2336, 3918408, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = f0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if aF == 6 {
		goto j
	}
	aG = Fn10113(m, d+3203, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(aG)
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH == 0 {
		goto k
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f4
	Fn9166(m, b+2624, b+2320, 98736, b+2304, 3918624, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = f6
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if aJ == 6 {
		goto l
	}
	aK = Fn10113(m, d+3202, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(aK)
l:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL == 0 {
		goto m
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ga
	Fn9166(m, b+2624, b+2288, 98800, b+2272, 3918768, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gc
	aN = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if aN == 6 {
		goto n
	}
	aO = Fn10113(m, d+3205, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(aO)
n:
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP == 0 {
		goto o
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gg
	Fn9166(m, b+2624, b+2256, 100104, b+2240, 3921072, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gi
	aR = *(*int32)(unsafe.Add(a, uint32(b)+3528))
	if aR == 6 {
		goto p
	}
	aS = Fn10113(m, d+3216, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(aS)
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT == 0 {
		goto q
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gm
	Fn9166(m, b+2624, b+2224, 100216, b+2208, 3921432, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gp
	aV = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if aV == 6 {
		goto r
	}
	aW = Fn10113(m, d+3215, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(aW)
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX == 0 {
		goto s
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gt
	Fn9166(m, b+2624, b+2192, 99880, b+2176, 3923376, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gv
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+3496))
	if aZ == 6 {
		goto t
	}
	a0 = Fn10113(m, d+3206, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(a0)
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto u
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gz
	Fn9166(m, b+2624, b+2160, 100120, b+2144, 3924528, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gB
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+3480))
	if a3 == 6 {
		goto v
	}
	a4 = Fn10113(m, d+3209, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(a4)
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 == 0 {
		goto w
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gF
	Fn9166(m, b+2624, b+2128, 99728, b+2112, 3925032, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gH
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+3464))
	if a7 == 6 {
		goto x
	}
	a8 = Fn10113(m, d+3210, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(a8)
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 == 0 {
		goto y
	}
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gL
	Fn9166(m, b+2624, b+2096, 100192, b+2080, 3925752, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gN
	bb = *(*int32)(unsafe.Add(a, uint32(b)+3448))
	if bb == 6 {
		goto z
	}
	bc = Fn10113(m, d+3211, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(bc)
z:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd == 0 {
		goto A
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gR
	Fn9166(m, b+2624, b+2064, 99800, b+2048, 3926400, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gT
	bf = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if bf == 6 {
		goto B
	}
	bg = Fn10113(m, d+3213, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(bg)
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh == 0 {
		goto C
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gX
	Fn9166(m, b+2624, b+2032, 100032, b+2016, 3928128, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gZ
	bj = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	if bj == 6 {
		goto D
	}
	bk = Fn10113(m, d+3212, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(bk)
D:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl == 0 {
		goto E
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g3
	Fn9166(m, b+2624, b+2000, 99752, b+1984, 3929280, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = g5
	bn = *(*int32)(unsafe.Add(a, uint32(b)+3400))
	if bn == 6 {
		goto F
	}
	bo = Fn10113(m, d+3214, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(bo)
F:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp == 0 {
		goto G
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g9
	Fn9166(m, b+2624, b+1968, 100144, b+1952, 3930072, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hb
	br = *(*int32)(unsafe.Add(a, uint32(b)+3384))
	if br == 6 {
		goto H
	}
	bs = Fn10113(m, d+3208, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(bs)
H:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt == 0 {
		goto I
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hf
	Fn9166(m, b+2624, b+1936, 100624, b+1920, 3930576, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hh
	bv = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	if bv == 6 {
		goto J
	}
	bw = Fn10113(m, d+3241, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(bw)
J:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx == 0 {
		goto K
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hl
	Fn9166(m, b+2624, b+1904, 100904, b+1888, 3930720, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hn
	bz = *(*int32)(unsafe.Add(a, uint32(b)+3352))
	if bz == 6 {
		goto L
	}
	bA = Fn10113(m, d+3220, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(bA)
L:
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB == 0 {
		goto M
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hr
	Fn9166(m, b+2624, b+1872, 100944, b+1856, 3932016, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ht
	bD = *(*int32)(unsafe.Add(a, uint32(b)+3336))
	if bD == 6 {
		goto N
	}
	bE = Fn10113(m, d+3226, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(bE)
N:
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF == 0 {
		goto O
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hx
	Fn9166(m, b+2624, b+1840, 101088, b+1824, 3932664, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hz
	bH = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if bH == 6 {
		goto P
	}
	bI = Fn10113(m, d+3217, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(bI)
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ == 0 {
		goto Q
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hD
	Fn9166(m, b+2624, b+1808, 100168, b+1792, 3933168, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hF
	bL = *(*int32)(unsafe.Add(a, uint32(b)+3304))
	if bL == 6 {
		goto R
	}
	bM = Fn10113(m, d+3224, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(bM)
R:
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bN == 0 {
		goto S
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hJ
	Fn9166(m, b+2624, b+1776, 101168, b+1760, 3933456, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hL
	bP = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if bP == 6 {
		goto T
	}
	bQ = Fn10113(m, d+3221, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(bQ)
T:
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR == 0 {
		goto U
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hP
	Fn9166(m, b+2624, b+1744, 100968, b+1728, 3933600, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hR
	bT = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if bT == 6 {
		goto V
	}
	bU = Fn10113(m, d+3227, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(bU)
V:
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bV == 0 {
		goto W
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hV
	Fn9166(m, b+2624, b+1712, 101208, b+1696, 3933672, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hX
	bX = *(*int32)(unsafe.Add(a, uint32(b)+3256))
	if bX == 6 {
		goto X
	}
	bY = Fn10113(m, d+3222, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(bY)
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bZ == 0 {
		goto Y
	}
	hY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h1
	Fn9166(m, b+2624, b+1680, 100992, b+1664, 3933816, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = h3
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+3240))
	if b1 == 6 {
		goto Z
	}
	b2 = Fn10113(m, d+3228, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(b2)
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 == 0 {
		goto aa
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h7
	Fn9166(m, b+2624, b+1648, 101232, b+1632, 3933888, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = h9
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if b5 == 6 {
		goto ab
	}
	b6 = Fn10113(m, d+3223, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(b6)
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b7 == 0 {
		goto ac
	}
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = id
	Fn9166(m, b+2624, b+1616, 101016, b+1600, 3933960, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ig
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+3208))
	if b9 == 6 {
		goto ad
	}
	ca = Fn10113(m, d+3230, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(ca)
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb == 0 {
		goto ae
	}
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ik
	Fn9166(m, b+2624, b+1584, 101408, b+1568, 3934104, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = im
	cd = *(*int32)(unsafe.Add(a, uint32(b)+3192))
	if cd == 6 {
		goto af
	}
	ce = Fn10113(m, d+3231, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(ce)
af:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf == 0 {
		goto ag
	}
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iq
	Fn9166(m, b+2624, b+1552, 103344, b+1536, 3936480, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = is
	ch = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if ch == 6 {
		goto ah
	}
	ci = Fn10113(m, d+3232, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(ci)
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj == 0 {
		goto ai
	}
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iw
	Fn9166(m, b+2624, b+1520, 102784, b+1504, 3937200, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iy
	cl = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if cl == 6 {
		goto aj
	}
	cm = Fn10113(m, d+3267, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(cm)
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 0 {
		goto ak
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iC
	Fn9166(m, b+2624, b+1488, 102856, b+1472, 3937704, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iE
	cp = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if cp == 6 {
		goto al
	}
	cq = Fn10113(m, d+3207, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(cq)
al:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cr == 0 {
		goto am
	}
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iI
	Fn9166(m, b+2624, b+1456, 102808, b+1440, 3937920, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iK
	iL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iL
	mD = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = mD
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct == 0 {
		goto an
	}
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iP
	Fn9166(m, b+2624, b+1424, 99824, b+1408, 3937992, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Q
	cv = *(*int32)(unsafe.Add(a, uint32(b)+3128))
	if cv == 6 {
		goto ao
	}
	cw = Fn10113(m, d+3233, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(cw)
ao:
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cx == 0 {
		goto ap
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iT
	Fn9166(m, b+3104, b+1392, 103048, b+1376, 3938352, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+3624))
	if cz == 0 {
		goto aq
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iX
	Fn9166(m, b+3088, b+1360, 99152, b+1344, 3938424, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if cB == 0 {
		goto ar
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i1
	Fn9166(m, b+2624, b+1328, 102952, b+1312, 3938496, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+3080))
	if cD == 6 {
		goto as
	}
	cE = Fn10113(m, d+3238, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(cE)
as:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cF == 0 {
		goto at
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i5
	Fn9166(m, b+2624, b+1296, 103472, b+1280, 3939288, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = i7
	cH = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if cH == 6 {
		goto au
	}
	cI = Fn10113(m, d+3239, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(cI)
au:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cJ == 0 {
		goto av
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jb
	Fn9166(m, b+2624, b+1264, 103536, b+1248, 3939720, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jd
	cL = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if cL == 6 {
		goto aw
	}
	cM = Fn10113(m, d+3240, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(cM)
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cN == 0 {
		goto ax
	}
	je = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jh
	Fn9166(m, b+2624, b+1232, 102880, b+1216, 3939864, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jj
	cP = *(*int32)(unsafe.Add(a, uint32(b)+3032))
	if cP == 6 {
		goto ay
	}
	cQ = Fn10113(m, d+3204, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(cQ)
ay:
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cR == 0 {
		goto az
	}
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jn
	Fn9166(m, b+2624, b+1200, 102984, b+1184, 3940008, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jp
	cT = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if cT == 6 {
		goto aA
	}
	cU = Fn10113(m, d+3242, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(cU)
aA:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV == 0 {
		goto aB
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jt
	Fn9166(m, b+2624, b+1168, 103376, b+1152, 3940296, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jv
	cX = Fn10113(m, d+3198, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 6
	ag = base.F64_convert_i32_u(cX)
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = ag
	v = 2
	Fn9120(m, b+2624, v)
	a = m.M
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jx
	mE = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	j = g + base.I32_trunc_sat_f64_u(mE)
	cY = 1538
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(cY)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	if w != 0 {
		goto aC
	}
	cZ = Fn10115(m, 448064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(cZ)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jA
	Fn9394(m, b+2624, b+1136, 2263488, b+1120)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
aD:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = S
	T = 4681833760767868928
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = T
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jE
	Fn9304(m, b+2624, b+1104, b+1088, b+1072)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if c2 == 6 {
		goto aE
	}
	c3 = Fn10113(m, d+3243, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(c3)
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 0 {
		goto aF
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jI
	Fn9166(m, b+2624, b+1056, 103096, b+1040, 3940512, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jK
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if c6 == 6 {
		goto aG
	}
	c7 = Fn10113(m, d+3253, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(c7)
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c8 == 0 {
		goto aH
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jO
	Fn9166(m, b+2624, b+1024, 103120, b+1008, 3942168, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jQ
	da = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if da == 6 {
		goto aI
	}
	db = Fn10113(m, d+3256, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(db)
aI:
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dc == 0 {
		goto aJ
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jU
	Fn9166(m, b+2624, b+992, 103440, b+976, 3942600, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jW
	de = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if de == 6 {
		goto aK
	}
	df = Fn10113(m, d+3257, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(df)
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dg == 0 {
		goto aL
	}
	jX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j0
	Fn9166(m, b+2624, b+960, 102832, b+944, 3944040, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = j2
	di = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if di == 6 {
		goto aM
	}
	dj = Fn10113(m, d+3255, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(dj)
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dk == 0 {
		goto aN
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j6
	Fn9166(m, b+2624, b+928, 103408, b+912, 3945264, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = j8
	dm = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if dm == 6 {
		goto aO
	}
	dn = Fn10113(m, d+3258, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(dn)
aO:
	do = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if do == 0 {
		goto aP
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kc
	Fn9166(m, b+2624, b+896, 103600, b+880, 3946848, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ke
	dq = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if dq == 6 {
		goto aQ
	}
	dr = Fn10113(m, d+3259, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(dr)
aQ:
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ds == 0 {
		goto aR
	}
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ki
	Fn9166(m, b+2624, b+864, 103216, b+848, 3947136, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kk
	kl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kl
	mF = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = mF
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if du == 0 {
		goto aS
	}
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kp
	Fn9166(m, b+2624, b+832, 100248, b+816, 3947208, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kr
	dw = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if dw == 6 {
		goto aT
	}
	dx = Fn10113(m, d+3268, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(dx)
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dy == 0 {
		goto aU
	}
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kv
	Fn9166(m, b+2624, b+800, 103016, b+784, 3947856, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kx
	dA = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if dA == 6 {
		goto aV
	}
	dB = Fn10113(m, d+3260, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(dB)
aV:
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dC == 0 {
		goto aW
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kB
	Fn9166(m, b+2624, b+768, 103504, b+752, 3948288, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kD
	dE = Fn10113(m, d+3199, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 6
	ah = base.F64_convert_i32_u(dE)
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = ah
	x = 2
	Fn9120(m, b+2624, x)
	a = m.M
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kF
	mG = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	k = g + base.I32_trunc_sat_f64_u(mG)
	dF = 1538
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(dF)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	if y != 0 {
		goto aX
	}
	dG = Fn10115(m, 448096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(dG)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kI
	Fn9394(m, b+2624, b+736, 2263560, b+720)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
aY:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = V
	W = 4681835959791124480
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = W
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kM
	Fn9304(m, b+2624, b+704, b+688, b+672)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if dJ == 6 {
		goto aZ
	}
	dK = Fn10113(m, d+3244, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(dK)
aZ:
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dL == 0 {
		goto a0
	}
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kQ
	Fn9166(m, b+2624, b+656, 103144, b+640, 3948504, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kS
	dN = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	if dN == 6 {
		goto a1
	}
	dO = Fn10113(m, d+3261, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(dO)
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dP == 0 {
		goto a2
	}
	kT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kW
	Fn9166(m, b+2624, b+624, 103168, b+608, 3948648, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kY
	dR = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if dR == 6 {
		goto a3
	}
	dS = Fn10113(m, d+3245, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(dS)
a3:
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dT == 0 {
		goto a4
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k2
	Fn9166(m, b+2624, b+592, 103624, b+576, 3948792, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = k4
	dV = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if dV == 6 {
		goto a5
	}
	dW = Fn10113(m, d+3246, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(dW)
a5:
	dX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dX == 0 {
		goto a6
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k8
	Fn9166(m, b+2624, b+560, 102904, b+544, 3949152, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = la
	lb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lb
	mH = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = mH
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dZ == 0 {
		goto a7
	}
	lc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lf
	Fn9166(m, b+2624, b+528, 100264, b+512, 3949224, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = lh
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if d1 == 6 {
		goto a8
	}
	d2 = Fn10113(m, d+3249, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(d2)
a8:
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d3 == 0 {
		goto a9
	}
	li = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ll
	Fn9166(m, b+2624, b+496, 103672, b+480, 3949872, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ln
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if d5 == 6 {
		goto ba
	}
	d6 = Fn10113(m, d+3264, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(d6)
ba:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 0 {
		goto bb
	}
	lo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lr
	Fn9166(m, b+2624, b+464, 102184, b+448, 3950448, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lt
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if d9 == 6 {
		goto bc
	}
	ea = Fn10113(m, d+3251, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(ea)
bc:
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eb == 0 {
		goto bd
	}
	lu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lx
	Fn9166(m, b+2624, b+432, 103072, b+416, 3951384, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lz
	z = 0
	ed = Fn10113(m, d+3250, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ee == z {
		goto be
	}
	lA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lD
	Fn9166(m, b+2624, b+400, 103568, b+384, 3951744, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = lF
	eg = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if eg == 0 {
		goto bf
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lJ
	Fn9166(m, b+2624, b+368, 103248, b+352, 3951816, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lL
	A = 0
	ei = Fn10113(m, d+3247, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ej == A {
		goto bg
	}
	lM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lP
	Fn9166(m, b+2624, b+336, 103192, b+320, 3952176, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lR
	el = Fn10113(m, d+3263, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(el)
	em = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if em == 0 {
		goto bh
	}
	lS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lV
	Fn9166(m, b+2624, b+304, 102928, b+288, 3952608, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lX
	B = 0
	eo = Fn10113(m, d+3265, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(eo)
	ep = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ep == B {
		goto bi
	}
	lY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l5
	Fn9166(m, b+2624, b+272, 103696, b+256, 3952896, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = l7
	C = 0
	er = Fn10113(m, d+3266, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(er)
	es = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if es == C {
		goto bj
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mb
	Fn9166(m, b+2624, b+240, 103648, b+224, 3953040, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = md
	me = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = me
	mI = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = mI
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eu == 0 {
		goto bk
	}
	mf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mi
	Fn9166(m, b+2624, b+208, 448128, b+192, 3953112, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mk
	ml = int64(*(*uint8)(unsafe.Add(a, uint32(e)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ml
	mJ = *(*float64)(unsafe.Add(a, uint32(e)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = mJ
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ew == 0 {
		goto bl
	}
	mm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mp
	Fn9166(m, b+2624, b+176, 448152, b+160, 3953184, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(D)
	E = g + D
	X = int64(*(*uint8)(unsafe.Add(a, uint32(E)+576)))
	mK = *(*float64)(unsafe.Add(a, uint32(E)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = mK
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn9881(m, b+2656, b+144, b+128)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(F)
	G = g + F
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(G)+2128)))
	mL = *(*float64)(unsafe.Add(a, uint32(G)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Y
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mt
	Fn9881(m, b+2624, b+112, b+96)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	mM = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(e)+128)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(e)+120)) = mM
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto bm
	}
	Fn10056(m, f)
	a = m.M
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(H)
	I = g + H
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2000)))
	mN = *(*float64)(unsafe.Add(a, uint32(I)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aa
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mu
	Fn9881(m, b+2624, b+80, b+64)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	mO = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(e)+176)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(e)+168)) = mO
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto bn
	}
	Fn10056(m, f)
	a = m.M
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(J)
	K = g + J
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2144)))
	mP = *(*float64)(unsafe.Add(a, uint32(K)+2136))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = mP
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ac
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mv
	Fn9881(m, b+2624, b+48, b+32)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = mQ
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto bo
	}
	Fn10056(m, f)
	a = m.M
bo:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if ae == 0 {
		goto c
	}
	if ae != 7 {
		goto bp
	}
	mR = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.I32_trunc_sat_f64_u(mR) == 0 {
		goto c
	}
bp:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mx
	Fn10157(m, b+2624, b+16, 100392, 3953256)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = r
	my = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = my
	mS = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = mS
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto bq
	}
	Fn10056(m, f)
	a = m.M
bq:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mA
	Fn10157(m, b+2624, b, 107328, 3953328)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = s
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mB
	mT = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(e)+136)) = mT
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto br
	}
	Fn10056(m, f)
	a = m.M
br:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 5696
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn10017(m, 42, 96824)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn10017(m, 42, 96824)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn10017(m, 42, 96824)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn10017(m, 42, 96824)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn10017(m, 42, 96824)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn10017(m, 42, 96824)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn10017(m, 42, 96824)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn10017(m, 42, 96824)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10017(m, 42, 96824)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn10017(m, 42, 96824)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn10017(m, 42, 96824)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn10017(m, 42, 96824)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn10017(m, 42, 96824)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn10017(m, 42, 96824)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn10017(m, 42, 96824)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn10017(m, 42, 96824)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 96824)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn10017(m, 42, 96824)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn10017(m, 42, 96824)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn10017(m, 42, 96824)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn10017(m, 42, 96824)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 96824)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(w)
	goto aD
aX:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(y)
	goto aY
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dk, b, dl, dm, aE, e, aF, dn, d, do, dp, ao, aG, ap, y, f int32
	var aH, dq, dr, aI, ds, aq, dt, du, dv, aJ, dw, dx, h, dy, dz, dA int32
	var dB, dC, dD, dE, B, C, aK, dF, dG, dH, dI, dJ, dK, dL, dM, D int32
	var E, aL, dN, dO, dP, dQ, dR, dS, dT, aM, ar, j, aN, dU, dV, aO int32
	var dW, as, dX, dY, dZ, aP, d0, d1, d2, l, d3, d4, aQ, F, aR, z int32
	var at, aS, d5, d6, aT, d7, aU, aV, aW, q, aX, au, d8, d9, ea, aY int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, G, H, aZ, ek, el, em, a0 int32
	var a1, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, I, J, a2, ey int32
	var ez, eA, eB, eC, av, eD, eE, eF, eG, eH, eI, eJ, aw, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, K, L, a3, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, N, O, a4, e9, fa, fb, fc int32
	var a5, a6, fd, fe, ff, fg, fh, fi, fj, fk, P, Q, a7, fl, a8, ax int32
	var fm, fn, fo, a9, fp, fq, fr, fs int32
	var c, ba, bb, ft, fu, fv, fw, r, fx, fy, fz, fA, s, bc, bd, fB int64
	var fC, be, bf, fD, bg, fE, R, S, T, bh, fF, bi, fG, fH, U, bj int64
	var fI, fJ, fK, bk, fL, fM, bl, bm, bn, bo, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, bp, fV, fW, fX, fY, fZ, bq, V, f0, f1, f2, br, f3, f4 int64
	var bs, bt, bu, bv, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, bw, gj, gk, gl, gm, gn, bx, W, gp, gq, gr, by, gs, gt int64
	var gu, gv, bz, bA, gw, gx, ay, bB, bC, bD, gy, gz, gA, gB, t, gC int64
	var gD, gE, gF, u, bE, bF, gG, gH, gI, gJ, gK, bG, bH, gL, bI, gM int64
	var X, Y, bJ, Z, gN, gO, gP, gQ, gR, gS, bK, v, bL, bM, gT, bN int64
	var gU, az, gV, gW, aa, gX, w, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, bO, bP, he, bQ, hf, hg, hh, ab, hi int64
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int64
	var hz, bR, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, aA, hR, hS, hT, hU, hV, bS, bT, hW, hX, hY, hZ, h0 int64
	var bU, bV, h1, h2, ac, bW, bX, h3, h4, h5, h6, h7, h8, bY, bZ, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, b0, b1, ad, b2 int64
	var b3, in, io, ip, iq, ir, is, it, iu, b4, iv, iw, ix, iy, iz, b5 int64
	var ae, iA, iB, iC, b6, iD, iE, iF, iG, aB, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, iP, n, iQ, iR, iS, iT, b7, af, iU, iV, iW, iX, iY, iZ int64
	var i0, aC, i1, i2, i3, i4, i5, b8, b9, i6, i7, o, i8, i9, ja, jb int64
	var jc, jd, ca, ag, je, jf, jg, cb, jh, ji, cc, jj, jk, jl, jm, cd int64
	var ce, cf, cg, jn, jo, jp, ch, ci, ah, jq, jr, js, jt, ju, jv, cj int64
	var ck, jw, jx, jy, jz, jA, jB, jC, jD, jE, ai, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, cl, jR, jS, jT, jU, jV, cm, aj, jW int64
	var jX, jY, cn, jZ, j0, j1, j2, j3, j4, j5, j6, p, j7, j8, j9, ka int64
	var co, kb, kc, cp, cq, cr, cs, ct, cu, kd, ke, kf, kg, kh, ki, kj int64
	var kk, cv, kl, km, kn, ko, kp, cw, ak, kq, kr, ks, cx, kt, ku, kv int64
	var kw, kx, ky, cy, cz, kz, kA, kB, kC, kD, kE, kF, kG, kH, cA, cB int64
	var kI, kJ, cC, al, kK, kL, kM, kN, kO, kP, kQ, kR, kS, cD, am, kT int64
	var kU, kV, kW, kX, cE, kY, kZ, k0, k1, k2, cF, x, cG, cH, k3, cI int64
	var k4, k5, k6, k7, k8, k9, la, lb, lc, cJ, an, ld, le, lf, lg, lh int64
	var li, lj, lk, ll int64
	var lm, g, i, ln, cK, cL, lo, cM, cN, k, lp, cO, cP, lq, lr, cQ float64
	var cR, ls, lt, cS, cT, lu, lv, cU, cV, lw, lx, cW, ly, cX, A, lz float64
	var lA, lB, cY, cZ, c0, lC, lD, lE, lF, c1, c2, c3, c4, lG, c5, c6 float64
	var lH, c7, c8, c9, da, lI, lJ, lK, lL, db, dc, dd, de, lM, lN, df float64
	var dg, dh, di, aD, lO, dj, lP, lQ, lR, lS, lT float64
	dk = m.G0
	b = dk - 6496
	m.G0 = b
	if 33030144 <= uint32(b+4448) {
		goto z
	}
	dl = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(dl-(b+4448)) < 131073 {
		goto z
	}
	Fn8678(m, b+4448)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
z:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	aE = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = Fn10106(m, aE, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+aF))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ba
	lm = *(*float64)(unsafe.Add(a, uint32(l5)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if bb == ba {
		goto V
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fu
	Fn9115(m, b+4416, b+3040)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fw
	Fn10116(m, b+3024)
	a = m.M
V:
	d = e + l2
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = dp + 3539
	aG = base.I32_trunc_sat_f64_u(lm)
	ap = e + aG
	y = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	g = base.F64_convert_i32_u(l2)
	i = float64(1)
	f = do
c:
	if bb != 72 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aH <= f {
		goto g
	}
	if uint32(aH) <= uint32(f) {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(dq) <= uint32(f) {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+dr+f<<3)))
	if r == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = r
i:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bf
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fD
	if base.I32_wrap_i64(bf) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(aG)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bg
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fE
	Fn9424(m, b+4352, b+2976, f)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
Y:
	h = f + 1
j:
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	lo = *(*float64)(unsafe.Add(a, uint32(d)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = R
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = T
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bh
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = S
	Fn9870(m, b+3824, b+2960, b+2944, b+2928)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if 1 < uint64(bi+-1) {
		goto Z
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto k
	}
	k = i
A:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	lp = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lp
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = U
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = U
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fK
	Fn9870(m, b+3792, b+2896, b+2880, b+2864)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	if 1 < uint64(bk+-1) {
		goto aa
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = g
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+480)))
	lr = *(*float64)(unsafe.Add(a, uint32(d)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lr
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = V
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = f2
	Fn9870(m, b+3728, b+2704, b+2688, b+2672)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	if 1 < uint64(br+-1) {
		goto ab
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+496)))
	lt = *(*float64)(unsafe.Add(a, uint32(d)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lt
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = W
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gr
	Fn9870(m, b+3664, b+2480, b+2464, b+2448)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(by+-1) {
		goto ac
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+528)))
	lF = *(*float64)(unsafe.Add(a, uint32(d)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = lF
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ae
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iC
	Fn9870(m, b+3440, b+1488, b+1472, b+1456)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(b6+-1) {
		goto ad
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+576)))
	lL = *(*float64)(unsafe.Add(a, uint32(d)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = lL
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aj
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jY
	Fn9870(m, b+3264, b+736, b+720, b+704)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(cn+-1) {
		goto ae
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) == 1 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	lN = *(*float64)(unsafe.Add(a, uint32(d)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lN
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ks
	Fn9870(m, b+3168, b+432, b+416, b+400)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(cx+-1) {
		goto af
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) != 1 {
		goto b
	}
ag:
	kv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ky
	Fn9879(m, b+3136, b+368, b+352)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if cy != 1 {
		goto ah
	}
	a5 = base.F64_eq(dh, float64(0))
ai:
	if a5 != 0 {
		goto aj
	}
	di = k
ak:
	i = di
	f = h
	goto c
a:
	return
L:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if kz != 0 {
		goto al
	}
	lO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.I32_trunc_sat_f64_u(lO) == 0 {
		goto am
	}
al:
	Fn10117(m)
	a = m.M
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kB
	Fn9116(m, b+3872, b+336)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
am:
	if a6 == 0 {
		goto an
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fe == 0 {
		goto ao
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kF
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 6496
	return
g:
	a6 = 0
	aD = i
	goto L
ap:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cz
	a6 = 1
	aD = k
	goto L
h:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = be
	goto i
W:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fy
	Fn9207(m, b+3872, b+3008)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fA
	ln = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	aq = e + base.I32_trunc_sat_f64_u(ln)
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(dt) < 3 {
		goto l
	}
	du = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(du) <= 2 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+dv)+16))
	if s == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(s) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = s
m:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if 1 < uint64(bd+-1) {
		goto ar
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto g
	}
	h = f
	goto j
X:
	if r&4398046511104 != 0 {
		aI = b + 3872
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto i
l:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = bc
	goto m
aq:
	if s&4398046511104 != 0 {
		aJ = b + 3840
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto m
ar:
	if bd == 0 {
		h = f
		goto j
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fC
	dw = Fn10003(m, b+2992)
	a = m.M
	if dw != 0 {
		goto g
	}
	h = f
	goto j
k:
	k = float64(0)
	goto A
Z:
	if bi == 0 {
		goto k
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fH
	dz = Fn10003(m, b+2912)
	a = m.M
	if dz != 0 {
		k = i
		goto A
	}
	goto k
B:
	lq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	dC = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(lq))+12))
	if dC == 0 {
		goto as
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bm
	bn = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bo
	Fn9303(m, b+4272, b+2832, b+2816, -378767545)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = fS
	Fn9870(m, b+4304, b+2800, b+2784, b+2768)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	i = k
	f = h
	goto c
aa:
	if bk == 0 {
		goto C
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fM
	dB = Fn10003(m, b+2848)
	a = m.M
	if dB == 0 {
		goto C
	}
	goto B
as:
	B = Fn10049(m, y, 72)
	a = m.M
	C = e + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aK
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fU
	Fn10109(m, B, aK, b+2752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(B)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bp
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fX
	Fn9301(m, b+3872, b+2736, b+2720)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fZ
	i = k
	f = h
	goto c
D:
	ls = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	dI = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ls))+12))
	if dI == 0 {
		goto at
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bt
	bu = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bu
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bv
	Fn9303(m, b+4240, b+2640, b+2624, -378767545)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f6
	Fn10157(m, b+4224, b+2608, 133880, 4082496)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gc
	Fn9870(m, b+3872, b+2592, b+2576, b+2560)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ge
	i = k
	f = h
	goto c
ab:
	if br == 0 {
		goto E
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f4
	dH = Fn10003(m, b+2656)
	a = m.M
	if dH == 0 {
		goto E
	}
	goto D
at:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gg
	Fn10157(m, b+4256, b+2544, 133880, 4082568)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	D = Fn10049(m, y, 72)
	a = m.M
	E = e + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gi
	Fn10109(m, D, aL, b+2528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(D)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bw
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gl
	Fn9301(m, b+3872, b+2512, b+2496)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gn
	i = k
	f = h
	goto c
b:
	goto ap
F:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gv
	Fn10157(m, b+3872, b+2416, 139696, 4082640)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bz
	dR = Fn10129(m, b+2400, 123776, 3)
	a = m.M
	if dR == 0 {
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gx
	Fn10157(m, b+3872, b+2384, 143416, 4082712)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ay
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bB
	bD = ay & 4294967295
	if bD == 72 {
		goto au
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gz
	Fn9115(m, b+4208, b+2368)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gB
	Fn10116(m, b+2352)
	a = m.M
au:
	lu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	aM = base.I32_trunc_sat_f64_u(lu)
	ar = e + aM
	j = 0
e:
	if bD != 72 {
		goto av
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aN <= j {
		goto n
	}
	if uint32(aN) <= uint32(j) {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(dU) <= uint32(j) {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+dV+j<<3)))
	if t == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(t) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = t
p:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bH
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gL
	if base.I32_wrap_i64(bH) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(aM)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bI
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gM
	Fn9424(m, b+4160, b+2288, j)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
ax:
	l = j + 1
q:
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = g
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	lx = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = X
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bJ
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = X
	Fn9870(m, b+4128, b+2272, b+2256, b+2240)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gP
	Fn9551(m, b+3872, b+2224)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = gR
	cW = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	ly = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	aQ = base.I32_trunc_sat_f64_u(ly)
	F = e + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR < 1 {
		cY = cW
		goto ay
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	z = 0
	cX = cW
	at = e
	bK = gS
	aS = aR
az:
	if uint32(aS) <= uint32(z) {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(d5) <= uint32(z) {
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	v = *(*int64)(unsafe.Add(a, uint32(at+d6)))
	if v == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(v) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = v
s:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = bM
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gT
	if base.I32_wrap_i64(bM) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(aQ)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bN
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gU
	Fn9424(m, b+4096, b+2208, z)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
aB:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = az
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = gW
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = aa
	if aa == 0 {
		goto M
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	lz = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	aU = base.I32_trunc_sat_f64_u(lz)
	if aa != 7 {
		goto aC
	}
	if aU == 0 {
		goto M
	}
aC:
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = gX
	lA = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = lA
	aV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if aV != 72 {
		goto aD
	}
	if az != 1 {
		goto t
	}
	if base.F64_gt(A, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto N
	}
	q = base.I32_trunc_sat_f64_u(A)
aE:
	if 2147483646 < uint32(q) {
		goto O
	}
	if base.F64_ne(A, base.F64_convert_i32_u(q)) != 0 {
		goto O
	}
	lB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	aX = base.I32_trunc_sat_f64_u(lB)
	au = e + aX
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(d8) <= uint32(q) {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(d9) <= uint32(q) {
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)+4))
	w = *(*int64)(unsafe.Add(a, uint32(e+ea+q<<3)))
	if w == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(w) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = w
v:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bP
	he = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = he
	if base.I32_wrap_i64(bP) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(aX)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bQ
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hf
	Fn9424(m, b+4016, b+2096, q)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
aG:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = hh
w:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ab
	hi = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ab
	hk = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hl
	Fn9870(m, b+3872, b+2080, b+2064, b+2048)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = hn
	if base.I32_wrap_i64(aa) != 72 {
		goto aH
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e+aU)+12))
	if eh == 0 {
		goto aI
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hr
	Fn10157(m, b+3952, b+1968, 111680, 4082784)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hv = *(*int64)(unsafe.Add(a, uint32(l6)))
	hw = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hu
	Fn9870(m, b+3984, b+1952, b+1936, b+1920)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
aJ:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = hG
aK:
	a0 = z + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0 < a1 {
		z = a0
		cX = g
		at = at + 8
		bK = 37
		aS = a1
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 37
	cY = g
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = cY
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hQ
	Fn10157(m, b+3872, b+1856, 127168, 4082856)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aA
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hR
	if 1 < uint64(aA+-1) {
		goto aL
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) != 1 {
		j = l
		goto e
	}
aM:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = hV
	lC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	ep = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(lC))+12))
	if ep == 0 {
		goto aN
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bS
	Fn10157(m, b+4064, b+1824, 111680, 4082928)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = g
	hW = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = hX
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+400)))
	lD = *(*float64)(unsafe.Add(a, uint32(d)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = h0
	Fn10157(m, b+3872, b+1808, 111736, 4083000)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bU
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h2
	Fn10157(m, b+3968, b+1792, 127168, 4083072)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ac
	bW = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bX
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = h8
	Fn9933(m, b+3872, b+1776, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bZ
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bY
	Fn9870(m, b+3872, b+1696, b+1680, b+1664)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ie
	j = l
	goto e
ac:
	if by == 0 {
		goto G
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gt
	dP = Fn10003(m, b+2432)
	a = m.M
	if dP == 0 {
		goto G
	}
	goto F
o:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bG
	goto p
n:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if gI != 0 {
		goto aO
	}
	lw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if base.I32_trunc_sat_f64_u(lw) == 0 {
		i = float64(1)
		f = h
		goto c
	}
aO:
	Fn10117(m)
	a = m.M
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gK
	Fn9116(m, b+3872, b+2304)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	i = float64(1)
	f = h
	goto c
av:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gD
	Fn9207(m, b+3872, b+2336)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gF
	lv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	as = e + base.I32_trunc_sat_f64_u(lv)
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(dX) < 3 {
		goto x
	}
	dY = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(dY) <= 2 {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+dZ)+16))
	if u == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(u) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = u
y:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if 1 < uint64(bF+-1) {
		goto aQ
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) != 1 {
		l = j
		goto q
	}
	goto n
aw:
	if t&4398046511104 != 0 {
		aO = b + 3872
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
x:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bE
	goto y
aP:
	if u&4398046511104 != 0 {
		aP = b + 3616
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto y
aQ:
	if bF == 0 {
		l = j
		goto q
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gH
	d0 = Fn10003(m, b+2320)
	a = m.M
	if d0 == 0 {
		l = j
		goto q
	}
	goto n
r:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bL
	goto s
aA:
	if v&4398046511104 != 0 {
		aT = b + 3872
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto s
u:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bO
	goto v
M:
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bK
	Fn10017(m, 42, 97192)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hb
	Fn9878(m, b+3872, b+2160, b+2144)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = hd
	goto w
aD:
	if aV&-129 != 67 {
		goto t
	}
	if az != 1 {
		goto t
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g5
	Fn9060(m, b+3872, b+2192, b+2176)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = g7
	goto w
N:
	if base.F64_gt(A, float64(0)) != 0 {
		goto aR
	}
	aW = 0
aS:
	q = aW
	goto aE
aR:
	aW = -1
	goto aS
O:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g1
	Fn9878(m, b+4032, b+2128, b+2112)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto w
aF:
	if w&4398046511104 != 0 {
		aY = b + 3872
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto v
aH:
	hH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hI
	Fn10157(m, b+3888, b+2032, 111680, 6231912)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hM = *(*int64)(unsafe.Add(a, uint32(l6)))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hL
	Fn9870(m, b+4000, b+2016, b+2000, b+1984)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aK
aI:
	G = Fn10049(m, y, 72)
	a = m.M
	H = e + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	hy = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hz
	Fn10109(m, G, aZ, b+1904)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(G)
	hA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hB = *(*int64)(unsafe.Add(a, uint32(l6)))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hA
	Fn9301(m, b+3872, b+1888, b+1872)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = hE
	goto aJ
aL:
	if aA == 0 {
		j = l
		goto e
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hT
	eo = Fn10003(m, b+1840)
	a = m.M
	if eo == 0 {
		j = l
		goto e
	}
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = g
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(d)+400)))
	lE = *(*float64)(unsafe.Add(a, uint32(d)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = lE
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ig
	Fn10157(m, b+4048, b+1648, 111736, 4083144)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = im
	Fn10157(m, b+3872, b+1632, 127168, 4083216)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = b1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ad
	b2 = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = b2
	in = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b1
	Fn9933(m, b+3872, b+1616, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = is
	I = Fn10049(m, y, 72)
	a = m.M
	J = e + I
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I + 16
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	it = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iu
	Fn10109(m, I, a2, b+1536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(I)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b4
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ix
	Fn9301(m, b+3872, b+1520, b+1504)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = iz
	j = l
	goto e
H:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iG
	Fn10157(m, b+3872, b+1424, 127032, 4083288)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aB
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = iH
	if 1 < uint64(aB+-1) {
		goto aT
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto P
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	lG = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = b7
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = af
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iU
	Fn9881(m, b+3872, b+1280, b+1264)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = iW
aU:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i0
	Fn10157(m, b+3872, b+1248, 127056, 4083432)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i1
	if 1 < uint64(aC+-1) {
		goto aV
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	lH = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ca
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = je
	Fn9881(m, b+3872, b+1104, b+1088)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jg
aW:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if 1 < uint64(cb+-1) {
		goto aX
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto T
	}
	goto b
ad:
	if b6 == 0 {
		goto I
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iE
	eA = Fn10003(m, b+1440)
	a = m.M
	if eA == 0 {
		goto I
	}
	goto H
P:
	av = Fn10106(m, 0, 2)
	a = m.M
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iL
	Fn10157(m, b+4176, b+1392, 127032, 4083360)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iN
	Fn10112(m, av, 0, b+1376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+av))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(av)
	eE = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if eE == 6 {
		goto aY
	}
	eF = Fn10113(m, ao, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(eF)
aY:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iP
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = n
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n
	iS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iT
	Fn623(m, b+4192, b+1360, l2, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aU
aT:
	if aB == 0 {
		goto Q
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iJ
	eC = Fn10003(m, b+1408)
	a = m.M
	if eC == 0 {
		goto Q
	}
	goto P
R:
	aw = Fn10106(m, 0, 2)
	a = m.M
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i5
	Fn10157(m, b+3872, b+1216, 127056, 4083504)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b8
	Fn10112(m, aw, 0, b+1200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+aw))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(aw)
	eL = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if eL == 6 {
		goto aZ
	}
	eM = Fn10113(m, ao, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(eM)
aZ:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i7
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = o
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = o
	ja = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jb
	Fn623(m, b+3872, b+1184, l2, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jd
	goto aW
aV:
	if aC == 0 {
		goto S
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i3
	eJ = Fn10003(m, b+1232)
	a = m.M
	if eJ == 0 {
		goto S
	}
	goto R
T:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if 1 < uint64(cc+-1) {
		goto a0
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto b
	}
a1:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jm
	lI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	eR = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(lI))+12))
	if eR == 0 {
		goto a2
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cd
	Fn10157(m, b+3872, b+1040, 111680, 4083576)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cg
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = jn
	lJ = *(*float64)(unsafe.Add(a, uint32(d)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = lJ
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jp
	Fn10157(m, b+3872, b+1024, 97168, 4083648)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ci
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	jq = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ci
	js = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jv
	Fn9933(m, b+3872, b+1008, b+992, b+976, b+960, b+944)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ck
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cj
	Fn9870(m, b+3872, b+928, b+912, b+896)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jB
	i = k
	f = h
	goto c
aX:
	if cb == 0 {
		goto b
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ji
	eP = Fn10003(m, b+1072)
	a = m.M
	if eP == 0 {
		goto b
	}
	goto T
a0:
	if cc == 0 {
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jk
	eQ = Fn10003(m, b+1056)
	a = m.M
	if eQ == 0 {
		goto b
	}
	goto a1
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = jC
	lK = *(*float64)(unsafe.Add(a, uint32(d)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lK
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jE
	Fn10157(m, b+4112, b+880, 97168, 4083720)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jM
	Fn9933(m, b+3872, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jO
	K = Fn10049(m, y, 72)
	a = m.M
	L = e + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jQ
	Fn10109(m, K, a3, b+784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(K)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cl
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jT
	Fn9301(m, b+3872, b+768, b+752)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jV
	i = k
	f = h
	goto c
J:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j2
	Fn10157(m, b+3872, b+672, 127048, 4083792)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j4
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if e2 == 6 {
		goto a3
	}
	e3 = Fn10113(m, ao, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(e3)
a3:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j6
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = p
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	j9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ka
	Fn623(m, b+3904, b+656, l2, b+640, b+624, b+608, b+592)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(co+-1) {
		goto a4
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) != 1 {
		goto b
	}
a5:
	lM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	e6 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(lM))+12))
	if e6 == 0 {
		goto a6
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cq
	cr = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cs
	Fn9303(m, b+3872, b+560, b+544, -378767545)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ct
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kg
	Fn9870(m, b+3872, b+528, b+512, b+496)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ki
	i = k
	f = h
	goto c
ae:
	if cn == 0 {
		goto K
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j0
	e0 = Fn10003(m, b+688)
	a = m.M
	if e0 == 0 {
		goto K
	}
	goto J
a4:
	if co == 0 {
		goto b
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kc
	e5 = Fn10003(m, b+576)
	a = m.M
	if e5 == 0 {
		goto b
	}
	goto a5
a6:
	N = Fn10049(m, y, 72)
	a = m.M
	O = e + N
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N + 16
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = a4
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kk
	Fn10109(m, N, a4, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(N)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kn
	Fn9301(m, b+3872, b+464, b+448)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = kp
	i = k
	f = h
	goto c
af:
	if cx == 0 {
		goto b
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ku
	fb = Fn10003(m, b+384)
	a = m.M
	if fb == 0 {
		goto b
	}
	goto ag
ah:
	if base.I32_wrap_i64(cy) != 1 {
		i = k
		f = h
		goto c
	}
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(dh) == 0)
	goto ai
aj:
	di = float64(1)
	goto ak
an:
	dj = float64(0)
	if base.F64_gt(aD, dj)|base.F64_lt(aD, dj) != 1 {
		goto U
	}
	lP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	ff = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(lP))+12))
	if ff == 0 {
		goto a7
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	Fn10157(m, b+4368, b+320, 111680, 4083864)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kJ
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	lQ = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lQ
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cC
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kK
	Fn9881(m, b+4288, b+304, b+288)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kQ
	Fn9870(m, b+3872, b+272, b+256, b+240)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kS
U:
	lS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	a8 = base.I32_trunc_sat_f64_u(lS)
	ax = e + a8
	fm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fm != 1 {
		goto a8
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if fn != 0 {
		goto a9
	}
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cF
f:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cH
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k3
	if base.I32_wrap_i64(cH) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(a8)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k4
	Fn9424(m, b+3872, b+64, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k6
ba:
	fq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fq == 0 {
		goto bb
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = la
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto d
ao:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kH
	goto d
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = g
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+544)))
	lR = *(*float64)(unsafe.Add(a, uint32(d)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cD
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kT
	Fn9881(m, b+3872, b+224, b+208)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = kV
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	P = Fn10049(m, fk, 72)
	a = m.M
	Q = e + P
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P + 16
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kX
	Fn10109(m, P, a7, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(P)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k0
	Fn9301(m, b+3872, b+176, b+160)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k2
	goto U
a8:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	lT = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = lT
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lf
	Fn9870(m, b+4384, b+144, b+128, b+112)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fs == 0 {
		goto bc
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lj
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto d
a9:
	fo = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	x = *(*int64)(unsafe.Add(a, uint32(e+fo)))
	if x == 0 {
		cG = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cG
		*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cG
		goto f
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3872)) = x
		goto f
	}
	if x&4398046511104 != 0 {
		a9 = b + 3872
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto f
bb:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lc
	goto d
bc:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ll
	goto d
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eA, b, eB, eC, ba, c, f, eD, g, af, eE, bb, bc, bd, eF, eG int32
	var be, h, eH, i, ag, eI, bf, bg, bh, eJ, eK, eL, ah, bi, j, eM int32
	var k, ai, eN, bj, bk, bl, eO, eP, eQ, bm, l, eR, n, aj, eS, bn int32
	var bo, bp, eT, eU, eV, bq, o, eW, p, ak, eX, br, bs, bt, eY, eZ int32
	var e0, e1, al, e2, e3, e4, e5, bu, q, e6, r, am, e7, bv, bw, bx int32
	var e8, e9, fa, by, s, fb, t, an, fc, bz, bA, bB, fd, fe, ff, bC int32
	var u, fg, v, ao, fh, bD, bE, bF, fi, fj, bG, w, fk, x, ap, fl int32
	var bH, bI, bJ, fm, fn, fo, fp, bK, fq, fr, fs, ft, bL, y, fu, z int32
	var aq, fv, bM, bN, bO, fw, fx, fy, fz, fA, fB, bP, A, fC, B, ar int32
	var fD, bQ, bR, bS, fE, fF, fG, fH, fI, bT, C, fJ, D, as, fK, bU int32
	var bV, bW, fL, fM, fN, bX, fO, fP, fQ, bY, E, fR, F, at, fS, bZ int32
	var b0, b1, fT, fU, fV, fW, fX, b2, G, fY, H, au, fZ, b3, b4, b5 int32
	var f0, f1, f2, f3, f4, av, f5, f6, f7, f8, b6, I, f9, J, aw, ga int32
	var b7, b8, b9, gb, gc, gd, ge, gf, ca, K, gg, L, ax, gh, cb, cc int32
	var cd, gi, gj, ce, N, gk, O, ay, gl, cf, cg, ch, gm, gn, gp, gq int32
	var ci, gr, gs, gt, cj, P, gu, Q, az, gv, ck, cl, cm, gw, gx, gy int32
	var cn, R, gz, S, aA, gA, co, cp, cq, gB, gC, gD, gE, gF, gG, cr int32
	var T, gH, U, aB, gI, cs, ct, cu, gJ, gK, gL, cv, V, gM, W, aC int32
	var gN, cw, cx, cy, gO, gP, gQ, cz, X, gR, Y, aD, gS, cA, cB, cC int32
	var gT, gU, cD, Z, gV, aa, aE, gW, cE, cF, cG, gX, gY, gZ, g0, g1 int32
	var cH, g2, g3, g4, g5, g6, g7 int32
	var d, g8, g9, ha, hb, hc, hd, cI, cJ, cK, cL, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, aF, aG, ho, hp, hq, hr, hs, ht, cM, hu, hv int64
	var hw, hx, hy, hz, hA, hB, aH, aI, cN, cO, hC, hD, aJ, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, aK, aL, hN, hO, hP, hQ, hR, hS, aM, hT int64
	var hU, hV, hW, hX, hY, hZ, h0, h1, aN, aO, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, aP, ib, ic, cP, id, ie, ig, ih, ii, aQ, ij, ik, il int64
	var im, in, io, cQ, ip, iq, cR, ir, is, cS, it, iu, iv, iw, ix, iy int64
	var cT, cU, iz, iA, cV, iB, iC, iD, iE, iF, iG, iH, iI, cW, cX, cY int64
	var cZ, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var c0, c1, c2, c3, iY, iZ, i0, i1, i2, i3, i4, i5, c4, i6, i7, i8 int64
	var i9, ja, jb, jc, jd, je, jf, jg, aR, jh, ji, jj, jk, jl, jm, jn int64
	var jo, jp, aS, aT, jq, jr, js, jt, ju, jv, jw, jx, c5, jy, jz, c6 int64
	var jA, jB, c7, jC, jD, c8, jE, jF, jG, jH, jI, jJ, jK, jL, aU, aV int64
	var c9, da, db, dc, jM, jN, dd, jO, jP, de, jQ, jR, df, jS, jT, jU int64
	var jV, jW, jX, jY, jZ, aW, aX, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, dg, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	var ko, kp, kq, aY, aZ, kr, ks, kt, ku, kv, ab, dh, kw, kx, di, ky int64
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, dj, dk, kK, kL, kM int64
	var kN, kO, kP, kQ, kR, dl, kS, kT, e, dm, dn, kU, kV, kW, kX, kY int64
	var kZ, k0, k1, k2, a0, k3, do, k4, k5, k6, k7, k8, k9, la, lb, lc int64
	var ld, le, lf, dp, dq, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int64
	var lr, ls, lt, dr, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int64
	var lG, a1, a2, ds, dt, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, du int64
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, l8, l9, ma, mb int64
	var mc, a3, a4, dv, dw, md, me, dx, mf, mg, mh, mi, mj, mk, ml, mm int64
	var dy, dz, mn, mo, mp, mq, mr, ms, mt, mu, dA, dB, mv, mw, mx, my int64
	var mz, mA, dC, dD, mB, mC, mD, mE, mF, mG, mH, mI, dE, mJ, mK, mL int64
	var mM, mN, mO, mP, mQ, a5, a6, ac, ad, mR, mS, mT, mU, mV, mW, mX int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, a7, a8, dF, dG, m6, m7, m8, m9 int64
	var na, nb, nc, nd, dH, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no int64
	var np, nq, nr, ns, dI, dJ, dK, dL, nt, nu, nv, nw, nx, ny int64
	var nz, nA, nB, nC, dM, dN, a9, dO, nD, nE, dP, dQ, nF, nG, dR, dS float64
	var nH, nI, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, nJ, nK float64
	var d5, d6, nL, nM, nN, nO, nP, nQ, d7, d8, nR, nS, d9, ea, eb, ec float64
	var ed, ee, ef, eg, nT, nU, eh, ei, ej, ek, el, em, nV, nW, nX, nY float64
	var nZ, n0, ae, en, eo, ep, eq, er, n1, n2, es, et, n3, n4, n5, eu float64
	var ev, n6, n7, n8, n9, oa, ob, ew, ex, oc, od, oe, of, ey, ez, og float64
	var oh, oi, oj, ok, ol float64
	eA = m.G0
	b = eA - 5504
	m.G0 = b
	if 33030144 <= uint32(b+3392) {
		goto y
	}
	eB = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(eB-(b+3392)) < 131073 {
		goto y
	}
	Fn8678(m, b+3392)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
y:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d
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
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = g9
	ba = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	nz = *(*float64)(unsafe.Add(a, uint32(l2)))
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ha == 7 {
		goto ap
	}
	f = ba
aq:
	if f == 0 {
		g = ba
		goto ar
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = eD
ar:
	if g == 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[53])))
	if int32(uint32(af)>>16) != g {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	bb = c + eE
	bc = af & 65535
	bd = bc << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hb
	nA = *(*float64)(unsafe.Add(a, uint32(bb+bd+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nA
as:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cJ
	cK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cK
	cL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cL
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hg
	Fn9876(m, b+3376, b+2688, b+2672, b+2656, b+2640)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hj
	be = 0
	nB = *(*float64)(unsafe.Add(a, uint32(l2)))
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hk == 7 {
		goto at
	}
	h = be
au:
	if h == 0 {
		i = be
		goto av
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = eH
av:
	if i == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[54])))
	if int32(uint32(ag)>>16) != i {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	bf = c + eI
	bg = ag & 65535
	bh = bg << 3
	hl = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hl
	nC = *(*float64)(unsafe.Add(a, uint32(bf+bh+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nC
aw:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aG
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ht
	Fn9876(m, b+3312, b+2608, b+2592, b+2576, b+2560)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(cM+-1) {
		goto ax
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dN = float64(0)
	ah = base.F64_gt(dM, dN) | base.F64_lt(dM, dN) ^ 1
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	a9 = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = a9
	dO = float64(0)
	if base.F64_gt(a9, dO)|base.F64_lt(a9, dO) != 0 {
		goto ay
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = hx
	bi = 0
	nD = *(*float64)(unsafe.Add(a, uint32(l2)))
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hy == 7 {
		goto az
	}
	j = bi
aA:
	if j == 0 {
		k = bi
		goto aB
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = eM
aB:
	if k == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[55])))
	if int32(uint32(ai)>>16) != k {
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bj = c + eN
	bk = ai & 65535
	bl = bk << 3
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hz
	nE = *(*float64)(unsafe.Add(a, uint32(bj+bl+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nE
aC:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aH
	cN = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cN
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aH
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hC
	Fn9870(m, b+3360, b+2512, b+2496, b+2480)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
ay:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aJ
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hE
	if 1 < uint64(aJ+-1) {
		goto aD
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) == 1 {
		goto D
	}
e:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aM
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hT
	if 1 < uint64(aM+-1) {
		goto aE
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) == 1 {
		goto E
	}
f:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ia
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aP
	if 1 < uint64(aP+-1) {
		goto aF
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto F
	}
g:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ii
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aQ
	if 1 < uint64(aQ+-1) {
		goto aG
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) != 1 {
		goto h
	}
G:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = io
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(cQ+-1) {
		goto aH
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) == 1 {
		goto H
	}
d:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aR
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jh
	if 1 < uint64(aR+-1) {
		goto aI
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) == 1 {
		goto I
	}
i:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jx
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(c5+-1) {
		goto aJ
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) == 1 {
		goto J
	}
b:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if 1 < uint64(dd+-1) {
		goto aK
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) != 1 {
		goto j
	}
k:
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(df+-1) {
		goto aL
	}
	el = *(*float64)(unsafe.Add(a, uint32(l4)))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) != 1 {
		goto l
	}
aM:
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j9
	Fn10155(m, b+3344, b+1568, 245448, 3448896, 1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(l1)
	bX = c + l1
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+144)))
	nX = *(*float64)(unsafe.Add(a, uint32(bX)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dg
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ka
	Fn10157(m, b+3184, b+1552, 237944, 3448968)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ke = *(*int64)(unsafe.Add(a, uint32(l2)))
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kd
	kh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ki
	Fn9876(m, b+2928, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kk
	Fn10015(m, b+1472)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ap:
	f = base.I32_trunc_sat_f64_u(nz)
	goto aq
z:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hd
	Fn9162(m, b+5488, b+2704, 295528, 3447960)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto as
at:
	h = base.I32_trunc_sat_f64_u(nB)
	goto au
A:
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hn
	Fn9162(m, b+5488, b+2624, 295560, 3448032)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aw
ax:
	if base.B2i32(cM == 0) != 0 {
		ah = 1
		goto B
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hv
	eL = Fn10003(m, b+2544)
	a = m.M
	ah = base.B2i32(eL == 0)
	goto B
az:
	j = base.I32_trunc_sat_f64_u(nD)
	goto aA
C:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hB
	Fn9162(m, b+5488, b+2528, 264544, 3448104)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aC
D:
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = hI
	bm = 0
	nF = *(*float64)(unsafe.Add(a, uint32(l2)))
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hJ == 7 {
		goto aN
	}
	l = bm
aO:
	if l == 0 {
		n = bm
		goto aP
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = eR
aP:
	if n == 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[56])))
	if int32(uint32(aj)>>16) != n {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bn = c + eS
	bo = aj & 65535
	bp = bo << 3
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hK
	nG = *(*float64)(unsafe.Add(a, uint32(bn+bp+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nG
aQ:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aL
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hQ
	Fn9870(m, b+5488, b+2432, b+2416, b+2400)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hS
	goto e
aD:
	if aJ == 0 {
		goto e
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hG
	eQ = Fn10003(m, b+2464)
	a = m.M
	if eQ == 0 {
		goto e
	}
	goto D
aN:
	l = base.I32_trunc_sat_f64_u(nF)
	goto aO
K:
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hM
	Fn9162(m, b+5488, b+2448, 280128, 3448176)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto aQ
E:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = hX
	bq = 0
	nH = *(*float64)(unsafe.Add(a, uint32(l2)))
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hY == 7 {
		goto aR
	}
	o = bq
aS:
	if o == 0 {
		p = bq
		goto aT
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = eW
aT:
	if p == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[57])))
	if int32(uint32(ak)>>16) != p {
		goto L
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	br = c + eX
	bs = ak & 65535
	bt = bs << 3
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hZ
	nI = *(*float64)(unsafe.Add(a, uint32(br+bt+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nI
aU:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aO
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h5
	Fn9870(m, b+5488, b+2352, b+2336, b+2320)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = h7
	goto f
aE:
	if aM == 0 {
		goto f
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hV
	eV = Fn10003(m, b+2384)
	a = m.M
	if eV == 0 {
		goto f
	}
	goto E
aR:
	o = base.I32_trunc_sat_f64_u(nH)
	goto aS
L:
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h1
	Fn9162(m, b+5488, b+2368, 280152, 3448248)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto aU
F:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(cP+-1) {
		goto aV
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	dW = float64(0)
	al = base.F64_gt(dV, dW) | base.F64_lt(dV, dW) ^ 1
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(al)
	goto g
aF:
	if aP == 0 {
		goto g
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ic
	e0 = Fn10003(m, b+2304)
	a = m.M
	if e0 == 0 {
		goto g
	}
	goto F
aV:
	if base.B2i32(cP == 0) != 0 {
		al = 1
		goto M
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ie
	e1 = Fn10003(m, b+2288)
	a = m.M
	al = base.B2i32(e1 == 0)
	goto M
h:
	il = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = im
	goto G
aG:
	if aQ == 0 {
		goto h
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ik
	e2 = Fn10003(m, b+2272)
	a = m.M
	if e2 != 0 {
		goto G
	}
	goto h
m:
	np = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ns
	Fn10155(m, b+3344, b+80, 227976, 3450624, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dI
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dJ
	dK = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dK
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dL
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nv
	Fn9876(m, b+2752, b+64, b+48, b+32, b+16)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b))) = ny
	Fn10015(m, b)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	na = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nd
	Fn10155(m, b+3184, b+400, 245448, 3450264, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cH = c + l1
	ol = *(*float64)(unsafe.Add(a, uint32(cH)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = ol
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(cH)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dH
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ne
	Fn10157(m, b+3056, b+384, 237944, 3450336)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ni = *(*int64)(unsafe.Add(a, uint32(l2)))
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nh
	nl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nm
	Fn9876(m, b+2816, b+368, b+352, b+336, b+320)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = no
	Fn10015(m, b+304)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 5504
	return
H:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(cR+-1) {
		goto aY
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) == 1 {
		goto d
	}
O:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(cS+-1) {
		goto aZ
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) == 1 {
		goto P
	}
o:
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(cV+-1) {
		goto a0
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) != 1 {
		goto p
	}
a1:
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i5
	Fn10155(m, b+3344, b+2144, 245448, 3448392, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(l1)
	bK = c + l1
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(bK)+144)))
	nQ = *(*float64)(unsafe.Add(a, uint32(bK)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c4
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i6
	Fn10157(m, b+3184, b+2128, 237944, 3448464)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = i9
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = je
	Fn9876(m, b+3008, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jg
	Fn10015(m, b+2048)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if cQ == 0 {
		goto d
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iq
	e3 = Fn10003(m, b+2256)
	a = m.M
	if e3 == 0 {
		goto d
	}
	goto H
aY:
	if cR == 0 {
		goto O
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = is
	e4 = Fn10003(m, b+2240)
	a = m.M
	if e4 != 0 {
		goto d
	}
	goto O
P:
	bu = 0
	nJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iv == 7 {
		goto a2
	}
	q = bu
a3:
	if q == 0 {
		r = bu
		goto a4
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = e6
a4:
	if r == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[58])))
	if int32(uint32(am)>>16) != r {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bv = c + e7
	bw = am & 65535
	bx = bw << 3
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = iw
	nK = *(*float64)(unsafe.Add(a, uint32(bv+bx+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nK
a5:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cT
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iA
	Fn9881(m, b+5488, b+2192, b+2176)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto o
aZ:
	if cS == 0 {
		goto o
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iu
	e5 = Fn10003(m, b+2224)
	a = m.M
	if e5 == 0 {
		goto o
	}
	goto P
a2:
	q = base.I32_trunc_sat_f64_u(nJ)
	goto a3
Q:
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iy
	Fn9162(m, b+5488, b+2208, 227976, 3448320)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto a5
p:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iE
	by = 0
	nL = *(*float64)(unsafe.Add(a, uint32(l2)))
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iF == 7 {
		goto a6
	}
	s = by
a7:
	if s == 0 {
		t = by
		goto a8
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = fb
a8:
	if t == 0 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[59])))
	if int32(uint32(an)>>16) != t {
		goto R
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bz = c + fc
	bA = an & 65535
	bB = bA << 3
	iG = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = iG
	nM = *(*float64)(unsafe.Add(a, uint32(bz+bB+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nM
a9:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cX
	cY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cY
	cZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cX
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iL
	Fn9876(m, b+5488, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ff == 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 4607182418800017408
	bC = 0
	nN = *(*float64)(unsafe.Add(a, uint32(l2)))
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iN == 7 {
		goto bb
	}
	u = bC
bc:
	if u == 0 {
		v = bC
		goto bd
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = fg
bd:
	if v == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[62])))
	if int32(uint32(ao)>>16) != v {
		goto S
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bD = c + fh
	bE = ao & 65535
	bF = bE << 3
	*(*int64)(unsafe.Add(a, uint32(bD+bF+ao&65528)+8)) = 4607182418800017408
	fi = 2
	*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))) = uint8(fi)
be:
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iT
	bG = 0
	nO = *(*float64)(unsafe.Add(a, uint32(l2)))
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iU == 7 {
		goto bf
	}
	w = bG
bg:
	if w == 0 {
		x = bG
		goto bh
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = fk
bh:
	if x == 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[63])))
	if int32(uint32(ap)>>16) != x {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bH = c + fl
	bI = ap & 65535
	bJ = bI << 3
	iV = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = iV
	nP = *(*float64)(unsafe.Add(a, uint32(bH+bJ+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nP
bi:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c2
	c3 = 4681592967721385984
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c3
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c3
	Fn9876(m, l0, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto n
a0:
	if cV == 0 {
		goto p
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iC
	fa = Fn10003(m, b+2160)
	a = m.M
	if fa != 0 {
		goto a1
	}
	goto p
a6:
	s = base.I32_trunc_sat_f64_u(nL)
	goto a7
R:
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iI
	Fn9162(m, b+5488, b+2032, 280104, 3448536)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto a9
ba:
	Fn10017(m, 42, 96824)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	u = base.I32_trunc_sat_f64_u(nN)
	goto bc
S:
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iR
	Fn9166(m, b+5488, b+1952, 262192, b+1936, 3448608, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto be
bf:
	w = base.I32_trunc_sat_f64_u(nO)
	goto bg
T:
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iX
	Fn9162(m, b+5488, b+1920, 245008, 3448680)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto bi
I:
	jk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jl
	bL = 0
	nR = *(*float64)(unsafe.Add(a, uint32(l2)))
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jm == 7 {
		goto bj
	}
	y = bL
bk:
	if y == 0 {
		z = bL
		goto bl
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = fu
bl:
	if z == 0 {
		goto U
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[64])))
	if int32(uint32(aq)>>16) != z {
		goto U
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bM = c + fv
	bN = aq & 65535
	bO = bN << 3
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = jn
	nS = *(*float64)(unsafe.Add(a, uint32(bM+bO+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nS
bm:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aT
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jt
	Fn9870(m, b+5488, b+1808, b+1792, b+1776)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jv
	goto i
aI:
	if aR == 0 {
		goto i
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jj
	ft = Fn10003(m, b+1840)
	a = m.M
	if ft == 0 {
		goto i
	}
	goto I
bj:
	y = base.I32_trunc_sat_f64_u(nR)
	goto bk
U:
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jp
	Fn9162(m, b+5488, b+1824, 295600, 3448752)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto bm
J:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if 1 < uint64(c6+-1) {
		goto bn
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) == 1 {
		goto V
	}
	goto b
aJ:
	if c5 == 0 {
		goto b
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jz
	fy = Fn10003(m, b+1760)
	a = m.M
	if fy == 0 {
		goto b
	}
	goto J
V:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(c7+-1) {
		goto bo
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) != 1 {
		goto q
	}
	goto b
bn:
	if c6 == 0 {
		goto b
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jB
	fz = Fn10003(m, b+1744)
	a = m.M
	if fz == 0 {
		goto b
	}
	goto V
q:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(c8+-1) {
		goto bp
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) != 1 {
		goto r
	}
	goto b
bo:
	if c7 == 0 {
		goto q
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jD
	fA = Fn10003(m, b+1728)
	a = m.M
	if fA != 0 {
		goto b
	}
	goto q
r:
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jH
	bP = 0
	nT = *(*float64)(unsafe.Add(a, uint32(l2)))
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jI == 7 {
		goto bq
	}
	A = bP
br:
	if A == 0 {
		B = bP
		goto bs
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = fC
bs:
	if B == 0 {
		goto W
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[65])))
	if int32(uint32(ar)>>16) != B {
		goto W
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bQ = c + fD
	bR = ar & 65535
	bS = bR << 3
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = jJ
	nU = *(*float64)(unsafe.Add(a, uint32(bQ+bS+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nU
bt:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aU
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c9
	da = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = da
	db = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = db
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aV
	jM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = db
	Fn9876(m, b+5488, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto b
bp:
	if c8 == 0 {
		goto r
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jF
	fB = Fn10003(m, b+1712)
	a = m.M
	if fB != 0 {
		goto b
	}
	goto r
bq:
	A = base.I32_trunc_sat_f64_u(nT)
	goto br
W:
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jL
	Fn9162(m, b+5488, b+1696, 227976, 3448824)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto bt
X:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if 1 < uint64(dh+-1) {
		goto bu
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	eo = float64(0)
	if base.F64_gt(en, eo)|base.F64_lt(en, eo) != 1 {
		goto s
	}
c:
	kC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = kF
	b2 = 0
	n1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kG == 7 {
		goto bv
	}
	G = b2
bw:
	if G == 0 {
		H = b2
		goto bx
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = fY
bx:
	if H == 0 {
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[66])))
	if int32(uint32(au)>>16) != H {
		goto Y
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	b3 = c + fZ
	b4 = au & 65535
	b5 = b4 << 3
	kH = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = kH
	n2 = *(*float64)(unsafe.Add(a, uint32(b3+b5+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = n2
by:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dj
	kK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = kL
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+3160))
	if f1 != 9 {
		goto bz
	}
	kM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kN
	Fn8799(m, b+3200, b+1232)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
bA:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(dl+-1) {
		goto bB
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	et = float64(0)
	av = base.F64_gt(es, et) | base.F64_lt(es, et)
Z:
	e = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = e
	dm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dn
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_s(av)
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k0
	Fn9924(m, b+5488, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k2
	Fn10157(m, b+5488, b+1104, 146776, 3449328)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = a0
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = k3
	if a0 == 0 {
		goto bC
	}
	if a0 != 7 {
		goto aa
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.I32_trunc_sat_f64_u(n3) != 0 {
		goto aa
	}
bC:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = do
bD:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k9
	f8 = Fn10129(m, b+1072, 98992, 16)
	a = m.M
	if f8 == 0 {
		goto bE
	}
	la = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lb
	b6 = 0
	n4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	lc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lc == 7 {
		goto bF
	}
	I = b6
bG:
	if I == 0 {
		J = b6
		goto bH
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = f9
bH:
	if J == 0 {
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[67])))
	if int32(uint32(aw)>>16) != J {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	b7 = c + ga
	b8 = aw & 65535
	b9 = b8 << 3
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ld
	n5 = *(*float64)(unsafe.Add(a, uint32(b7+b9+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = n5
bI:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = dp
	lg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lj
	Fn10157(m, b+3136, b+1040, 146776, 3449544)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lp
	ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lt
	Fn9933(m, b+5488, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
t:
	gf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gf == 0 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 4607182418800017408
	ca = 0
	n6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	lw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lw == 7 {
		goto bK
	}
	K = ca
bL:
	if K == 0 {
		L = ca
		goto bM
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = gg
bM:
	if L == 0 {
		goto ac
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[70])))
	if int32(uint32(ax)>>16) != L {
		goto ac
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	cb = c + gh
	cc = ax & 65535
	cd = cc << 3
	*(*int64)(unsafe.Add(a, uint32(cb+cd+ax&65528)+8)) = 4607182418800017408
	gi = 2
	*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))) = uint8(gi)
bN:
	lB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = lC
	ce = 0
	n7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	lD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lD == 7 {
		goto bO
	}
	N = ce
bP:
	if N == 0 {
		O = ce
		goto bQ
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = gk
bQ:
	if O == 0 {
		goto ad
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[71])))
	if int32(uint32(ay)>>16) != O {
		goto ad
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	cf = c + gl
	cg = ay & 65535
	ch = cg << 3
	lE = int64(*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = lE
	n8 = *(*float64)(unsafe.Add(a, uint32(cf+ch+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = n8
bR:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a2
	ds = 4681602313570222080
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ds
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a1
	lH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dt
	Fn9876(m, l0, b+768, b+752, b+736, b+720)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto n
u:
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = km
	bY = 0
	nY = *(*float64)(unsafe.Add(a, uint32(l2)))
	kn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kn == 7 {
		goto bS
	}
	E = bY
bT:
	if E == 0 {
		F = bY
		goto bU
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = fR
bU:
	if F == 0 {
		goto ae
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[72])))
	if int32(uint32(at)>>16) != F {
		goto ae
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bZ = c + fS
	b0 = at & 65535
	b1 = b0 << 3
	ko = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ko
	nZ = *(*float64)(unsafe.Add(a, uint32(bZ+b1+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nZ
bV:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aZ
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ku
	Fn9870(m, b+5488, b+1360, b+1344, b+1328)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	ab = kv
	ae = n0
	goto X
j:
	de = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(de+-1) {
		goto bW
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	ek = float64(0)
	if base.F64_gt(ej, ek)|base.F64_lt(ej, ek) == 1 {
		goto k
	}
	goto u
aK:
	if dd == 0 {
		goto j
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jP
	fG = Fn10003(m, b+1616)
	a = m.M
	if fG != 0 {
		goto k
	}
	goto j
bW:
	if de == 0 {
		goto u
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jR
	fH = Fn10003(m, b+1600)
	a = m.M
	if fH == 0 {
		goto u
	}
	goto k
l:
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jV
	bT = 0
	nV = *(*float64)(unsafe.Add(a, uint32(l2)))
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jW == 7 {
		goto bX
	}
	C = bT
bY:
	if C == 0 {
		D = bT
		goto bZ
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = fJ
bZ:
	if D == 0 {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[73])))
	if int32(uint32(as)>>16) != D {
		goto af
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bU = c + fK
	bV = as & 65535
	bW = bV << 3
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = jX
	nW = *(*float64)(unsafe.Add(a, uint32(bU+bW+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nW
b0:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aX
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = j5
	Fn9876(m, b+5488, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ab = 2
	ae = float64(0)
	goto X
aL:
	if df == 0 {
		goto l
	}
	jS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jT
	fI = Fn10003(m, b+1584)
	a = m.M
	if fI != 0 {
		goto aM
	}
	goto l
bX:
	C = base.I32_trunc_sat_f64_u(nV)
	goto bY
af:
	jY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jZ
	Fn9162(m, b+5488, b+1456, 280104, 3449040)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto b0
bS:
	E = base.I32_trunc_sat_f64_u(nY)
	goto bT
ae:
	kp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kq
	Fn9162(m, b+5488, b+1376, 295640, 3449112)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto bV
v:
	l7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = l8
	cj = 0
	oa = *(*float64)(unsafe.Add(a, uint32(l2)))
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l9 == 7 {
		goto b1
	}
	P = cj
b2:
	if P == 0 {
		Q = cj
		goto b3
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = gu
b3:
	if Q == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[74])))
	if int32(uint32(az)>>16) != Q {
		goto ag
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	ck = c + gv
	cl = az & 65535
	cm = cl << 3
	ma = int64(*(*uint8)(unsafe.Add(a, uint32(ck+cl+cm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ma
	ob = *(*float64)(unsafe.Add(a, uint32(ck+cm+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ob
b4:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a3
	dv = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dv
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	md = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	me = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = md
	Fn9870(m, b+2848, b+688, b+672, b+656)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(dx+-1) {
		goto b5
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto ah
	}
	goto m
s:
	di = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(di+-1) {
		goto b6
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) != 1 {
		goto w
	}
	goto c
bu:
	if dh == 0 {
		goto s
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kx
	fV = Fn10003(m, b+1312)
	a = m.M
	if fV != 0 {
		goto c
	}
	goto s
w:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ab
	if 1 < uint64(ab+-1) {
		goto b7
	}
	er = float64(0)
	if base.F64_gt(ae, er)|base.F64_lt(ae, er) == 1 {
		goto c
	}
	goto v
b6:
	if di == 0 {
		goto w
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kz
	fW = Fn10003(m, b+1296)
	a = m.M
	if fW != 0 {
		goto c
	}
	goto w
b7:
	if ab == 0 {
		goto v
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kB
	fX = Fn10003(m, b+1280)
	a = m.M
	if fX == 0 {
		goto v
	}
	goto c
bv:
	G = base.I32_trunc_sat_f64_u(n1)
	goto bw
Y:
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = kJ
	Fn9162(m, b+5488, b+1264, 295672, 3449184)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto by
bz:
	kO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kP
	Fn10157(m, b+5488, b+1248, 46288, 3449256)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kR
	goto bA
bB:
	if base.B2i32(dl == 0) != 0 {
		av = 0
		goto Z
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kT
	f4 = Fn10003(m, b+1216)
	a = m.M
	av = f4
	goto Z
aa:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k5
	Fn10157(m, b+3328, b+1088, 97528, 3449400)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = k7
	goto bD
ai:
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lO
	Fn10155(m, b+3280, b+928, 245448, 3449616, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(l1)
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = lQ
	ci = c + l1
	du = int64(*(*uint8)(unsafe.Add(a, uint32(ci)+144)))
	n9 = *(*float64)(unsafe.Add(a, uint32(ci)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = du
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lR
	Fn10157(m, b+3120, b+912, 237944, 3449688)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lV = *(*int64)(unsafe.Add(a, uint32(l2)))
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = lU
	lY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lZ
	Fn9876(m, b+2880, b+896, b+880, b+864, b+848)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = l6
	Fn10015(m, b+832)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dr+-1) {
		goto b8
	}
	eu = *(*float64)(unsafe.Add(a, uint32(l4)))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) != 1 {
		goto t
	}
	goto ai
bF:
	I = base.I32_trunc_sat_f64_u(n4)
	goto bG
ab:
	le = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lf
	Fn9162(m, b+5488, b+1056, 291152, 3449472)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto bI
b8:
	if dr == 0 {
		goto t
	}
	lu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lv
	ge = Fn10003(m, b+944)
	a = m.M
	if ge != 0 {
		goto ai
	}
	goto t
bJ:
	Fn10017(m, 42, 96824)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	K = base.I32_trunc_sat_f64_u(n6)
	goto bL
ac:
	lx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lA
	Fn9166(m, b+5488, b+816, 262192, b+800, 3449760, 1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto bN
bO:
	N = base.I32_trunc_sat_f64_u(n7)
	goto bP
ad:
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lG
	Fn9162(m, b+5488, b+784, 245008, 3449832)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto bR
b1:
	P = base.I32_trunc_sat_f64_u(oa)
	goto b2
ag:
	mb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mc
	Fn9162(m, b+5488, b+704, 264544, 3449904)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto b4
ah:
	mh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = mi
	cn = 0
	oc = *(*float64)(unsafe.Add(a, uint32(l2)))
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mj == 7 {
		goto b9
	}
	R = cn
ca:
	if R == 0 {
		S = cn
		goto cb
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = gz
cb:
	if S == 0 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[75])))
	if int32(uint32(aA)>>16) != S {
		goto aj
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	co = c + gA
	cp = aA & 65535
	cq = cp << 3
	mk = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = mk
	od = *(*float64)(unsafe.Add(a, uint32(co+cq+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = od
cc:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dy
	mn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mo
	Fn9881(m, b+3088, b+608, b+592)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if gD == 0 {
		goto aX
	}
	mp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ms
	Fn9166(m, b+3280, b+576, 146776, b+560, 3450048, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mu
	Fn10157(m, b+5488, b+544, 97528, 3450120)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dA
	gG = Fn10129(m, b+528, 98992, 16)
	a = m.M
	if gG == 0 {
		goto cd
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = mw
	cr = 0
	oe = *(*float64)(unsafe.Add(a, uint32(l2)))
	mx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mx == 7 {
		goto ce
	}
	T = cr
cf:
	if T == 0 {
		U = cr
		goto cg
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = gH
cg:
	if U == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[76])))
	if int32(uint32(aB)>>16) != U {
		goto ak
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	cs = c + gI
	ct = aB & 65535
	cu = ct << 3
	my = int64(*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = my
	of = *(*float64)(unsafe.Add(a, uint32(cs+cu+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = of
ch:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dD
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mI
	Fn9933(m, b+5488, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
x:
	mL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mM
	cv = 0
	og = *(*float64)(unsafe.Add(a, uint32(l2)))
	mN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mN == 7 {
		goto ci
	}
	V = cv
cj:
	if V == 0 {
		W = cv
		goto ck
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = gM
ck:
	if W == 0 {
		goto al
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[77])))
	if int32(uint32(aC)>>16) != W {
		goto al
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	cw = c + gN
	cx = aC & 65535
	cy = cx << 3
	mO = int64(*(*uint8)(unsafe.Add(a, uint32(cw+cx+cy&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = mO
	oh = *(*float64)(unsafe.Add(a, uint32(cw+cy+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = oh
cl:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a5
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ac
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	mR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn9933(m, b+5488, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gQ == 0 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4607182418800017408
	cz = 0
	oi = *(*float64)(unsafe.Add(a, uint32(l2)))
	mV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mV == 7 {
		goto cm
	}
	X = cz
cn:
	if X == 0 {
		Y = cz
		goto co
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = gR
co:
	if Y == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[80])))
	if int32(uint32(aD)>>16) != Y {
		goto am
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	cA = c + gS
	cB = aD & 65535
	cC = cB << 3
	*(*int64)(unsafe.Add(a, uint32(cA+cC+aD&65528)+8)) = 4607182418800017408
	gT = 2
	*(*uint8)(unsafe.Add(a, uint32(cA+cB+cC&524224))) = uint8(gT)
cp:
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = m1
	cD = 0
	oj = *(*float64)(unsafe.Add(a, uint32(l2)))
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m2 == 7 {
		goto cq
	}
	Z = cD
cr:
	if Z == 0 {
		aa = cD
		goto cs
	}
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = gV
cs:
	if aa == 0 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[81])))
	if int32(uint32(aE)>>16) != aa {
		goto an
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	cE = c + gW
	cF = aE & 65535
	cG = cF << 3
	m3 = int64(*(*uint8)(unsafe.Add(a, uint32(cE+cF+cG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = m3
	ok = *(*float64)(unsafe.Add(a, uint32(cE+cG+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ok
ao:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = a8
	dF = 4681597915523710976
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dF
	dG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	Fn9876(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto n
b5:
	if dx == 0 {
		goto m
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mg
	gy = Fn10003(m, b+640)
	a = m.M
	if gy == 0 {
		goto m
	}
	goto ah
b9:
	R = base.I32_trunc_sat_f64_u(oc)
	goto ca
aj:
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mm
	Fn9162(m, b+5488, b+624, 279704, 3449976)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto cc
cd:
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dE+-1) {
		goto ct
	}
	ey = *(*float64)(unsafe.Add(a, uint32(l4)))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) != 1 {
		goto x
	}
	goto N
ce:
	T = base.I32_trunc_sat_f64_u(oe)
	goto cf
ak:
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mA
	Fn9162(m, b+5488, b+512, 291152, 3450192)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto ch
ct:
	if dE == 0 {
		goto x
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mK
	gL = Fn10003(m, b+416)
	a = m.M
	if gL != 0 {
		goto N
	}
	goto x
ci:
	V = base.I32_trunc_sat_f64_u(og)
	goto cj
al:
	mP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mQ
	Fn9162(m, b+5488, b+288, 295672, 3450408)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto cl
cm:
	X = base.I32_trunc_sat_f64_u(oi)
	goto cn
am:
	mW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mZ
	Fn9166(m, b+5488, b+192, 262192, b+176, 3450480, 1)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto cp
cq:
	Z = base.I32_trunc_sat_f64_u(oj)
	goto cr
an:
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m5
	Fn9162(m, b+5488, b+160, 245008, 3450552)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto ao
	goto ao
}
func Fn6113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bu, b, V, W, bv, bw, bx, X, Y, by, bz, Z, C, D, i, aa int32
	var bA, bB, ab, bC, ac, bD, ad, ae, af, bE, e, d, bF, bG, bH, bI int32
	var k, bJ, bK, ag, bL, bM, bN, bO, bP, bQ, bR, bS, E, bT, bU, bV int32
	var F, ah, bW, bX, bY, bZ, ai, l, b0, aj, b1, b2, b3, b4, b5, ak int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var al, n, cm, am, cn, co, cp, o, cq, an, cr, cs, ct, cu, cv, cw int32
	var cx, ao, ap, cy, cz, aq, f, ar, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, p, cL, cM, as, cN, cO, cP, cQ, at, au, G, av, aw int32
	var cR, H, cS, cT, cU int32
	var c, cV, cW, q, r, cX, cY, cZ, ax, ay, c0, c1, c2, c3, c4, c5 int64
	var c6, az, aA, aB, aC, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, s, dl, dm, dn, do, aD, dp, aE, dq, aF, aG, aH, dr int64
	var ds, dt, aI, aJ, du, dv, dw, dx, dy, dz, aK, aL, aM, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, aN, dP, aO, aP int64
	var I, dQ, dR, dS, dT, dU, aQ, dV, dW, dX, aR, aS, aT, aU, aV, aW int64
	var aX, dY, dZ, d0, d1, d2, d3, d4, d5, aY, aZ, a0, d6, a1, d7, d8 int64
	var a2, d9, ea, a3, a4, t, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, u, en, eo, ep, eq, er, es, a5, et, eu, ev, v, ew, ex int64
	var ey, ez, eA, eB, eC, a6, eD, eE, eF, w, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, x, y, eV, eW, eX, a7, a8 int64
	var eY, eZ, z, J, e0, e1, a9, ba, e2, e3, e4, e5, e6, e7, e8, bb int64
	var e9, fa, fb, A, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, j, fm int64
	var B, fn, fo, fp, fq, fr, fs, ft, bc, bd, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, K, L, be, bf, fE, fF, fG, fH, fI, bg, bh, bi int64
	var fJ, fK, fL, fM, bj, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, bk int64
	var N, O, h, fZ, f0, f1, f2, f3, f4, g, bl, f5, bm, bn, bo, bp float64
	var f6, bq, br, f7, bs, bt, f8, f9, ga, gb, gc, gd, ge, gf, P, Q float64
	var R, S, gg, gh, gi, gj, T, U, gk, gl float64
	_, _, _, _, _, _ = bx, bz, bA, bT, bV, cT
	bu = m.G0
	b = bu - 4800
	m.G0 = b
	V = -1
	W = 0
u:
	if V == 1 {
		af = W
		goto g
	}
	if 33030144 <= uint32(b+2736) {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bv-(b+2736)) < 131073 {
		goto h
	}
	Fn8678(m, b+2736)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
h:
	c = 0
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
	bx = 0
	X = *(*int32)(unsafe.Add(a, _consts[82]))
	Y = X + 1
	*(*int32)(unsafe.Add(a, _consts[82])) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	by = *(*int32)(unsafe.Add(a, _consts[83]))
	if X < by {
		ac = Y
		goto i
	}
	bz = 0
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	C = *(*int32)(unsafe.Add(a, _consts[83]))
	if Z <= C {
		aa = C
		goto v
	}
	D = C
w:
	if D != 0 {
		goto x
	}
	i = 8
y:
	if i < Z {
		D = i
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = i
	aa = i
v:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	ab = Fn8674(m, bB, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[84])) = ab
	if ab != 0 {
		goto z
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = cU + -1
	m.G0 = b + 4800
	return
e:
	goto A
a:
	cQ = int32(m.ExcTag)
	fY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cQ == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	return
g:
	if af != 0 {
		goto D
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cW
	Fn10157(m, b+2704, b+1240, 222304, 5454312)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if q == 0 {
		goto E
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if q != 7 {
		r = q
		O = N
		goto j
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		r = q
		O = N
		goto j
	}
E:
	r = 195
	O = float64(306976)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = r
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cX
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))))
	if bF != 2 {
		goto k
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if base.I32_trunc_sat_f64_u(fZ) != 1 {
		goto k
	}
	cY = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cZ
	Fn10157(m, b+2688, b+1224, 712240, 5454384)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ay
	Fn10157(m, b+2656, b+1208, 441008, 5454456)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if c2&4294967167 != 67 {
		goto F
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c4
G:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4694365444545445888
	Fn10143(m, b+2608, 3, b+2336)
	a = m.M
	Fn9120(m, b+2592, 2)
	a = m.M
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	k = e + base.I32_trunc_sat_f64_u(f0)
	bJ = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694365581984399360
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bK)
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	if ag != 0 {
		goto H
	}
	bL = Fn10115(m, 712304)
	a = m.M
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(bL)
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aC
	Fn9394(m, b+2304, b+1176, 2470848, b+1160)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
I:
	da = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dh
	Fn9876(m, b+2288, b+1144, b+1128, b+1112, b+1096)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = h
	di = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = di
	f1 = *(*float64)(unsafe.Add(a, uint32(d)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = f1
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dk
	Fn10157(m, b+2672, b+1080, 455032, 5454528)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = s
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = s
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = do
	Fn9870(m, b+2576, b+1064, b+1048, b+1032)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn9404(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(bQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aD
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dp
	Fn10157(m, b+2256, b+1016, 712328, 2470920)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aE
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dq
	E = base.I32_wrap_i64(aE)
	switch E {
	case 0:
		goto J
	case 1:
		g = float64(216)
		goto b
	case 2:
		goto K
	case 3:
		goto l
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	default:
	}
	if E == 67 {
		goto O
	}
	if E != 195 {
		goto l
	}
O:
	g = float64(2856)
b:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aN
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dP
	ak = Fn10129(m, b+1000, 536, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	if ak != 0 {
		goto P
	}
	bl = float64(1)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = bl
	if ak != 0 {
		goto R
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aO
	aP = 4694366063020736512
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	Fn9239(m, b+2240, b+984, -408005223)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(f5) == 1 {
		goto S
	}
	bm = float64(0)
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if b7 == 2 {
		goto U
	}
	bn = float64(0)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = bn
R:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = I
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dQ
	if 1 < uint64(I+-1) {
		goto W
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto f
	}
m:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dU
	Fn10157(m, b+2208, b+952, 712344, 5454600)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aQ
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dV
	if base.I32_wrap_i64(aQ) != 2 {
		goto c
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.I32_trunc_sat_f64_u(f6) != 1 {
		goto c
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dX
	Fn10157(m, b+2192, b+936, 182856, 5454960)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aS
	Fn10157(m, b+2176, b+920, 455032, 5455032)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aU
	Fn10157(m, b+2160, b+904, 262352, 5455104)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aW
	Fn6111(m, b+4784, l1, b+888)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if 1 < uint64(aX+-1) {
		goto X
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto n
	}
c:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d5
	Fn10157(m, b+2128, b+840, 594824, 5455248)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aZ
	Fn10157(m, b+2112, b+824, 694712, 5455320)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a0
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d6
	if base.I32_wrap_i64(a0) != 2 {
		goto Y
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if base.I32_trunc_sat_f64_u(f7) == 0 {
		goto d
	}
Y:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(a1+-1) {
		goto Z
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto o
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = h
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1328)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eO
	gf = *(*float64)(unsafe.Add(a, uint32(d)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = gf
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eU
	Fn10157(m, b+2640, b+456, 222304, 5455464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if x == 0 {
		goto aa
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if x != 7 {
		y = x
		Q = P
		goto p
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		y = x
		Q = P
		goto p
	}
aa:
	y = 7
	Q = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = y
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eX
	Fn10157(m, b+1904, b+440, 182856, 5455536)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	Fn10157(m, b+2560, b+424, 317152, 5455608)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eZ
	Fn10157(m, b+2544, b+408, 134080, 5455680)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if z == 0 {
		goto ab
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if z != 7 {
		J = z
		S = R
		goto q
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		J = z
		S = R
		goto q
	}
ab:
	ao = 0
	ap = Fn10106(m, ao, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+ap))) = ao
	J = 72
	S = base.F64_convert_i32_u(ap)
q:
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	Fn10157(m, b+1888, b+392, 182856, 5455752)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	Fn10157(m, b+2496, b+376, 125304, 5455824)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e3
	aq = 4
	Fn9120(m, b+1872, aq)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e5
	gg = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	f = e + base.I32_trunc_sat_f64_u(gg)
	gh = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = gh
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(e6)
	gi = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = gi
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(e7)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(J)
	gj = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = gj
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(e8)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if ar != 0 {
		goto ac
	}
	cA = Fn10115(m, 712576)
	a = m.M
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(cA)
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	Fn9394(m, b+1840, b+360, 2471280, b+344)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
ad:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fe
	Fn9876(m, b+2416, b+328, b+312, b+296, b+280)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fl
	Fn10157(m, b+1808, b+264, 222304, 5463456)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = j
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fm
	if j == 0 {
		goto ae
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if j != 7 {
		B = j
		U = T
		goto r
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		B = j
		U = T
		goto r
	}
ae:
	B = 7
	U = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = B
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fp
	Fn10157(m, b+1792, b+248, 592976, 5463528)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ft
	Fn10157(m, b+1776, b+232, 594824, 5463600)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bd
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fB
	Fn4527(m, b+1760, l1, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = h
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))))
	if cH != 2 {
		goto e
	}
	gk = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if base.I32_trunc_sat_f64_u(gk) != 1 {
		goto e
	}
	fC = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fC
	fD = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fD
	Fn10157(m, b+1744, b+136, 712240, 5463672)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn10157(m, b+1728, b+120, 441008, 5463744)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = be
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if fE&4294967167 != 67 {
		goto af
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fG
ag:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 4694377607892828160
	Fn10143(m, b+1696, 3, b+1648)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fK
	Fn9120(m, b+1632, 2)
	a = m.M
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fM
	gl = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	p = e + base.I32_trunc_sat_f64_u(gl)
	cL = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cL)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4694377676612304896
	cM = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cM)
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	if as != 0 {
		goto ah
	}
	cN = Fn10115(m, 713712)
	a = m.M
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(cN)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	Fn9394(m, b+1600, b+88, 2472144, b+72)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
ai:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fX
	Fn9876(m, b+1584, b+56, b+40, b+24, b+8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto e
i:
	bD = *(*int32)(unsafe.Add(a, _consts[84]))
	ad = bD + ac*164 + -164
	ae = b + 1468
	if ae == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	af = 0
	goto g
z:
	bC = *(*int32)(unsafe.Add(a, _consts[82]))
	ac = bC
	goto i
x:
	i = D << 1
	goto y
aj:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	g = float64(96584)
	goto b
D:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bU + -1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	aF = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aF
	bV = 8
	aG = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(l1)
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = F + l1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aH
	f2 = *(*float64)(unsafe.Add(a, uint32(ah)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = f2
	dr = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dr
	ds = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aH
	Fn9164(m, b+1568, b+1448, b+1432)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.F64_eq(f3, float64(0)) != 0 {
		goto ak
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aJ
	Fn10157(m, b+1536, b+1400, 713736, 5463816)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dx
	Fn10157(m, b+2624, b+1384, 182856, 5463888)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dz
	Fn10157(m, b+1520, b+1368, 125304, 5463960)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aK
	ai = 2
	Fn9120(m, b+2560, ai)
	a = m.M
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	l = F + base.I32_trunc_sat_f64_u(f4)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 0
	b0 = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b0)
	aj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	if aj != 0 {
		goto al
	}
	b1 = Fn10115(m, 713776)
	a = m.M
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(b1)
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aM
	Fn9394(m, b+1488, b+1352, 2472216, b+1336)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
am:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dK
	Fn9876(m, b+1472, b+1320, b+1304, b+1288, b+1272)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dM
	Fn10015(m, b+1256)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto s
F:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c6
	Fn9072(m, b+2384, b+1192)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ag)
	goto I
l:
	g = float64(111656)
	goto b
L:
	g = float64(96632)
	goto b
M:
	g = float64(96616)
	goto b
N:
	g = float64(96600)
	goto b
J:
	g = float64(536)
	goto b
ak:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dO
	Fn10015(m, b+1416)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto s
al:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aj)
	goto am
P:
	bl = float64(0)
	goto Q
S:
	bm = float64(1)
	goto T
U:
	bn = bm
	goto V
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto m
W:
	if I == 0 {
		goto f
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dS
	b8 = Fn10003(m, b+968)
	a = m.M
	if b8 != 0 {
		goto m
	}
	goto f
n:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d1
	Fn6112(m, b+2144, l1, b+856)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d3
	goto c
X:
	if aX == 0 {
		goto c
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dZ
	ce = Fn10003(m, b+872)
	a = m.M
	if ce == 0 {
		goto c
	}
	goto n
o:
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = h
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d9
	f8 = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = f8
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = h
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ea
	f9 = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = f9
	Fn9120(m, b+2096, 2)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a4
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = t
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a3
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ee
	Fn9876(m, b+2080, b+792, b+776, b+760, b+744)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = h
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eh
	ga = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = ga
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ei
	gb = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = gb
	Fn9120(m, b+2512, 2)
	a = m.M
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = em
	Fn10157(m, b+2480, b+728, 594824, 5455392)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = u
	en = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = u
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	Fn9876(m, b+2464, b+712, b+696, b+680, b+664)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	al = 2
	Fn9120(m, b+2448, al)
	a = m.M
	gc = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	n = e + base.I32_trunc_sat_f64_u(gc)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	cm = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cm)
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	if am != 0 {
		goto an
	}
	cn = Fn10115(m, 712528)
	a = m.M
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(cn)
	et = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a5
	Fn9394(m, b+2016, b+648, 2471136, b+632)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
ao:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = v
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eB
	Fn9876(m, b+2000, b+616, b+600, b+584, b+568)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	gd = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	Fn9120(m, b+2432, 2)
	a = m.M
	ge = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	o = e + base.I32_trunc_sat_f64_u(ge)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(eC)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = gd
	cq = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cq)
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	if an != 0 {
		goto ap
	}
	cr = Fn10115(m, 712552)
	a = m.M
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(cr)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	Fn9394(m, b+1952, b+552, 2471208, b+536)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
aq:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = w
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eL
	Fn9876(m, b+1936, b+520, b+504, b+488, b+472)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eN
	goto d
Z:
	if a1 == 0 {
		goto d
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d8
	ci = Fn10003(m, b+808)
	a = m.M
	if ci == 0 {
		goto d
	}
	goto o
an:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(am)
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(an)
	goto aq
ac:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ar)
	goto ad
af:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	Fn9072(m, b+1712, b+104)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(as)
	goto ai
B:
	at = int32(fY)
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	G = *(*int32)(unsafe.Add(a, uint32(at)))
	av = b + 1468
	aw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aw == 0 {
		goto t
	}
	if av == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if cR == av {
		goto ar
	}
	H = 0
as:
	if H != 0 {
		V = H
		W = au
		goto u
	}
	Fn66(m, G, au)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	H = aw
	goto as
}
func Fn7832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eH, b, eI, eJ, br, bs, eK, eL, eM, d, Y, H, Z, eN, i, bt int32
	var eO, eP, eQ, eR, eS, eT, eU, aa, bu, bv, bw, ab, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, I, e8, bx, by, aN, e9, fa int32
	var J, bz, bA, fb, fc, fd, bB, bC, bD, bE, bF, fe, bG, bH, ff, ac int32
	var fg, bI, fh, fi, bJ, bK, aO, fj, fk, K, bL, bM, fl, fm, fn, bN int32
	var bO, bP, bQ, bR, fo, bS, bT, fp, fq, fr, fs, ft, fu, bU, bV, bW int32
	var bX, bY, bZ, fv, fw, b0, b1, b2, b3, b4, b5, fx, fy, b6, b7, b8 int32
	var b9, ca, cb, fz, fA, fB, fC, fD, fE, cc, aP, fF, fG, fH, cd, ce int32
	var aQ, ad, fI, fJ, fK, fL, n, cf, fM, ae, cg, af, fN, ch, ci, fO int32
	var fP, cj, ck, aR, ag, fQ, fR, fS, fT, j, cl, fU, ah, cm, ai, fV int32
	var cn, co, fW, aj, fX, cp, fY, fZ, L, f0, f1, f2, ak, f3, cq, cr int32
	var f4, f5, cs, f6, f7, f8, ct, aS, f9, ga, gb, gc, gd, ge, cu, cv int32
	var aT, al, gf, gg, gh, gi, o, cw, gj, am, an, gk, cx, gl, gm, gn int32
	var cy, cz, cA, ao, gp, cB, gq, gr, gs, gt, cC, cD, aU, aV, gu, gv int32
	var cE, cF, cG, gw, gx, ap, gy, cH, gz, gA, N, gB, gC, gD, aq, gE int32
	var cI, cJ, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cK, cL, aW, ar int32
	var gP, gQ, gR, gS, p, cM, gT, as, at, gU, cN, gV, gW, cO, cP, aX int32
	var au, gX, gY, gZ, g0, q, cQ, g1, av, aw, g2, cR, cS, ax, ay, cT int32
	var g3, az, cU, aY, aZ, cV, g4, g5, g6, aA, aB, cW, g7, g8, g9, ha int32
	var hb, hc, hd, aC, aD, cX, he, hf, hg, hh, aE, aF, cY, hi, hj, hk int32
	var hl, cZ, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var c, a0, hA, hB, hC, a1, c0, hD, hE, hF, hG, hH, c1, hI, hJ, hK int64
	var hL, hM, hN, hO, hP, c2, c3, c4, c5, hQ, a2, c6, c7, hR, hS, c8 int64
	var r, A, a3, c9, hT, hU, da, db, a4, a5, f, a6, hV, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, dc, h7, h8, h9, ia, ib, ic, id int64
	var ie, ig, ih, ii, ij, ik, il, im, in, dd, io, ip, de, df, iq, ir int64
	var dg, dh, is, it, iu, iv, iw, ix, iy, iz, di, iA, iB, iC, dj, dk int64
	var iD, iE, iF, iG, iH, iI, dl, dm, iJ, iK, iL, iM, iN, iO, B, iP int64
	var iQ, dn, do, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, dp, dq, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, s, dr, ds, jb, jc, jd, je int64
	var jf, jg, dt, du, jh, ji, jj, jk, jl, jm, dv, dw, jn, jo, jp, jq int64
	var jr, js, a7, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int64
	var jG, dx, jH, jI, jJ, jK, jL, jM, jN, jO, aG, jP, aH, aI, dy, jQ int64
	var jR, jS, jT, jU, jV, jW, aJ, jX, aK, aL, jY, jZ, j0, j1, a8, O int64
	var dz, j2, j3, j4, j5, j6, j7, j8, P, j9, ka, kb, kc, kd, ke, dA int64
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, l, ks, kt int64
	var ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int64
	var kK, kL, kM, kN, dB, dC, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX int64
	var kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld int64
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, dD, lp, lq, lr, ls int64
	var lt, lu, dE, lv, dF, dG, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int64
	var a9, lG, t, dH, lH, lI, lJ, lK, lL, lM, lN, lO, lP, dI, lQ, lR int64
	var lS, lT, lU, lV, lW, lX, lY, lZ, l5, e, l6, l7, l8, l9, ma, mb int64
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int64
	var ms, mt, mu, mv, dJ, dK, mw, mx, my, mz, mA, mB, mC, dL, mD, mE int64
	var mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, ba, mP, mQ, mR, mS, mT int64
	var mU, mV, mW, mX, mY, mZ, bb, m0, dM, dN, bc, bd, m1, m2, m3, m4 int64
	var m5, m6, m7, m8, dO, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int64
	var dP, nk, nl, nm, nn, no, np, nq, nr, dQ, dR, dS, dT, dU, dV, ns int64
	var nt, nu, nv, nw, nx, ny, nz, dW, nA, nB, nC, nD, nE, dX, dY, dZ int64
	var d0, d1, d2, nF, nG, nH, nI, nJ, nK, nL, nM, d3, nN, nO, nP, nQ int64
	var nR, Q, R, nS, nT, d4, d5, be, d6, nU, nV, d7, d8, d9, nW, nX int64
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, ea, eb, n9, oa, ob int64
	var oc, od, oe, of, og, oh, oi, oj, ok, ec, ol, om, on, oo, op, oq int64
	var or, os, ot, ou int64
	var ov, ow, bf, ox, oy, ed, ee, S, ef, eg, bg, bh, g, u, h, eh float64
	var oz, oA, oB, ei, ej, oC, oD, oE, ek, bi, el, C, oF, oG, v, oH float64
	var oI, em, bj, en, oJ, D, eo, bk, ep, eq, w, oK, E, er, bl, es float64
	var et, x, oL, F, eu, bm, ev, ew, y, oM, oN, ex, bn, oO, oP, oQ float64
	var bo, bp, T, ey, U, oR, G, oS, oT, ez, eA, oU, oV, eB, eC, oW float64
	var aM, z, oX, oY, k, oZ, o0, eD, eE, o1, bq, V, W, X, o2, o3 float64
	var o4, eF, eG float64
	_, _, _, _, _, _ = fs, fB, f0, f2, gB, gD
	eH = m.G0
	b = eH - 6000
	m.G0 = b
	if 33030144 <= uint32(b+3920) {
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(eI-(b+3920)) < 131073 {
		goto p
	}
	Fn8678(m, b+3920)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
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
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a0 == c {
		goto q
	}
	ov = *(*float64)(unsafe.Add(a, uint32(l4)))
	br = base.I32_trunc_sat_f64_u(ov)
	if a0 != 7 {
		goto S
	}
	if br == 0 {
		goto q
	}
S:
	if base.I32_wrap_i64(a0) != 72 {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	eK = *(*int32)(unsafe.Add(a, uint32(bs+br)))
	d = bs
	bf = base.F64_convert_i32_u(eK)
	a1 = 1
U:
	Y = d + l1
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+304)))
	ox = *(*float64)(unsafe.Add(a, uint32(Y)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = ox
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c0
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hD
	H = b + 3440
	Z = b + 2968
	eN = m.G0
	i = eN - 48
	m.G0 = i
	bt = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bt == 6 {
		goto V
	}
	if bt != 33 {
		goto W
	}
	hE = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hF
	Fn8721(m, i+32, i+16)
	a = m.M
	hG = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = hH
	Fn8779(m, H, i)
	a = m.M
r:
	m.G0 = i + 48
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(c1+-1) {
		goto X
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) == 1 {
		goto s
	}
t:
	Fn10017(m, 42, 243456)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	Fn10017(m, 42, 96968)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	hA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = hB
	Fn9872(m, b+5984, b+2984)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	ow = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	d = eM
	bf = ow
	a1 = hC
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	oy = *(*float64)(unsafe.Add(a, uint32(Z)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+base.I32_trunc_sat_f64_u(oy))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(int32(uint32(eQ)>>4) & 1)
	goto r
W:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	goto r
s:
	Fn9120(m, b+3872, 4)
	a = m.M
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hL
	Fn10157(m, b+3856, b+2936, 376, 3745536)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hP
	Fn9306(m, b+5984, b+2920, b+2904)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c3 = c2 + -1
	if 3 < uint64(c3) {
		goto l
	}
	switch base.I32_wrap_i64(c3) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto Y
	}
	c4 = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(c4) {
		goto Z
	}
	c5 = c4
aa:
	a2 = c5
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = a2
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c7
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c7
	Fn9895(m, b+3904, b+2888, b+2872, b+2856, 1, b+3432)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aa = 0
	bu = 2
	bv = Fn10106(m, aa, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bv))) = aa
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(bv)
	bw = Fn10106(m, aa, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bw))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c8
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = r
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = A
	ef = base.F64_convert_i32_u(bw)
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = ef
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	eg = float64(0)
	bg = ef
	a3 = r
	bh = eg
	g = eg
v:
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c9
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hU
	da = 4687712299685773312
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c9
	Fn9879(m, b+3712, b+2840, b+2824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = 0
	db = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(db) {
		goto ab
	}
	a4 = db
ac:
	if a4 == 0 {
		goto ad
	}
	a5 = a4
ae:
	u = bg
	f = a3
	h = bh
	eh = float64(0)
	a6 = 1
af:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hW
	Fn10157(m, b+3888, b+2808, 125312, 3745680)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	if hX != 1 {
		goto w
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if hY != 1 {
		goto w
	}
	oz = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	oA = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	if base.F64_lt(oz, oA) != 0 {
		goto x
	}
ag:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if n8 != 1 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_add(o4, float64(1))
ai:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+3896))
	if hr == 0 {
		goto aj
	}
	eF = base.F64_add(g, float64(1))
	od = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = og
	Fn9166(m, b+5984, b+2728, 125312, b+2712, 3746256, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ok
	Fn10157(m, b+5984, b+2696, 125312, 3745608)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ec
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = bf
	if ec != 1 {
		goto y
	}
	if a1 != 1 {
		goto y
	}
	if base.F64_lt(eG, bf) != 0 {
		bg = u
		a3 = f
		bh = h
		g = eF
		goto v
	}
ak:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hw == 0 {
		goto al
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = os
	Fn10004(m, l0, b+2648, b+2632)
	a = m.M
am:
	m.G0 = b + 6000
	return
X:
	if c1 == 0 {
		goto t
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hJ
	eR = Fn10003(m, b+2952)
	a = m.M
	if eR == 0 {
		goto t
	}
	goto s
l:
	a2 = c2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto u
Y:
	if base.F64_ge(S, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto l
	}
an:
	hQ = Fn9997(m, S)
	a = m.M
	a2 = hQ
	goto u
Z:
	c5 = 9221120237041090560
	goto aa
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	a4 = 9221120237041090560
	goto ac
ad:
	a5 = -2243003720663040
	goto ae
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h4
	Fn7828(m, b+3872, l1, b+2616)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h6
	Fn7829(m, b+3856, b+2600)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if a6&4294967167 != 67 {
		goto ap
	}
	if dc&4294967167 != 67 {
		goto m
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ia
	Fn10122(m, b+3680, b+2552, b+2536)
	a = m.M
z:
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = in
	Fn7830(m, b+5984, l1, b+2520, b+2504)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if 1 < uint64(dd+-1) {
		goto aq
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) != 1 {
		goto n
	}
ar:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i8
	Fn7828(m, b+3872, l1, b+2472)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ja
	Fn7829(m, b+3584, b+2456)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	fs = base.B2i32(s&4294967295 != 4)
	if s&4294967295 != 4 {
		goto as
	}
	dr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dr
	ds = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ds
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ds
	Fn9070(m, b+5984, 6, b+2424, b+2408)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = je
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	w = oJ
at:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto A
	}
	bZ = base.I32_trunc_sat_f64_s(w)
au:
	if s&4294967295 != 4 {
		goto av
	}
	dt = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dt
	du = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = du
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = du
	Fn9070(m, b+5984, 6, b+2376, b+2360)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = jk
	oK = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	x = oK
aw:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto B
	}
	b5 = base.I32_trunc_sat_f64_s(x)
ax:
	if s&4294967295 != 4 {
		goto ay
	}
	dv = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dv
	dw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = dw
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dw
	Fn9070(m, b+5984, 6, b+2328, b+2312)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = jq
	oL = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	y = oL
az:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto C
	}
	cb = base.I32_trunc_sat_f64_s(y)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 7
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a7
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = jt
	oM = *(*float64)(unsafe.Add(a, uint32(Y)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = oM
	if bZ == 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = h
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = f
	Fn7828(m, b+3856, l1, b+2296)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jx
	Fn7829(m, b+3680, b+2280)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = base.B2i32(f != 1)
	if f != 1 {
		goto D
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if jy != 1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	oN = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_add(h, oN)
aC:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jE
	Fn7828(m, b+3872, l1, b+2232)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jG
	Fn7829(m, b+3856, b+2216)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = f
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	ex = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if f != 1 {
		goto aD
	}
	if dx != 1 {
		goto c
	}
	if base.F64_eq(h, ex) != 0 {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = 0
	ci = 1
aE:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if jR != 1 {
		goto E
	}
	if ci == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	oO = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	oP = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_add(oO, oP)
aF:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	fP = 6
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[105]))))
	aR = cj * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[106])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[107])))
	if uint32(fQ) <= uint32(ag) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[106]))) = ag + ck
	fR = *(*int32)(unsafe.Add(a, _consts[108]))
	fS = 72
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(ag)>>4)))) = uint8(fS)
	j = ag
aH:
	cl = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = fU + j
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl
	cm = d + j
	*(*int32)(unsafe.Add(a, uint32(cm))) = 1
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = a5
	bo = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if aJ&-129 != 67 {
		goto aI
	}
	ai = -32
aJ:
	fV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	if fV != base.I32_trunc_sat_f64_u(bo) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[110]))) = 0
aK:
	cn = ai + 4
	if cn != 0 {
		ai = cn
		goto aJ
	}
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+3304)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aJ
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jX
	Fn10112(m, j, 1, b+2104)
	a = m.M
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aK
	Fn10112(m, j, 2, b+2088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aK
	Fn10112(m, j, 3, b+2072)
	a = m.M
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jZ
	Fn10112(m, j, 4, b+2056)
	a = m.M
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = j1
	Fn10112(m, j, 5, b+2040)
	a = m.M
	co = j
	a8 = jW
	bp = oQ
	T = bo
	O = aJ
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(co)
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	if cb != 0 {
		goto aM
	}
	ey = float64(0)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = ey
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j6
	Fn9166(m, b+5984, b+1976, 217728, b+1960, 3745896, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = j8
	if b5 == 0 {
		goto aO
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	P = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	if P&-129 != 67 {
		goto aP
	}
	aj = -32
aQ:
	fX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	if fX != base.I32_trunc_sat_f64_u(U) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[110]))) = 0
aR:
	cp = aj + 4
	if cp != 0 {
		aj = cp
		goto aQ
	}
aP:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kc
	Fn7828(m, b+3872, l1, b+1944)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ke
	Fn7829(m, b+3856, b+1928)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	L = base.I32_wrap_i64(P)
	f0 = base.B2i32(L&-129 != 67)
	if L&-129 != 67 {
		goto F
	}
	if dA&4294967167 != 67 {
		goto F
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ki
	Fn10122(m, b+5984, b+1880, b+1864)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = kk
G:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = kr
	l = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = l
	G = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	f2 = base.B2i32(l&-129 != 67)
	if l&-129 != 67 {
		goto aS
	}
	ak = -32
aT:
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	if f3 != base.I32_trunc_sat_f64_u(G) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[110]))) = 0
aU:
	cq = ak + 4
	if cq != 0 {
		ak = cq
		goto aT
	}
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = P
	if P != 1 {
		goto aV
	}
	if l != 1 {
		goto d
	}
	if base.F64_eq(U, G) != 0 {
		goto h
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = 0
	cs = 1
aW:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kF
	Fn7828(m, b+3680, l1, b+1784)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = kH
	Fn7829(m, b+3664, b+1768)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if kI != 1 {
		goto H
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if kJ != 1 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	oS = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	oT = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_add(oS, oT)
aX:
	if cs != 0 {
		goto b
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if dC != 1 {
		goto aY
	}
	if dB != 1 {
		goto b
	}
	if base.F64_eq(ez, eA) != 0 {
		goto i
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = 0
aZ:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k1
	Fn7828(m, b+3680, l1, b+1656)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = k3
	Fn7829(m, b+3664, b+1640)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if k4 != 1 {
		goto I
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if k5 != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 1
	oU = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	oV = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_add(oU, oV)
a0:
	ge = 3
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[105]))))
	aT = cu * 12
	al = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[106])))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[107])))
	if uint32(gf) <= uint32(al) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[106]))) = al + cv
	gg = *(*int32)(unsafe.Add(a, _consts[108]))
	gh = 72
	*(*uint8)(unsafe.Add(a, uint32(gg+int32(uint32(al)>>4)))) = uint8(gh)
	o = al
a2:
	cw = 0
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	am = gj + o
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = cw
	if l&-129 != 67 {
		goto a3
	}
	an = -32
a4:
	gk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	if gk != base.I32_trunc_sat_f64_u(G) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110]))) = 0
a5:
	cx = an + 4
	if cx != 0 {
		an = cx
		goto a4
	}
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+3208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = l
	la = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = la
	Fn10112(m, o, 0, b+1592)
	a = m.M
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lc
	Fn10112(m, o, 1, b+1576)
	a = m.M
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = le
	Fn10112(m, o, 2, b+1560)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(o)
aO:
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = li
	Fn9166(m, b+5984, b+1544, 435960, b+1528, 3745968, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lo
	Fn7830(m, b+5984, l1, b+1512, b+1496)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if 1 < uint64(dD+-1) {
		goto a6
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) == 1 {
		goto J
	}
e:
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = np
	Fn9166(m, b+5984, b+648, 430656, b+632, 3746184, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nr
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	hb = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(o1))+12))
	if hb == 0 {
		goto a7
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dR
	dS = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dS
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dT
	Fn9303(m, b+5984, b+616, b+600, -378767545)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dU
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nv
	Fn9870(m, b+5984, b+584, b+568, b+552)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nx
a8:
	bq = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	hf = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bq))+12))
	if hf == 0 {
		goto a9
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dY
	dZ = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dZ
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	Fn9303(m, b+5984, b+488, b+472, -378767545)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d1
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nI
	Fn9870(m, b+5984, b+456, b+440, b+424)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nK
	V = bq
	Q = a8
	W = bp
	X = T
	R = O
j:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nT
	Fn10157(m, b+5984, b+104, 125312, 3745752)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	Fn9067(m, b+5984, b+88)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = be
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = d6
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = be
	if base.I32_wrap_i64(be) != 4 {
		goto ba
	}
	d7 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d7
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	Fn9085(m, b+5984, b+72)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d9
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = nW
	cZ = base.B2i32(d9 == 1)
bb:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if nX != 1 {
		goto K
	}
	if cZ == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_add(o2, o3)
bc:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if hn == 0 {
		goto ao
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n5
	Fn9166(m, b+3616, b+24, 125312, b+8, 3745824, 1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	u = V
	f = Q
	h = W
	eh = X
	a6 = R
	goto af
w:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h2
	eX = Fn10149(m, b+2792, b+2776)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX != -1 {
		goto ag
	}
	goto x
m:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ie
	Fn9559(m, b+5984, b+2584, b+2568)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ih
	goto z
ap:
	if a6 != 1 {
		goto m
	}
	if dc != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	oB = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_add(eh, oB)
	goto z
n:
	e4 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(u))+12))
	if e4 == 0 {
		goto bd
	}
	de = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = de
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = df
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = df
	Fn9303(m, b+5984, b+360, b+344, 394662465)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dg
	is = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = it
	Fn9881(m, b+5984, b+328, b+312)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = iv
be:
	di = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = di
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = g
	I = base.I32_wrap_i64(di)
	if I == 72 {
		goto bf
	}
	if I == 81 {
		goto bg
	}
	if I != 0 {
		goto bh
	}
	Fn10017(m, 42, 96824)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if dd == 0 {
		goto n
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ip
	e3 = Fn10003(m, b+2488)
	a = m.M
	if e3 != 0 {
		goto ar
	}
	goto n
bd:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ix
	Fn8734(m, b+5984, b+296)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = iz
	goto be
o:
	C = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	B = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if B&-129 != 67 {
		goto bi
	}
	ac = -32
bj:
	fg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[109])))
	if fg != base.I32_trunc_sat_f64_u(C) {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[110]))) = 0
bk:
	bI = ac + 4
	if bI != 0 {
		ac = bI
		goto bj
	}
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = C
	if I == 81 {
		goto bl
	}
	if I != 72 {
		goto bm
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iQ
	oF = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	Fn10112(m, base.I32_trunc_sat_f64_u(oF), 3, b+168)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dn
	V = u
	Q = f
	W = h
	X = C
	R = B
	goto j
bh:
	dl = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dl
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = dm
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dm
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iM
	Fn9292(m, b+5984, b+248, b+232, b+216)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = iO
	goto o
bg:
	oD = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	bx = d + base.I32_trunc_sat_f64_u(oD)
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by != -1 {
		bF = by
		goto bn
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iE
	aN = b + 280
	e9 = 0
	fa = m.G0
	J = fa - 16
	m.G0 = J
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	oE = *(*float64)(unsafe.Add(a, uint32(aN)))
	bA = bz + base.I32_trunc_sat_f64_u(oE)
	fb = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(fb-fc+bz)))
	if fd&2147483647 == 2147483646 {
		bE = e9
		goto bo
	}
	iF = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(J))) = iG
	bB = Fn9061(m, J)
	a = m.M
	bC = 0
	if bC < bB {
		goto bp
	}
	bD = bC
bq:
	bE = bD
bo:
	m.G0 = J + 16
	bF = bE
bn:
	if uint32(bF) < 3 {
		goto br
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
		goto bs
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bG = 0
		goto bt
	}
	ek = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ek)), g)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto bu
	}
	el = bi
bv:
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(el))
bt:
	bH = bG
bs:
	*(*uint8)(unsafe.Add(a, uint32(d+fe+6))) = uint8(bH)
br:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = iI
	goto o
bf:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iC
	oC = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	Fn10112(m, base.I32_trunc_sat_f64_u(oC), 2, b+264)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dj
	goto o
bp:
	bD = bB
	goto bq
bu:
	el = base.F64_add(bi, ek)
	goto bv
bm:
	dp = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dp
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dq
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dq
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i4
	Fn9292(m, b+5984, b+152, b+136, b+120)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = i6
	V = u
	Q = f
	W = h
	X = C
	R = B
	goto j
bl:
	if B == 1 {
		v = C
		goto bw
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+3880))
	if fh != 1 {
		goto bx
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = iS
by:
	oG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	v = oG
bw:
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	bJ = d + base.I32_trunc_sat_f64_u(oH)
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != -1 {
		bR = bK
		goto bz
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iW
	aO = b + 184
	fj = 0
	fk = m.G0
	K = fk - 16
	m.G0 = K
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	oI = *(*float64)(unsafe.Add(a, uint32(aO)))
	bM = bL + base.I32_trunc_sat_f64_u(oI)
	fl = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(fl-fm+bL)))
	if fn&2147483647 == 2147483646 {
		bQ = fj
		goto bA
	}
	iX = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(K))) = iY
	bN = Fn9061(m, K)
	a = m.M
	bO = 0
	if bO < bN {
		goto bB
	}
	bP = bO
bC:
	bQ = bP
bA:
	m.G0 = K + 16
	bR = bQ
bz:
	if uint32(bR) < 4 {
		goto bD
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bE
	}
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bF:
	*(*uint8)(unsafe.Add(a, uint32(d+fo+7))) = uint8(bT)
bD:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = i0
	V = u
	Q = f
	W = h
	X = C
	R = B
	goto j
bx:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iU
	Fn9062(m, b+5984, b+200)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto by
bB:
	bP = bN
	goto bC
bE:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		bS = 0
		goto bG
	}
	em = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), em)), v)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto bH
	}
	en = bj
bI:
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(en))
bG:
	bT = bS
	goto bF
bH:
	en = base.F64_add(bj, em)
	goto bI
as:
	if s == 1 {
		bU = b + 3584
		goto bJ
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jg
	Fn9067(m, b+5984, b+2440)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bU = b + 5984
bJ:
	D = *(*float64)(unsafe.Add(a, uint32(bU)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto bK
	}
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	eq = base.F64_convert_i32_u(bW & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = eq
	w = eq
	goto at
bK:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		bV = 0
		goto bM
	}
	eo = float64(4.294967296e+09)
	bk = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), eo)), D)
	if base.F64_lt(bk, float64(0)) != 0 {
		goto bN
	}
	ep = bk
bO:
	bV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ep))
bM:
	bW = bV
	goto bL
bN:
	ep = base.F64_add(bk, eo)
	goto bO
A:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bP
	}
	bX = 2147483647
bQ:
	if base.F64_ne(w, w) != 0 {
		goto bR
	}
	bY = bX
bS:
	bZ = bY
	goto au
bP:
	bX = -2147483648
	goto bQ
bR:
	bY = 0
	goto bS
av:
	if s == 1 {
		b0 = b + 3584
		goto bT
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jm
	Fn9067(m, b+5984, b+2392)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	b0 = b + 5984
bT:
	E = *(*float64)(unsafe.Add(a, uint32(b0)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bU
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	et = base.F64_convert_i32_u(b2 & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = et
	x = et
	goto aw
bU:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		b1 = 0
		goto bW
	}
	er = float64(4.294967296e+09)
	bl = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), er)), E)
	if base.F64_lt(bl, float64(0)) != 0 {
		goto bX
	}
	es = bl
bY:
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(es))
bW:
	b2 = b1
	goto bV
bX:
	es = base.F64_add(bl, er)
	goto bY
B:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bZ
	}
	b3 = 2147483647
b0:
	if base.F64_ne(x, x) != 0 {
		goto b1
	}
	b4 = b3
b2:
	b5 = b4
	goto ax
bZ:
	b3 = -2147483648
	goto b0
b1:
	b4 = 0
	goto b2
ay:
	if s == 1 {
		b6 = b + 3584
		goto b3
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = js
	Fn9067(m, b+5984, b+2344)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	b6 = b + 5984
b3:
	F = *(*float64)(unsafe.Add(a, uint32(b6)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto b4
	}
	b8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	ew = base.F64_convert_i32_u(b8 & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ew
	y = ew
	goto az
b4:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		b7 = 0
		goto b6
	}
	eu = float64(4.294967296e+09)
	bm = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), eu)), F)
	if base.F64_lt(bm, float64(0)) != 0 {
		goto b7
	}
	ev = bm
b8:
	b7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ev))
b6:
	b8 = b7
	goto b5
b7:
	ev = base.F64_add(bm, eu)
	goto b8
C:
	if base.F64_lt(y, float64(0)) != 0 {
		goto b9
	}
	b9 = 2147483647
ca:
	if base.F64_ne(y, y) != 0 {
		goto cb
	}
	ca = b9
cc:
	cb = ca
	goto aA
b9:
	b9 = -2147483648
	goto ca
cb:
	ca = 0
	goto cc
g:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dy
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = jQ
	ci = base.B2i32(dy == 1)
	goto aE
aB:
	fH = 4
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[105]))))
	aQ = cd * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[106])))
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107])))
	if uint32(fI) <= uint32(ad) {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[106]))) = ad + ce
	fJ = *(*int32)(unsafe.Add(a, _consts[108]))
	fK = 72
	*(*uint8)(unsafe.Add(a, uint32(fJ+int32(uint32(ad)>>4)))) = uint8(fK)
	n = ad
ce:
	cf = 0
	fM = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = fM + n
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	cg = d + n
	*(*int32)(unsafe.Add(a, uint32(cg))) = 1
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = a5
	bn = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if aG&-129 != 67 {
		goto cf
	}
	af = -32
cg:
	fN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	if fN != base.I32_trunc_sat_f64_u(bn) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[110]))) = 0
ch:
	ch = af + 4
	if ch != 0 {
		af = ch
		goto cg
	}
cf:
	*(*float64)(unsafe.Add(a, uint32(b)+3256)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aG
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jP
	Fn10112(m, n, 1, b+2024)
	a = m.M
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aH
	Fn10112(m, n, 2, b+2008)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aH
	Fn10112(m, n, 3, b+1992)
	a = m.M
	co = n
	a8 = f
	bp = h
	T = bn
	O = aG
	goto aL
D:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jC
	Fn9558(m, b+3520, b+2264, b+2248)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto aC
aD:
	cc = base.I32_wrap_i64(dx)
	aP = base.I32_wrap_i64(f)
	if aP&-129 != 67 {
		goto ci
	}
	if cc&-129 == 67 {
		goto cj
	}
ci:
	if aP != cc {
		goto c
	}
	if aP != 4 {
		goto ck
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jK
	fF = Fn10146(m, b+2200, b+2184)
	a = m.M
	if fF == 0 {
		goto g
	}
	goto c
ck:
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(ex) {
		goto g
	}
	goto c
cj:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jO
	fG = Fn10130(m, b+2168, b+2152)
	a = m.M
	if fG == 0 {
		goto c
	}
	goto g
cd:
	fL = Fn10019(m, ce, 72)
	a = m.M
	n = fL
	goto ce
E:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jV
	Fn9558(m, b+3808, b+2136, b+2120)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto aF
aG:
	fT = Fn10019(m, ck, 72)
	a = m.M
	j = fT
	goto aH
aM:
	ey = float64(1)
	goto aN
h:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kB
	cs = 0
	goto aW
F:
	if P != 1 {
		goto cl
	}
	if dA == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
		oR = *(*float64)(unsafe.Add(a, uint32(b)+3856))
		*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_add(U, oR)
		goto G
	}
cl:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ko
	Fn9559(m, b+5984, b+1912, b+1896)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = kq
	goto G
aV:
	cr = base.I32_wrap_i64(l)
	if L&-129 != 67 {
		goto cm
	}
	if cr&-129 == 67 {
		goto cn
	}
cm:
	if L != cr {
		goto d
	}
	if L != 4 {
		goto co
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = kv
	f4 = Fn10146(m, b+1848, b+1832)
	a = m.M
	if f4 == 0 {
		goto h
	}
	goto d
co:
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(G) {
		goto h
	}
	goto d
cn:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kz
	f5 = Fn10130(m, b+1816, b+1800)
	a = m.M
	if f5 == 0 {
		goto d
	}
	goto h
H:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kN
	Fn9558(m, b+3776, b+1752, b+1736)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto aX
i:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kX
	goto aZ
aY:
	ct = base.I32_wrap_i64(dB)
	aS = base.I32_wrap_i64(dC)
	if aS&-129 != 67 {
		goto cp
	}
	if ct&-129 == 67 {
		goto cq
	}
cp:
	if aS != ct {
		goto b
	}
	if aS != 4 {
		goto cr
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kR
	f9 = Fn10146(m, b+1720, b+1704)
	a = m.M
	if f9 == 0 {
		goto i
	}
	goto b
cr:
	if base.I32_trunc_sat_f64_u(ez) == base.I32_trunc_sat_f64_u(eA) {
		goto i
	}
	goto b
cq:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kV
	ga = Fn10130(m, b+1688, b+1672)
	a = m.M
	if ga == 0 {
		goto b
	}
	goto i
I:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = k9
	Fn9558(m, b+3760, b+1624, b+1608)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto a0
a1:
	gi = Fn10019(m, cv, 72)
	a = m.M
	o = gi
	goto a2
J:
	cy = 0
	cz = Fn10106(m, cy, 2)
	a = m.M
	cA = d + cz
	*(*int32)(unsafe.Add(a, uint32(cA))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(cz)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = g
	if O&-129 != 67 {
		goto cs
	}
	ao = -32
ct:
	gp = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[109])))
	if gp != base.I32_trunc_sat_f64_u(T) {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[110]))) = 0
cu:
	cB = ao + 4
	if cB != 0 {
		ao = cB
		goto ct
	}
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = T
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ls
	Fn7828(m, b+3872, l1, b+1464)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lu
	Fn7829(m, b+3488, b+1448)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dE
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = lv
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = -4616189618054758400
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = dG
	if dF != dG {
		goto cv
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	if base.F64_lt(oW, float64(-1)) != 0 {
		goto M
	}
cw:
	az = 0
	cU = 2
	aY = Fn10106(m, az, cU)
	a = m.M
	aZ = Fn10106(m, az, cU)
	a = m.M
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mZ
	Fn10109(m, aZ, az, b+1400)
	a = m.M
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(d+aZ))) = cV
	*(*float64)(unsafe.Add(a, uint32(b)+3112)) = base.F64_convert_i32_u(aZ)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bb
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = m0
	Fn10112(m, aY, az, b+1384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aY))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(aY)
N:
	g4 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if g4 == 0 {
		goto cx
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dM
	Fn10157(m, b+5984, b+1272, 111680, 3746112)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bc
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = m4
	Fn9870(m, b+5984, b+1256, b+1240, b+1224)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = m6
cy:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nj
	Fn7830(m, b+5984, l1, b+1160, b+1144)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if 1 < uint64(dP+-1) {
		goto cz
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) == 1 {
		goto L
	}
	goto e
a6:
	if dD == 0 {
		goto e
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lq
	gn = Fn10003(m, b+1480)
	a = m.M
	if gn == 0 {
		goto e
	}
	goto J
M:
	cC = 0
	cD = 2
	aU = Fn10106(m, cC, cD)
	a = m.M
	aV = Fn10106(m, cC, cD)
	a = m.M
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lB
	Fn7828(m, b+3856, l1, b+1368)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lD
	Fn7829(m, b+3192, b+1352)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lF
	cE = 0
	Fn10112(m, aV, cE, b+1336)
	a = m.M
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(d+aV))) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+3176)) = base.F64_convert_i32_u(aV)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a9
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lG
	Fn10112(m, aU, cE, b+1320)
	a = m.M
	cG = d + aU
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(aU)
	t = 1
	aM = float64(-1)
	z = g
cA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aM
	dH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = dH
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if lH != dH {
		goto cB
	}
	oX = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	if base.F64_gt(aM, oX) == 0 {
		goto N
	}
cC:
	if t&-129 != 67 {
		goto cD
	}
	ap = -32
cE:
	gy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	if gy != base.I32_trunc_sat_f64_u(z) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[110]))) = 0
cF:
	cH = ap + 4
	if cH != 0 {
		ap = cH
		goto cE
	}
cD:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lN
	Fn7828(m, b+3856, l1, b+1112)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lP
	Fn7829(m, b+3680, b+1096)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	N = base.I32_wrap_i64(t)
	gB = base.B2i32(N&-129 != 67)
	if N&-129 != 67 {
		goto O
	}
	if dI&4294967167 != 67 {
		goto O
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lT
	Fn10122(m, b+3664, b+1048, b+1032)
	a = m.M
P:
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = l5
	e = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = e
	k = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	gD = base.B2i32(e&-129 != 67)
	if e&-129 != 67 {
		goto cG
	}
	aq = -32
cH:
	gE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[109])))
	if gE != base.I32_trunc_sat_f64_u(k) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110]))) = 0
cI:
	cI = aq + 4
	if cI != 0 {
		aq = cI
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
cJ:
	cJ = base.I32_wrap_i64(e)
	if N&-129 != 67 {
		goto Q
	}
	if cJ&-129 != 67 {
		goto Q
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l9
	gF = Fn10130(m, b+984, b+968)
	a = m.M
	if gF != 0 {
		goto k
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 0
cK:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mj
	Fn7828(m, b+3664, l1, b+952)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ml
	Fn7829(m, b+3648, b+936)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if mm != 1 {
		goto R
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if mn != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_add(oZ, o0)
cL:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mt
	Fn7828(m, b+3856, l1, b+888)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mv
	Fn7829(m, b+3456, b+872)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if gM == 0 {
		goto cM
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dJ
	Fn10157(m, b+3648, b+856, 111680, 3746040)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mx
	gO = 3
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[105]))))
	aW = cK * 12
	ar = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[106])))
	gP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[107])))
	if uint32(gP) <= uint32(ar) {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[106]))) = ar + cL
	gQ = *(*int32)(unsafe.Add(a, _consts[108]))
	gR = 72
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(ar)>>4)))) = uint8(gR)
	p = ar
cO:
	cM = 0
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	as = gT + p
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = gO
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = cM
	my = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mz
	Fn10109(m, p, 0, b+840)
	a = m.M
	if e&-129 != 67 {
		goto cP
	}
	at = -32
cQ:
	gU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	if gU != base.I32_trunc_sat_f64_u(k) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[110]))) = 0
cR:
	cN = at + 4
	if cN != 0 {
		at = cN
		goto cQ
	}
cP:
	*(*float64)(unsafe.Add(a, uint32(b)+3160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mA
	Fn10112(m, p, 1, b+824)
	a = m.M
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mC
	Fn10112(m, p, 2, b+808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(p)
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dL
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mH
	Fn9870(m, b+5984, b+792, b+776, b+760)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = mJ
cS:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = mX
	t = e
	aM = base.F64_add(aM, float64(-1))
	z = k
	goto cA
cv:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lz
	gs = Fn10149(m, b+1432, b+1416)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != -1 {
		goto cw
	}
	goto M
cB:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lL
	gw = Fn10149(m, b+1304, b+1288)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw != 1 {
		goto N
	}
	goto cC
O:
	if t != 1 {
		goto cT
	}
	if dI == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
		oY = *(*float64)(unsafe.Add(a, uint32(b)+3680))
		*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_add(z, oY)
		goto P
	}
cT:
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lX
	Fn9559(m, b+5984, b+1080, b+1064)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = lZ
	goto P
k:
	me = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = mf
	goto cK
cG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = e
	if e != 1 {
		goto cJ
	}
	if t != 1 {
		goto f
	}
	if base.F64_eq(k, z) != 0 {
		goto k
	}
	goto f
Q:
	if cJ != N {
		goto f
	}
	if N != 4 {
		goto cU
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = md
	gG = Fn10146(m, b+1016, b+1000)
	a = m.M
	if gG != 0 {
		goto f
	}
	goto k
cU:
	if base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(z) {
		goto k
	}
	goto f
R:
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mr
	Fn9558(m, b+3728, b+920, b+904)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto cL
cM:
	gW = 3
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO<<1)+uint32(_consts[105]))))
	aX = cO * 12
	au = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[106])))
	gX = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[107])))
	if uint32(gX) <= uint32(au) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[106]))) = au + cP
	gY = *(*int32)(unsafe.Add(a, _consts[108]))
	gZ = 72
	*(*uint8)(unsafe.Add(a, uint32(gY+int32(uint32(au)>>4)))) = uint8(gZ)
	q = au
cW:
	cQ = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = g1 + q
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = cQ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mL
	Fn10109(m, q, 0, b+744)
	a = m.M
	if e&-129 != 67 {
		goto cX
	}
	aw = -32
cY:
	g2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[109])))
	if g2 != base.I32_trunc_sat_f64_u(k) {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[110]))) = 0
cZ:
	cR = aw + 4
	if cR != 0 {
		aw = cR
		goto cY
	}
cX:
	*(*float64)(unsafe.Add(a, uint32(b)+3144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mM
	cS = 1
	Fn10112(m, q, cS, b+728)
	a = m.M
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mO
	Fn10112(m, q, 2, b+712)
	a = m.M
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(q)
	ax = Fn10049(m, ab, 72)
	a = m.M
	ay = d + ax
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax + 16
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cT
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mQ
	Fn10109(m, ax, cT, b+696)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+3128)) = base.F64_convert_i32_u(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mT
	Fn9301(m, b+5984, b+680, b+664)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = mV
	goto cS
cN:
	gS = Fn10019(m, cL, 72)
	a = m.M
	p = gS
	goto cO
cV:
	g0 = Fn10019(m, cP, 72)
	a = m.M
	q = g0
	goto cW
cx:
	aA = Fn10049(m, ab, 72)
	a = m.M
	aB = d + aA
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA + 16
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = cW
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = m8
	Fn10109(m, aA, cW, b+1208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3096)) = base.F64_convert_i32_u(aA)
	dO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dO
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = nb
	Fn9301(m, b+5984, b+1192, b+1176)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = nd
	goto cy
cz:
	if dP == 0 {
		goto e
	}
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nl
	g9 = Fn10003(m, b+1128)
	a = m.M
	if g9 != 0 {
		goto L
	}
	goto e
a7:
	aC = Fn10049(m, ab, 72)
	a = m.M
	aD = d + aC
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC + 16
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = cX
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nz
	Fn10109(m, aC, cX, b+536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = base.F64_convert_i32_u(aC)
	dW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dW
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nC
	Fn9301(m, b+5984, b+520, b+504)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nE
	goto a8
a9:
	aE = Fn10049(m, ab, 72)
	a = m.M
	aF = d + aE
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aE + 16
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = cY
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nM
	Fn10109(m, aE, cY, b+408)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3032)) = base.F64_convert_i32_u(aE)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d3
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nP
	Fn9301(m, b+5984, b+392, b+376)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nR
	V = bq
	Q = a8
	W = bp
	X = T
	R = O
	goto j
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = 4607182418800017408
	cZ = 1
	goto bb
K:
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n1
	Fn9558(m, b+3632, b+56, b+40)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto bc
ah:
	ea = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ea
	eb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eb
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = eb
	Fn9558(m, b+5984, b+2760, b+2744)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = oc
	goto ai
y:
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = oo
	hu = Fn10149(m, b+2680, b+2664)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == -1 {
		bg = u
		a3 = f
		bh = h
		g = eF
		goto v
	}
	goto ak
al:
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ou
	goto am
}
