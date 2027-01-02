package p85

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p84"
	"unsafe"
)

func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d5, b, d6, d7, c, i, e, d8, d9, ea, eb, ec, aE, aF, aG, aH int32
	var j, ed, aI, ee, ef, eg, aJ, aK, aL, aM, k, eh, aN, ei, ej, ek int32
	var G, H, aO, aP, el, em, aQ, aR, aS, aT, l, en, aU, eo, ep, eq int32
	var ad, aV, er, es, aW, aX, aY, aZ, et, eu, ev, ew, a0, a1, ex, ey int32
	var ez, eA, ae, eB, eC, a2, a3, af, eD, eE, eF, eG, a4, eH, a5, a6 int32
	var a7, I, a8, a9, ag, eI, eJ, eK, ba, bb, v, eL, bc, eM, eN, eO int32
	var eP, eQ, bd, be, w, eR, bf, eS, eT, eU, bg, bh, eV, bi, n, eW int32
	var bj, eX, eY, eZ, e0, e1, e2, e3, J, K, bk, e4, e5, e6, e7, e8 int32
	var e9, bl, bm, ah, fa, fb, B, bn, ai, bo, f, bp, fc, fd, fe, aj int32
	var ff, fg, fh, bq, br, fi, fj, bs, bt, fk, fl, bu, bv, fm, fn, fo int32
	var fp, bw, ak, g, bx, fq, fr, fs, al, ft, fu, fv, by, bz, fw, fx int32
	var fy, C, x, fz, fA, bA, fB, fC, bB, bC, fD, fE, fF, bD, am, bE int32
	var y, fG, bF, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, L, N, bG, f2, bH, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, D, o, gi, gj int32
	var bI, bJ, gk, an, gl, ao, O, gm, gn, gp, gq, gr, bK, bL, bM, gs int32
	var gt, gu, gv, ap, bN, p, bO, aq, gw, gx, gy, gz, gA, gB, gC, bP int32
	var ar, bQ, z, gD, bR, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, bS int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, P, Q, bT int32
	var g1, g2, g3, h int32
	var d, bU, g4, g5, bV, bW, g6, g7, bX, g8, bY, bZ, g9, ha, hb, hc int64
	var hd, b0, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, b1, hq int64
	var hr, hs, ht, hu, b2, hv, hw, hx, b3, b4, hy, hz, hA, hB, hC, b5 int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, b6 int64
	var hS, as, hT, hU, hV, b7, hW, hX, hY, hZ, b8, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, id, b9, ca, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, iq, ir, is, E, cb, F, it, iu, iv, iw int64
	var ix, iy, cc, iz, iA, iB, iC, iD, cd, iE, iF, iG, ce, cf, R, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, cg, iQ, iR, iS, S, iT, iU, iV int64
	var iW, iX, iY, iZ, i0, ch, ci, i1, i2, i3, i4, i5, i6, cj, i7, i8 int64
	var i9, ck, cl, ja, jb, jc, jd, je, jf, cm, jg, jh, cn, co, q, ji int64
	var jj, r, cp, cq, jk, jl, jm, jn, jo, cr, jp, at, jq, jr, js, cs int64
	var jt, ju, jv, jw, jx, jy, jz, jA, ct, cu, jB, cv, jC, jD, jE, jF int64
	var s, jG, jH, jI, jJ, t, cw, cx, jK, jL, jM, jN, jO, cy, cz, jP int64
	var cA, jQ, jR, jS, cB, cC, cD, jT, au, cE, cF, cG, cH, jU, jV, jW int64
	var jX, jY, jZ, av, j0, cI, j1, cJ, cK, aw, ax, cL, cM, j2, j3, j4 int64
	var cN, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, cO, kg, kh, ki int64
	var kj, kk, kl, km, cP, cQ, cR, cS, T, kn, U, ko, kp, kq, kr, cT int64
	var cU, cV, cW, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int64
	var kF, V, kG, W, kH, kI, kJ, kK, kL, kM, cX, cY, cZ, c0, kN, kO int64
	var kP, kQ, kR, kS, kT, kU, c1, kV, kW, kX, kY, kZ, c2, k0, k1, k2 int64
	var k3, k4, c3, k5, k6, k7, X, k8, Y, k9, la, lb, lc, ld, le, c4 int64
	var c5, c6, c7, lf, lg, lh, li, lj, lk, c8, c9, ll, da, lm, db, dc int64
	var dd, ln, ay, de, df, dg, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, dh, lC, lD, lE, lF, lG, lH, az, aA, di, dj, u int64
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var dk, dl, lY, dm, lZ, l4, l5, l6, l7, l8, dn, l9, ma, mb, mc, md int64
	var me, mf, mg, mh, mi, mj, do, mk, ml, mm, mn, mo, dp, mp, mq, mr int64
	var ms, mt, mu, mv, dq, dr, ds, dt, Z, mw, aa, mx, my, mz, mA, du int64
	var dv, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int64
	var mQ, ab, mR, ac, mS, mT, mU, mV, mW, mX, dw, dx, dy, dz, mY, mZ int64
	var m0, m1, m2, m3, m4, m5, dA, m6, m7, m8, m9, na, nb, nc int64
	var nd, ne, nf, dB, ng, nh, dC, ni, nj, dD, nk, nl, nm, dE, dF, nn float64
	var dG, no, np, nq, dH, nr, dI, ns, nt, nu, dJ, dK, nv, nw, aB, dL float64
	var nx, dM, ny, dN, nz, dO, nA, nB, nC, nD, dP, nE, dQ, dR, nF, nG float64
	var dS, dT, dU, nH, nI, dV, dW, nJ, nK, nL, nM, dX, nN, nO, nP, nQ float64
	var dY, nR, nS, nT, nU, nV, nW, dZ, nX, nY, nZ, n0, aC, d0, n1, aD float64
	var n2, n3, n4, d1, d2, A, n5, d3, n6, n7, d4, n8, n9, oa, ob, oc float64
	_ = gm
	d5 = m.G0
	b = d5 - 5856
	m.G0 = b
	if 33030144 <= uint32(b+3776) {
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d6-(b+3776)) < 131073 {
		goto y
	}
	Fn8678(m, b+3776)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
y:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10114(m, l1, 2)
	a = m.M
	e = c + i
	nd = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = nd
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bU)
	if uint32(base.I32_wrap_i64(bU)) < 3 {
		goto S
	}
	Fn10056(m, i)
	a = m.M
S:
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = g5
	Fn10157(m, b+3744, b+2848, 3152, 5605440)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bV
	Fn8719(m, b+5840, b+2832)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ne = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_ne(ne, float64(0)) != 0 {
		goto T
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g7
	Fn10157(m, b+5840, b+272, 710344, 5605512)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bX
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = g8
	if base.I32_wrap_i64(bX) != 72 {
		goto U
	}
	nf = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	eb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nf))+12))
	if eb == 0 {
		goto V
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	Fn10157(m, b+3680, b+160, 111680, 5605584)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(aE)
	aF = c + aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	dB = *(*float64)(unsafe.Add(a, uint32(aF)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = base.I64_extend_i32_u(aG) & 255
	aH = 4
	Fn9120(m, b+3600, aH)
	a = m.M
	ng = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	j = c + base.I32_trunc_sat_f64_u(ng)
	nh = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = nh
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(aG)
	ed = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(ed)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = dB
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4694443372432064512
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if aI != 0 {
		goto W
	}
	ee = Fn10115(m, 756016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(ee)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	he = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hg
	Fn9394(m, b+5840, b+144, 2501160, b+128)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
X:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hm
	Fn9870(m, b+3712, b+112, b+96, b+80)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	h = l2
b:
	nb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nc
	m.G0 = b + 5856
	return
a:
	return
T:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = hN
	ad = 0
	aV = Fn10106(m, ad, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aV))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(aV)
	er = *(*int32)(unsafe.Add(a, uint32(b)+3752))
	if er == ad {
		goto Y
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hR
	Fn9166(m, b+3712, b+2816, 3152, b+2800, 5605728, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	aW = 0
	aX = Fn10106(m, aW, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aX))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 37
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(aY)
	aZ = c + aY
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+32)))
	nm = *(*float64)(unsafe.Add(a, uint32(aZ)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(aX)
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b6
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hS
	Fn10157(m, b+5840, b+2784, 158320, 5605800)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = as
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = hT
	if 1 < uint64(as+-1) {
		goto Z
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) != 1 {
		goto e
	}
z:
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(e9)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 37
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(bl)
	bm = c + bl
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+48)))
	dP = *(*float64)(unsafe.Add(a, uint32(bm)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = dP
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = base.I64_extend_i32_u(ah)
	if ah == 72 {
		goto aa
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = jh
	Fn9115(m, b+5840, b+2592)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cn
	Fn10116(m, b+2576)
	a = m.M
aa:
	fb = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	bn = base.I32_trunc_sat_f64_u(dP)
	ai = c + bn
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	f = fb
c:
	if ah != 72 {
		goto ab
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bp <= f {
		goto f
	}
	if uint32(bp) <= uint32(f) {
		goto g
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(fc) <= uint32(f) {
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+fd+f<<3)))
	if q == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
h:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c9
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ll
	if base.I32_wrap_i64(c9) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(bn)
	da = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = da
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lm
	Fn9424(m, b+3664, b+1552, f)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
ad:
	D = b + 3664
	o = f + 1
i:
	db = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dc
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	nY = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dd
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ln
	Fn9067(m, b+5840, b+1536)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ay
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ay
	if base.I32_wrap_i64(ay) != 4 {
		goto ae
	}
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = df
	dg = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = df
	Fn9085(m, b+3616, b+1520)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	bI = base.B2i32(lo == 1)
af:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if lp != 1 {
		goto A
	}
	if bI == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 1
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	aC = base.F64_add(nZ, n0)
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = aC
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bJ)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aC
	ao = bJ
	aD = aC
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = base.I64_extend_i32_u(ao) & 255
	O = *(*int32)(unsafe.Add(a, uint32(b)+3768))
	gm = base.B2i32(O != 72)
	if O != 72 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	gn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(n2))))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(gn)
ah:
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if lw != 1 {
		goto C
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if lx != 1 {
		goto C
	}
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	n4 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.F64_ge(n3, n4) != 0 {
		goto D
	}
j:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lH
	Fn10157(m, b+5840, b+1392, 721928, 5606016)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = az
	Fn10157(m, b+5840, b+1376, 455464, 5606088)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = di
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	A = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = base.I64_extend_i32_u(ap) & 255
	if O != 72 {
		goto ai
	}
	if ap&255 != 1 {
		goto k
	}
	if base.F64_gt(A, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto E
	}
	p = base.I32_trunc_sat_f64_u(A)
aj:
	if 2147483646 < uint32(p) {
		goto F
	}
	if base.F64_ne(A, base.F64_convert_i32_u(p)) != 0 {
		goto F
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	bO = base.I32_trunc_sat_f64_u(n5)
	aq = c + bO
	gw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(gw) <= uint32(p) {
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(gx) <= uint32(p) {
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+gy+p<<3)))
	if u == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(u) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = u
m:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dl
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lY
	if base.I32_wrap_i64(dl) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(bO)
	dm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lZ
	Fn9424(m, b+3552, b+1264, p)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
al:
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = l5
n:
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = l7
	bP = 0
	ar = 2
	bQ = Fn10106(m, bP, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bQ))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 72
	d3 = base.F64_convert_i32_u(bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = d3
	Fn9120(m, b+3520, ar)
	a = m.M
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	z = c + base.I32_trunc_sat_f64_u(n6)
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = n7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(l8)
	gD = 72
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(gD)
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = d3
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ar)
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if bR != 0 {
		goto am
	}
	gE = Fn10115(m, 756216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(gE)
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dn
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mb
	Fn9394(m, b+5840, b+1248, 2501520, b+1232)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
an:
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mj
	Fn9876(m, b+3392, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+3400))
	if gH != 33 {
		goto ao
	}
	gI = *(*int32)(unsafe.Add(a, _consts[8]))
	if gI != 0 {
		d4 = float64(87832)
		goto ap
	}
	gJ = Fn9365(m)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	d4 = base.F64_convert_i32_u(gJ)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = d4
	do = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = do
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ml
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = do
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mm
	Fn9164(m, b+5840, b+1136, b+1120)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
aq:
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_ne(n8, float64(0)) != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(bS)
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	n9 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dp
	gO = *(*int32)(unsafe.Add(a, uint32(c+bS)))
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dp
	Fn1448(m, b+5840, gO, b+1104, b+1088, b+1072)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	f = o
	goto c
U:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn10157(m, b+3648, b+256, 111680, 6306648)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(aQ)
	aR = c + aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	dD = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = base.I64_extend_i32_u(aS) & 255
	aT = 4
	Fn9120(m, b+3552, aT)
	a = m.M
	nk = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	l = c + base.I32_trunc_sat_f64_u(nk)
	nl = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = nl
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(hC)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(aS)
	en = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+18)) = uint16(en)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = dD
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 4694443372432064512
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if aU != 0 {
		goto as
	}
	eo = Fn10115(m, 908608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(eo)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b5
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hF
	Fn9394(m, b+5840, b+240, 5605656, b+224)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
at:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hL
	Fn9870(m, b+3728, b+208, b+192, b+176)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	h = l2
	goto b
V:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 37
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(aJ)
	aK = c + aJ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	dC = *(*float64)(unsafe.Add(a, uint32(aK)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = base.I64_extend_i32_u(aL) & 255
	aM = 4
	Fn9120(m, b+3648, aM)
	a = m.M
	ni = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	k = c + base.I32_trunc_sat_f64_u(ni)
	nj = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = nj
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(hp)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(aL)
	eh = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+18)) = uint16(eh)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = dC
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 4694443372432064512
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if aN != 0 {
		goto au
	}
	ei = Fn10115(m, 756064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(ei)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hs
	Fn9394(m, b+5840, b+64, 2501232, b+48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
av:
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	G = Fn10049(m, ek, 72)
	a = m.M
	H = c + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + aO
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hu
	Fn10109(m, G, aP, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(G)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b))) = hx
	Fn9301(m, b+3712, b+aO, b)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	h = l2
	goto b
W:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aI)
	goto X
au:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aN)
	goto av
as:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aU)
	goto at
G:
	Fn10017(m, 42, 97192)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3768)))
	if b7 != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	nn = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	ev = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nn))))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(ev)
ax:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(a0)
	a1 = c + a0
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+48)))
	dG = *(*float64)(unsafe.Add(a, uint32(a1)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = b8
	if b8 != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	ex = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dG))))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(ex)
az:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if h2 != 1 {
		goto H
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if h3 != 1 {
		goto H
	}
	no = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	np = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	ae = base.F64_gt(no, np)
aA:
	if b7 != 72 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	nq = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	eB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nq))))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(eB)
aC:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(a2)
	a3 = c + a2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+64)))
	dH = *(*float64)(unsafe.Add(a, uint32(a3)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(af)
	if af != 4 {
		goto aD
	}
	b9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ca
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ca
	Fn9070(m, b+5840, 1, b+2656, b+2640)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ii
aE:
	il = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if il != 1 {
		goto I
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if im != 1 {
		goto I
	}
	ns = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	nt = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	a4 = base.F64_lt(ns, nt)
aF:
	if (ae|a4)&1 == 0 {
		goto z
	}
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = is
	Fn10157(m, b+5840, b+720, 710344, 5605872)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = E
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cb
	if E == 0 {
		goto G
	}
	nu = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	a5 = base.I32_trunc_sat_f64_u(nu)
	if E != 7 {
		goto aG
	}
	if a5 == 0 {
		goto G
	}
aG:
	F = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = F
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = base.F64_convert_i32_u(a6)
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = dJ
	a7 = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	dK = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = dK
	I = c + a7
	it = int64(*(*uint8)(unsafe.Add(a, uint32(I)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = F
	nv = *(*float64)(unsafe.Add(a, uint32(I)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = nv
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = dK
	iu = int64(*(*uint8)(unsafe.Add(a, uint32(I)+1616)))
	nw = *(*float64)(unsafe.Add(a, uint32(I)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iu
	Fn9120(m, b+3552, 2)
	a = m.M
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iw
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = F
	a9 = c + a8
	aB = *(*float64)(unsafe.Add(a, uint32(a9)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = aB
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = base.I64_extend_i32_u(ag) & 255
	if ae == 0 {
		goto aH
	}
	if ag&255 != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	eI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aB))))
	dL = base.F64_convert_i32_u(eI)
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = dL
	dM = dL
	ba = 1
aJ:
	bb = 2
	Fn9120(m, b+3456, bb)
	a = m.M
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	v = c + base.I32_trunc_sat_f64_u(ny)
	eL = 195
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = dM
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4694671040058490880
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if bc != 0 {
		goto aK
	}
	eM = Fn10115(m, 756112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(eM)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cc
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iB
	Fn9394(m, b+5840, b+640, 2501304, b+624)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
o:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cf
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = R
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cf
	Fn9876(m, b+3504, b+608, b+592, b+576, b+560)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(bg)
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 37
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = iM
	bh = c + bg
	nB = *(*float64)(unsafe.Add(a, uint32(bh)+8))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	bi = 3
	Fn9120(m, b+5840, bi)
	a = m.M
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = iO
	nC = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	n = c + base.I32_trunc_sat_f64_u(nC)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(eV)
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(iP)
	eW = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(eW)
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = nD
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = nB
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 4683572088651382784
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if bj != 0 {
		goto aL
	}
	eX = Fn10115(m, 756176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(eX)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cg
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iS
	Fn9394(m, b+5840, b+544, 2501448, b+528)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
aM:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = S
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iY
	Fn9876(m, b+3440, b+512, b+496, b+480, b+464)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if base.I32_wrap_i64(E) != 72 {
		goto aN
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c+a5)+12))
	if e0 == 0 {
		goto aO
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i0
	Fn10157(m, b+3424, b+384, 111680, 5605944)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ch
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i4
	Fn9870(m, b+5840, b+368, b+352, b+336)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	h = l2
	goto b
Z:
	if as == 0 {
		goto e
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hV
	eu = Fn10003(m, b+2768)
	a = m.M
	if eu != 0 {
		goto z
	}
	goto e
aw:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hX
	Fn9872(m, b+3696, b+2752)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto ax
ay:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h1
	Fn9872(m, b+3632, b+2736)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto az
H:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h7
	ez = Fn10149(m, b+2720, b+2704)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ae = base.B2i32(ez == 1)
	goto aA
aB:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = h9
	Fn9872(m, b+5840, b+2688)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ib
	goto aC
aD:
	if af == 1 {
		dI = dH
		goto aP
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ik
	Fn9067(m, b+5840, b+2672)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	nr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	dI = nr
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_add(dI, float64(-1))
	goto aE
I:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iq
	eF = Fn10149(m, b+2624, b+2608)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	a4 = base.B2i32(eF == -1)
	goto aF
aH:
	if ag&255 != 72 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	eO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aB))))
	dN = base.F64_convert_i32_u(eO)
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = dN
	dO = dN
	bd = 1
aR:
	be = 2
	Fn9120(m, b+3456, be)
	a = m.M
	nA = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	w = c + base.I32_trunc_sat_f64_u(nA)
	eR = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = dO
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4694672758045409280
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if bf != 0 {
		goto aS
	}
	eS = Fn10115(m, 756144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(eS)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cd
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iG
	Fn9394(m, b+5840, b+688, 2501376, b+672)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto o
aI:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iy
	Fn9872(m, b+3472, b+656)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3480)))
	nx = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	dM = nx
	ba = eK
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bc)
	goto o
aQ:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iD
	Fn9872(m, b+3472, b+704)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3480)))
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	dO = nz
	bd = eQ
	goto aR
aS:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(bf)
	goto o
aL:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bj)
	goto aM
aN:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	Fn10157(m, b+3344, b+448, 111680, 6306720)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jf
	Fn9870(m, b+5840, b+432, b+416, b+400)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	h = l2
	goto b
aO:
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	J = Fn10049(m, e3, 72)
	a = m.M
	K = c + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i6
	Fn10109(m, J, bk, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(J)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i9
	Fn9301(m, b+5840, b+304, b+288)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	h = l2
	goto b
J:
	Fn10017(m, 42, 97192)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10017(m, 42, 97192)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c8
	goto h
f:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if jm != 0 {
		goto aU
	}
	nF = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	if base.I32_trunc_sat_f64_u(nF) == 0 {
		goto aV
	}
aU:
	Fn10117(m)
	a = m.M
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jo
	Fn9116(m, b+5840, b+2528)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 37
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(bs)
	bt = c + bs
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(bt)+32)))
	nG = *(*float64)(unsafe.Add(a, uint32(bt)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cr
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = jp
	Fn10157(m, b+5840, b+2512, 158320, 5606592)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = at
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = jq
	if 1 < uint64(at+-1) {
		goto aW
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) == 1 {
		goto K
	}
d:
	nW = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	f7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nW))))
	if f7 == 0 {
		h = l2
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[8]))
	if f8 != 0 {
		dZ = float64(87832)
		goto aX
	}
	f9 = Fn9365(m)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	dZ = base.F64_convert_i32_u(f9)
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dZ
	c3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c3
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k7
	Fn8940(m, b+5840, b+1696, b+1680)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = X
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = k8
	if X == 0 {
		goto aY
	}
	if X != 7 {
		goto L
	}
	nX = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.I32_trunc_sat_f64_u(nX) != 0 {
		goto L
	}
aY:
	Fn10017(m, 42, 97192)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jj
	Fn9207(m, b+3408, b+2560)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	nE = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	aj = c + base.I32_trunc_sat_f64_u(nE)
	ff = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(ff) < 3 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(fg) <= 2 {
		goto p
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+fh)+16))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = r
q:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if 1 < uint64(cq+-1) {
		goto a0
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) != 1 {
		D = b + 3408
		o = f
		goto i
	}
	goto f
ac:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
p:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cp
	goto q
aZ:
	if r&4398046511104 != 0 {
		bq = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
a0:
	br = b + 3408
	if cq == 0 {
		D = br
		o = f
		goto i
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jl
	fi = Fn10003(m, b+2544)
	a = m.M
	if fi == 0 {
		D = br
		o = f
		goto i
	}
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 37
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(bu)
	bv = c + bu
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+48)))
	dU = *(*float64)(unsafe.Add(a, uint32(bv)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cs
	if cs != 72 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	fm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dU))))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(fm)
a2:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jA
	Fn9877(m, b+3376, b+2464, b+2448)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cu
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = jB
	cv = cu & 4294967295
	if cv == 72 {
		goto a3
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = jD
	Fn9115(m, b+3680, b+2432)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jF
	Fn10116(m, b+2416)
	a = m.M
a3:
	nH = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	bw = base.I32_trunc_sat_f64_u(nH)
	ak = c + bw
	g = 0
r:
	if cv != 72 {
		goto a4
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bx <= g {
		goto s
	}
	if uint32(bx) <= uint32(g) {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(fq) <= uint32(g) {
		goto t
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+fr+g<<3)))
	if s == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(s) {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
u:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cz
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jP
	if base.I32_wrap_i64(cz) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(bw)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cA
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jQ
	Fn9424(m, b+5840, b+2352, g)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jS
a6:
	C = b + 3632
	x = g + 1
v:
	cB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cC
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	nK = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cD
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jT
	Fn9067(m, b+5840, b+2336)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = au
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = au
	if base.I32_wrap_i64(au) != 4 {
		goto a7
	}
	cF = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cG
	Fn9085(m, b+5840, b+2320)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cH
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = jU
	bA = base.B2i32(cH == 1)
a8:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if jV != 1 {
		goto M
	}
	if bA == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	nL = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	nM = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	dX = base.F64_add(nL, nM)
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = dX
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(fB)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dX
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(bB)
	bC = c + bB
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(bC)+32)))
	nO = *(*float64)(unsafe.Add(a, uint32(bC)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cI
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = j1
	Fn10157(m, b+5840, b+2272, 158320, 5606664)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cJ
	Fn10157(m, b+5840, b+2256, 721928, 5606736)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aw
	Fn10157(m, b+5840, b+2240, 455464, 5606808)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cL
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = j3
	bD = 0
	am = 2
	bE = Fn10106(m, bD, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bE))) = bD
	Fn9120(m, b+3472, am)
	a = m.M
	nP = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	y = c + base.I32_trunc_sat_f64_u(nP)
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = nQ
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(j4)
	fG = 72
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(fG)
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = base.F64_convert_i32_u(bE)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(am)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if bF != 0 {
		goto a9
	}
	fH = Fn10115(m, 756248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(fH)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cN
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = j7
	Fn9394(m, b+5840, b+2224, 2501592, b+2208)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
ba:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kf
	Fn9876(m, b+3360, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+3368))
	if fK != 33 {
		goto bb
	}
	fL = *(*int32)(unsafe.Add(a, _consts[8]))
	if fL != 0 {
		dY = float64(87832)
		goto bc
	}
	fM = Fn9365(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dY = base.F64_convert_i32_u(fM)
bc:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dY
	cO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cO
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cO
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ki
	Fn9164(m, b+5840, b+2112, b+2096)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
bd:
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_eq(nR, float64(0)) != 0 {
		goto be
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = km
	nS = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	fR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nS))+12))
	if fR == 0 {
		goto bf
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cP
	Fn10157(m, b+5840, b+2032, 111680, 5606880)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cR
	T = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = T
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = kn
	if T == 0 {
		goto O
	}
	if T != 7 {
		goto bg
	}
	nT = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if base.I32_trunc_sat_f64_u(nT) == 0 {
		goto O
	}
bg:
	fT = Fn10113(m, B+6293, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(fT)
	if base.I32_wrap_i64(T) != 32 {
		goto bh
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = U
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = U
	Fn8768(m, b+3504, b+1952, b+1936, b+1920)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
bi:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kD
	Fn9870(m, b+5840, b+1904, b+1888, b+1872)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kF
	g = x
	goto r
aW:
	if at == 0 {
		goto d
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = js
	fl = Fn10003(m, b+2496)
	a = m.M
	if fl == 0 {
		goto d
	}
	goto K
a1:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ju
	Fn9872(m, b+5840, b+2480)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = jw
	goto a2
P:
	Fn10017(m, 42, 97192)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn10017(m, 42, 97192)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cy
	goto u
s:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if jM != 0 {
		goto bk
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.I32_trunc_sat_f64_u(nJ) == 0 {
		goto d
	}
bk:
	Fn10117(m)
	a = m.M
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jO
	Fn9116(m, b+5840, b+2368)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto d
a4:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jH
	Fn9207(m, b+5840, b+2400)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = jJ
	nI = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	al = c + base.I32_trunc_sat_f64_u(nI)
	ft = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ft) < 3 {
		goto w
	}
	fu = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(fu) <= 2 {
		goto w
	}
	fv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+fv)+16))
	if t == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(t) {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = t
x:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(cx+-1) {
		goto bm
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) != 1 {
		C = b + 3408
		x = g
		goto v
	}
	goto s
a5:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto u
w:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cw
	goto x
bl:
	if t&4398046511104 != 0 {
		by = b + 2992
		*(*int64)(unsafe.Add(a, uint32(by)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto x
bm:
	bz = b + 3408
	if cx == 0 {
		C = bz
		x = g
		goto v
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jL
	fw = Fn10003(m, b+2384)
	a = m.M
	if fw == 0 {
		C = bz
		x = g
		goto v
	}
	goto s
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = 4607182418800017408
	bA = 1
	goto a8
M:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jZ
	Fn9558(m, b+5840, b+2304, b+2288)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = av
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = j0
	nN = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = nN
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto N
	}
	Fn10056(m, i)
	a = m.M
	goto N
a9:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(bF)
	goto ba
bb:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kk
	fP = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn9034(m, b+5840, b+2128, 32, fP)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto bd
O:
	goto bj
be:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(bH)
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	nV = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c2
	f3 = *(*int32)(unsafe.Add(a, uint32(c+bH)))
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c2
	Fn1448(m, b+5840, f3, b+2080, b+2064, b+2048)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	g = x
	goto r
bf:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = V
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kG
	if V == 0 {
		goto P
	}
	if V != 7 {
		goto bn
	}
	nU = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	if base.I32_trunc_sat_f64_u(nU) == 0 {
		goto P
	}
bn:
	fY = Fn10113(m, B+6294, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(fY)
	if base.I32_wrap_i64(V) != 32 {
		goto bo
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = W
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = W
	Fn8768(m, b+5840, b+1792, b+1776, b+1760)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kM
bp:
	L = Fn10049(m, bo, 72)
	a = m.M
	N = c + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + 16
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kU
	Fn10109(m, L, bG, b+1744)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(L)
	c1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c1
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kX
	Fn9301(m, b+5840, b+1728, b+1712)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kZ
	g = x
	goto r
bh:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cT
	Fn10157(m, b+5840, b+2016, 54560, 6306936)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cV
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kv
	Fn9870(m, b+5840, b+2000, b+1984, b+1968)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kx
	goto bi
bo:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cX
	Fn10157(m, b+5840, b+1856, 54560, 6307008)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cZ
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kQ
	Fn9870(m, b+5840, b+1840, b+1824, b+1808)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kS
	goto bp
L:
	gd = Fn10113(m, B+6295, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(gd)
	if base.I32_wrap_i64(X) != 32 {
		goto bq
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Y
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Y
	Fn8768(m, b+5840, b+1600, b+1584, b+1568)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = le
	h = b + 3712
	goto b
bq:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c4
	Fn10157(m, b+5840, b+1664, 54560, 6307080)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c6
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = li
	Fn9870(m, b+5840, b+1648, b+1632, b+1616)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = lk
	h = b + 3712
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = 4607182418800017408
	bI = 1
	goto af
A:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lt
	Fn9558(m, b+3600, b+1504, b+1488)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	an = *(*int32)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = d0
	if uint32(an) < 3 {
		ao = an
		aD = d0
		goto B
	}
	Fn10056(m, i)
	a = m.M
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	n1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	ao = gl
	aD = n1
	goto B
ag:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lv
	Fn9872(m, b+3648, b+1472)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto ah
D:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	bL = c + bK
	d1 = *(*float64)(unsafe.Add(a, uint32(bL)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+64)))
	d2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.I64_extend_i32_u(bM) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d1
	if dh != 1 {
		goto Q
	}
	if bM&255 != 1 {
		goto Q
	}
	if base.F64_ge(d2, d1) != 0 {
		f = o
		goto c
	}
	goto j
C:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lB
	gq = Fn10149(m, b+1456, b+1440)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if 1 < uint32(gq) {
		goto j
	}
	goto D
Q:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = lF
	gs = Fn10149(m, b+1424, b+1408)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if uint32(gs) < 2 {
		f = o
		goto c
	}
	goto j
l:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dk
	goto m
k:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lV
	Fn9878(m, b+5840, b+1328, b+1312)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lX
	goto n
ai:
	if O&-129 != 67 {
		goto k
	}
	if ap&255 != 1 {
		goto k
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lP
	Fn9060(m, b+5840, b+1360, b+1344)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lR
	goto n
E:
	if base.F64_gt(A, float64(0)) != 0 {
		goto br
	}
	bN = 0
bs:
	p = bN
	goto aj
br:
	bN = -1
	goto bs
F:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lL
	Fn9878(m, b+3568, b+1296, b+1280)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto n
ak:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto m
am:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(bR)
	goto an
ao:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mo
	gM = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn9034(m, b+5840, b+1152, 32, gM)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto aq
ar:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = mv
	oa = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	gQ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(oa))+12))
	if gQ == 0 {
		goto bt
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dq
	Fn10157(m, b+5840, b+1056, 111680, 5606160)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ds
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = Z
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mw
	if Z == 0 {
		goto R
	}
	if Z != 7 {
		goto bu
	}
	ob = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(ob) == 0 {
		goto R
	}
bu:
	gS = Fn10113(m, B+6291, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(gS)
	if base.I32_wrap_i64(Z) != 32 {
		goto bv
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aa
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	Fn8768(m, b+3536, b+976, b+960, b+944)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
bw:
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mO
	Fn9870(m, b+5840, b+928, b+912, b+896)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mQ
	f = o
	goto c
R:
	goto aT
bt:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ab
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mR
	if ab == 0 {
		goto J
	}
	if ab != 7 {
		goto bx
	}
	oc = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.I32_trunc_sat_f64_u(oc) == 0 {
		goto J
	}
bx:
	gX = Fn10113(m, B+6292, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(gX)
	if base.I32_wrap_i64(ab) != 32 {
		goto by
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ac
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	Fn8768(m, b+5840, b+816, b+800, b+784)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mX
bz:
	P = Fn10049(m, bo, 72)
	a = m.M
	Q = c + P
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P + 16
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = m5
	Fn10109(m, P, bT, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(P)
	dA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dA
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = m8
	Fn9301(m, b+5840, b+752, b+736)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = na
	f = o
	goto c
bv:
	du = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = du
	Fn10157(m, b+3344, b+1040, 54560, 6306792)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mG
	Fn9870(m, b+5840, b+1024, b+1008, b+992)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mI
	goto bw
by:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dw
	Fn10157(m, b+5840, b+880, 54560, 6306864)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dy
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = m1
	Fn9870(m, b+5840, b+864, b+848, b+832)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = m3
	goto bz
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ej, a, ek, el, em, en, eo, ep, eq, er, X, d, K, aC, Y, aD int32
	var e, aE, es, et, aF, eu, Z, ev, ew, ex, aG, ey, ez, eA, B, C int32
	var eB, aH, eC, eD, aI, aa, eE, eF, eG, aJ, eH, eI, eJ, ab, eK, eL int32
	var eM, aK, ac, f, aL, eN, eO, aM, eP, ad, eQ, eR, eS, aN, eT, eU int32
	var eV, eW, aO, ae, g, aP, eX, eY, aQ, eZ, af, e0, e1, e2, aR, aS int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, D, E, fl, fm, fn, fo, fp, fq, fr, fs, ag, ft, fu, aT int32
	var k, fv, fw, aU, fx, fy, aV, aW, i, fz, aX, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, ah, fP, fQ, fR, aY, ai int32
	var fS, fT, aZ, l, fU, fV, a0, fW, fX, a1, j, fY, fZ, a2, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, F, gI, gJ, gK, gL, gM, a3 int32
	var aj, h, a4, gN, gO, a5, gP, ak, gQ, gR, gS, a6, gT, gU, gV, L int32
	var G, gW, a7, gX, gY, a8, al, gZ, g0, g1, a9, g2, g3, g4, ba, g5 int32
	var g6, g7 int32
	var c, bb, bc, bd, be, x, bf, bg, g8, g9, ha, hb, bh, bi, hc, hd int64
	var he, hf, n, hg, hh, hi, hj, o, bj, bk, hk, hl, hm, hn, ho, bl int64
	var bm, bn, hp, bo, hq, hr, am, bp, bq, hs, ht, br, bs, an, bt, hu int64
	var hv, hw, hx, hy, N, p, bu, bv, bw, hz, hA, bx, by, hB, hC, hD int64
	var bz, ao, hE, bA, hF, hG, bB, ap, aq, hH, hI, hJ, hK, bC, bD, bE int64
	var hL, hM, hN, hO, q, hP, hQ, hR, hS, r, bF, bG, hT, hU, hV, hW int64
	var hX, hY, hZ, bH, bI, bJ, h0, h1, bK, bL, s, h2, h3, t, bM, bN int64
	var h4, h5, h6, h7, h8, h9, ia, y, bO, bP, bQ, bR, ib, ar, ic, id int64
	var ie, ig, ih, ii, bS, bT, bU, bV, O, ij, ik, il, im, in, io, ip int64
	var iq, ir, is, it, iu, iv, iw, bW, bX, ix, iy, bY, bZ, iz, iA, iB int64
	var iC, P, iD, iE, iF, iG, iH, b0, b1, iI, b2, iJ, iK, iL, b3, b4 int64
	var b5, iM, b6, b7, iN, iO, iP, iQ, b8, b9, iR, ca, iS, iT, cb, cc int64
	var cd, ce, iU, iV, iW, iX, iY, cf, iZ, i0, i1, i2, i3, i4, cg, ch int64
	var i5, i6, i7, i8, i9, ci, ja, jb, jc, jd, je, jf, jg, jh, ji, jj int64
	var jk, cj, jl, ck, cl, jm, jn, cm, jo, jp, cn, co, cp, cq, jq, jr int64
	var js, jt, cr, cs, ct, cu, cv, cw, ju, jv, jw, jx, jy, jz, jA, jB int64
	var cx, cy, cz, cA, cB, cC, jC, jD, jE, jF, cD, jG, jH, jI, jJ, cE int64
	var cF, jK, jL, jM, jN, jO, cG, cH, cI, jP, jQ, jR, jS, cJ, cK, jT int64
	var jU, jV, cL, jW, jX, jY, jZ, j0, j1, cM, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, cN, kf, kg, cO, cP, cQ, cR, kh, ki int64
	var kj, kk, kl, km, cS, cT, cU, cV, kn, ko, kp, kq, kr, ks, kt, ku int64
	var cW, cX, cY, cZ, c0, c1, kv, kw, kx, ky, z, c2, c3, c4, c5, kz int64
	var as, kA, kB, kC, kD, kE, kF, c6, c7, c8, c9, Q, kG, kH, kI, kJ int64
	var kK, kL, kM, kN, kO, kP, kQ, kR, da, db, kS, kT, dc, dd, kU, kV int64
	var de, df, kW, kX, kY, kZ, R, k0, k1, k2, k3, k4, k5, k6, at, k7 int64
	var A, dg, dh, di, k8, au, k9, la, lb, lc, ld, le, dj, dk, dl, dm int64
	var S, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, dn, do, lr int64
	var ls, dp, dq, lt, lu, dr, ds, lv, lw, lx, ly, T, lz, lA, lB, lC int64
	var lD, dt, du, lE, dv, lF, dw, dx, lG, lH, lI, lJ, U, lK, lL, lM int64
	var lN, lO, lP, av, dy, dz, dA, lQ, lR, dB, dC, u, lS, lT, lU, lV int64
	var v, dD, dE, lW, lX, lY, lZ, l3, dF, dG, l4, dH, l5, dI, dJ, aw int64
	var ax, dK, l6, l7, dL, dM, ay, dN, l8, l9, ma, mb, mc, md, V, dO int64
	var w, dP, dQ, me, dR, mf, mg, mh, az, dS, mi, mj, dT, dU, dV, mk int64
	var ml, mm, mn, aA, mo, mp, dW, mq, mr, ms, mt, mu, mv, dX, dY, W int64
	var mw, mx int64
	var my, dZ, mz, d0, d1, mA, mB, mC, mD, mE, mF, aB, d2, mG, d3, d4 float64
	var mH, d5, mI, d6, d7, mJ, H, mK, mL, mM, d8, d9, mN, mO, ea, mP float64
	var mQ, mR, eb, ec, ed, ee, mS, mT, mU, mV, ef, eg, I, mW, J, mX float64
	var mY, mZ, eh, ei, m0, m1, m2 float64
	ej = m.G0
	a = ej - 6256
	m.G0 = a
	if 33030144 <= uint32(a+4208) {
		goto I
	}
	ek = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ek-(a+4208)) < 131073 {
		goto I
	}
	Fn8678(m, a+4208)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
I:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = c
	bb = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = bb
	bc = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = bc
	bd = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	Fn9121(m, a+4192, a+2952, a+2936, a+2920)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	be = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = be
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = x
	bf = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = x
	bg = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = x
	Fn8869(m, a+4176, a+2904, a+2888, a+2872)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = g9
	Fn10157(m, a+4160, a+2856, 127048, 4704144)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = hb
	Fn10157(m, a+4144, a+2840, 622128, 4704216)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bh
	my = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	bi = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))))
	if bi == 72 {
		goto X
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = hd
	Fn9115(m, a+4128, a+2824)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = hf
	Fn10116(m, a+2808)
	b = m.M
X:
	er = 0
	X = *(*int32)(unsafe.Add(b, _consts[5]))
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	K = d + l1
	aC = base.I32_trunc_sat_f64_u(my)
	Y = d + aC
	aD = a + 3264
	dZ = base.F64_convert_i32_u(l1)
	e = er
J:
	if bi != 72 {
		goto Y
	}
	aE = *(*int32)(unsafe.Add(b, uint32(Y)))
	if aE <= e {
		goto c
	}
	if uint32(aE) <= uint32(e) {
		goto d
	}
	es = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(es) <= uint32(e) {
		goto d
	}
	et = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+et+e<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = n
e:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = bn
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hp
	if base.I32_wrap_i64(bn) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(aC)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bo
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = hq
	Fn9424(m, a+4096, a+2744, e)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
aa:
	B = e + 1
f:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = hr
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = am
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bp
	C = base.I32_wrap_i64(bp)
	if uint32(C+-80) < 12 {
		bu = am
		goto K
	}
	mB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	bq = 0
	if C == 72 {
		N = bq
		goto g
	}
	if C == 195 {
		N = bq
		goto g
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ht
	Fn9115(m, a+3664, a+2728)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = br
	Fn10116(m, a+2712)
	b = m.M
	mC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	aH = base.I32_trunc_sat_f64_u(mC)
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	bt = an & 4294967295
	if bt != 0 {
		goto ab
	}
	if aH == 0 {
		N = an
		goto g
	}
ab:
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hv
	Fn8912(m, a+3664, a+2680)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = hx
	Fn9207(m, a+3664, a+2664)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	mD = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	ab = base.B2i32(bt == 0) | base.B2i32(aH != 0)
	aB = mD
	ap = hy
	aq = an
L:
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = aB
	if aq != 0 {
		goto ac
	}
	if ab == 0 {
		goto ad
	}
ac:
	Fn10117(m)
	b = m.M
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = hI
	Fn9116(m, a+3664, a+2584)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
ad:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = hK
	Fn10157(m, a+3664, a+2568, 623648, 4704288)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bD
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = d2
	bE = bD & 4294967295
	if bE == 72 {
		goto ae
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = hM
	Fn9115(m, a+4048, a+2552)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hO
	Fn10116(m, a+2536)
	b = m.M
ae:
	aK = base.I32_trunc_sat_f64_u(d2)
	ac = d + aK
	f = 0
M:
	if bE != 72 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(b, uint32(ac)))
	if aL <= f {
		goto h
	}
	if uint32(aL) <= uint32(f) {
		goto i
	}
	eN = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(eN) <= uint32(f) {
		goto i
	}
	eO = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+eO+f<<3)))
	if q == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(q) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = q
j:
	du = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = du
	lE = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = lE
	if base.I32_wrap_i64(du) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = base.F64_convert_i32_u(aK)
	dv = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dv
	lF = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = lF
	Fn9424(m, a+4016, a+424, f)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
ah:
	F = f + 1
k:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = dx
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = lH
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dw
	Fn10157(m, a+4000, a+408, 594416, 4704648)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = lJ
	Fn10157(m, a+3984, a+392, 183536, 4704720)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = U
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = lN
	Fn348(m, a+3664, l1, a+376, a+360, a+344)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = lP
	Fn10157(m, a+3664, a+328, 623672, 4704792)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = av
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = dy
	dz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = dy
	dA = av & 4294967295
	if dA == 72 {
		goto ai
	}
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = lR
	Fn9115(m, a+3664, a+312)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dB
	Fn10116(m, a+296)
	b = m.M
ai:
	mY = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	a3 = base.I32_trunc_sat_f64_u(mY)
	aj = d + a3
	h = 0
aj:
	if dA != 72 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(aj)))
	if a4 <= h {
		goto l
	}
	if uint32(a4) <= uint32(h) {
		goto m
	}
	gN = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	if uint32(gN) <= uint32(h) {
		goto m
	}
	gO = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+gO+h<<3)))
	if u == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(u) {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = u
n:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dG
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = l4
	if base.I32_wrap_i64(dG) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = base.F64_convert_i32_u(a3)
	dH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dH
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l5
	Fn9424(m, a+3936, a+232, h)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
am:
	L = h + 1
o:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = dI
	dJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = dJ
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = aw
	G = base.I32_wrap_i64(aw)
	if 11 < uint32(G+-80) {
		goto an
	}
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = ax
	az = ax
ao:
	if G&-129 != 67 {
		goto ap
	}
	dS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = dS
	mi = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = mj
	dT = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dS
	Fn9060(m, a+3904, a+104, a+88)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	aA = az
N:
	mo = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = mo
	mp = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = mp
	ba = 0
	dW = aA
aq:
	if dW != 0 {
		goto ar
	}
	if ba == 0 {
		goto as
	}
ar:
	Fn10117(m)
	b = m.M
	mq = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = mr
	Fn9116(m, a+3664, a+72)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
as:
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = mu
	mv = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = mv
	Fn10157(m, a+3664, a+56, 183536, 4704864)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = dY
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = mx
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dX
	Fn348(m, a+3664, l1, a+40, a+24, a+8)
	b = m.M
	g7 = m.ExcPending
	if g7 == 0 {
		h = L
		goto aj
	}
a:
	return
d:
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = bm
	goto e
c:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	if hm != 0 {
		goto at
	}
	mA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(mA) == 0 {
		goto au
	}
at:
	Fn10117(m)
	b = m.M
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ho
	Fn9116(m, a+3664, a+2760)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
au:
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(b, uint32(l0))) = bl
	m.G0 = a + 6256
	return
Y:
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = hh
	Fn9207(m, a+3664, a+2792)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hj
	mz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	Z = d + base.I32_trunc_sat_f64_u(mz)
	ev = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(ev) < 3 {
		goto p
	}
	ew = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(ew) <= 2 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+ex)+16))
	if o == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(o) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = o
q:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if 1 < uint64(bk+-1) {
		goto aw
	}
	d0 = *(*float64)(unsafe.Add(b, uint32(a)+3632))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) != 1 {
		B = e
		goto f
	}
	goto c
Z:
	if n&4398046511104 != 0 {
		aF = a + 3664
		*(*int64)(unsafe.Add(b, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto e
p:
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = bj
	goto q
av:
	if o&4398046511104 != 0 {
		aG = a + 3632
		*(*int64)(unsafe.Add(b, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto q
aw:
	if bk == 0 {
		B = e
		goto f
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = hl
	ey = Fn10003(m, a+2776)
	b = m.M
	if ey == 0 {
		B = e
		goto f
	}
	goto c
b:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = ao
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = hE
	if base.I32_wrap_i64(ao) != 0 {
		bB = ao
		goto ax
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3616)) = base.F64_convert_i32_u(aI)
	bA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bA
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = hF
	Fn9424(m, a+4064, a+2696, 1)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	bB = hG
ax:
	mF = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	ab = 0
	aB = mF
	ap = bB
	aq = N
	goto L
r:
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = bz
	goto b
K:
	if C&-129 != 67 {
		goto ay
	}
	bv = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = bv
	bw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = bw
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = hA
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bw
	Fn9060(m, a+3664, a+2616, a+2600)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
az:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	mE = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	ab = 0
	aB = mE
	ap = hD
	aq = bu
	goto L
g:
	if C != 72 {
		bu = N
		goto K
	}
	aI = base.I32_trunc_sat_f64_u(mB)
	aa = d + aI
	eE = *(*int32)(unsafe.Add(b, uint32(aa)))
	if uint32(eE) < 2 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(eF) <= 1 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+eG)+8))
	if p == 0 {
		goto r
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3664)) = p
		goto b
	}
	if p&4398046511104 != 0 {
		aJ = a + 3664
		*(*int64)(unsafe.Add(b, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto b
ay:
	bx = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bx
	by = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = by
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = by
	Fn9878(m, a+3664, a+2648, a+2632)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto az
i:
	dt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = dt
	goto j
h:
	hV = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	if hV != 0 {
		goto aA
	}
	mH = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	if base.I32_trunc_sat_f64_u(mH) == 0 {
		goto aB
	}
aA:
	Fn10117(m)
	b = m.M
	hW = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = hX
	Fn9116(m, a+3664, a+2488)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
aB:
	hY = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hZ
	Fn10157(m, a+3664, a+2472, 622176, 4704936)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bI
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	*(*float64)(unsafe.Add(b, uint32(a)+4064)) = d5
	bJ = bI & 4294967295
	if bJ == 72 {
		goto aC
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = h1
	Fn9115(m, a+3664, a+2456)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bK
	Fn10116(m, a+2440)
	b = m.M
aC:
	aO = base.I32_trunc_sat_f64_u(d5)
	ae = d + aO
	g = 0
O:
	if bJ != 72 {
		goto aD
	}
	aP = *(*int32)(unsafe.Add(b, uint32(ae)))
	if aP <= g {
		goto s
	}
	if uint32(aP) <= uint32(g) {
		goto t
	}
	eX = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if uint32(eX) <= uint32(g) {
		goto t
	}
	eY = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+eY+g<<3)))
	if s == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(s) {
		goto aE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = s
u:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = b1
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = iI
	if base.I32_wrap_i64(b1) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = base.F64_convert_i32_u(aO)
	b2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = b2
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = iJ
	Fn9424(m, a+3664, a+2072, g)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = iL
aF:
	D = a + 4016
	E = g + 1
v:
	b3 = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = b4
	*(*float64)(unsafe.Add(b, uint32(a)+4016)) = dZ
	b5 = int64(*(*uint8)(unsafe.Add(b, uint32(K)+1120)))
	mL = *(*float64)(unsafe.Add(b, uint32(K)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = mL
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = b5
	iM = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = iM
	Fn10157(m, a+3664, a+2056, 487464, 4705008)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = b6
	iN = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = iO
	Fn10157(m, a+3952, a+2040, 594632, 4705080)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = iQ
	Fn10157(m, a+3664, a+2024, 183536, 4705152)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = b8
	Fn10157(m, a+3664, a+2008, 368, 4705224)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = iR
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = 2
	mM = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.I32_trunc_sat_f64_u(mM) != 0 {
		goto aG
	}
	d8 = float64(1)
aH:
	if base.I32_wrap_i64(ca) == 7 {
		goto aI
	}
	d9 = float64(0)
aJ:
	*(*float64)(unsafe.Add(b, uint32(a)+3904)) = d9
	iS = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = iT
	Fn10157(m, a+3664, a+1992, 594632, 4705296)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cb
	Fn10157(m, a+3664, a+1976, 183536, 4705368)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cd
	Fn10157(m, a+3840, a+1960, 368, 4705440)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	if iU&4294967167 != 67 {
		goto aK
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = iW
aL:
	cf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = 4681425292198150144
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = iZ
	mN = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	*(*float64)(unsafe.Add(b, uint32(a)+3376)) = mN
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = 4693641347419078656
	Fn10143(m, a+3664, 3, a+3360)
	b = m.M
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	mO = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	ag = Fn10106(m, 0, 2)
	b = m.M
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = i2
	Fn10157(m, a+3824, a+1928, 594632, 4705512)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = i4
	Fn10157(m, a+3664, a+1912, 128032, 4705584)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cg
	ea = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = ea
	aT = 3
	Fn9120(m, a+3792, aT)
	b = m.M
	mP = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	k = d + base.I32_trunc_sat_f64_u(mP)
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(cg)
	fv = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(fv)
	fw = 7
	*(*uint8)(unsafe.Add(b, uint32(k)+18)) = uint8(fw)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = ea
	*(*int64)(unsafe.Add(b, uint32(k)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	if aU != 0 {
		goto aM
	}
	fx = Fn10115(m, 627984)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = base.F64_convert_i32_u(fx)
	ch = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ch
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = i7
	Fn9394(m, a+3664, a+1896, 2380560, a+1880)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
aN:
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = i9
	aV = 1864
	Fn10112(m, ag, 0, a+aV)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ag))) = 1
	aW = 4
	Fn9120(m, a+3776, aW)
	b = m.M
	mQ = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	i = d + base.I32_trunc_sat_f64_u(mQ)
	fz = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(fz)
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(i0)
	*(*uint16)(unsafe.Add(b, uint32(i)+18)) = uint16(aV)
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = mO
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4693640935102218240
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = base.F64_convert_i32_u(ag)
	*(*int64)(unsafe.Add(b, uint32(i)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[31])))
	if aX != 0 {
		goto aO
	}
	fA = Fn10115(m, 628024)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = base.F64_convert_i32_u(fA)
	ci = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ci
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = jc
	Fn9394(m, a+3664, a+1848, 2380632, a+1832)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
aP:
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = jk
	Fn9876(m, a+3664, a+1816, a+1800, a+1784, a+1768)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+4016)) = dZ
	cj = int64(*(*uint8)(unsafe.Add(b, uint32(K)+1120)))
	mR = *(*float64)(unsafe.Add(b, uint32(K)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = mR
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cj
	jl = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = jl
	Fn10157(m, a+3664, a+1752, 487464, 4705656)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = ck
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = jn
	Fn8778(m, a+3312, a+1736)
	b = m.M
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	if 1 < uint64(cm+-1) {
		goto aQ
	}
	eb = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) == 1 {
		goto P
	}
Q:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = jB
	Fn10157(m, a+3664, a+1576, 594632, 4705944)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cx
	Fn10157(m, a+3664, a+1560, 183536, 4706016)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cz
	Fn10157(m, a+3664, a+1544, 111736, 4706088)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cC
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = jD
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cB
	Fn8803(m, a+3664, a+1528, a+1512)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jF
aR:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	if 1 < uint64(cD+-1) {
		goto aS
	}
	ed = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	ee = float64(0)
	ah = base.F64_gt(ed, ee) | base.F64_lt(ed, ee) ^ 1
R:
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_convert_i32_u(ah)
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = jJ
	Fn10157(m, a+3664, a+1480, 594632, 4706160)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cE
	Fn1976(m, a+3904, l1, a+1464)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	if jK&4294967167 != 67 {
		goto aT
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = jM
aU:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cH
	*(*int64)(unsafe.Add(b, uint32(aD))) = cH
	*(*int64)(unsafe.Add(b, uint32(aD)+8)) = cG
	cI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4693642721808613376
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4687006138342834176
	aY = a + 3664
	Fn10143(m, aY, 3, a+3248)
	b = m.M
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = jQ
	ai = Fn10106(m, 0, 2)
	b = m.M
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = jS
	Fn10157(m, aY, a+1432, 594632, 4706232)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cJ
	Fn10157(m, a+3664, a+1416, 128032, 4706304)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	mS = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	aZ = 3
	Fn9120(m, a+3664, aZ)
	b = m.M
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = jV
	mT = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	l = d + base.I32_trunc_sat_f64_u(mT)
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(jT)
	fU = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(fU)
	fV = 7
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(fV)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = mS
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[34])))
	if a0 != 0 {
		goto aV
	}
	fW = Fn10115(m, 628160)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(fW)
	cL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cL
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = jY
	Fn9394(m, a+3664, a+1400, 2380704, a+1384)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
aW:
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = j0
	Fn10112(m, ai, 0, a+1368)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ai))) = 1
	a1 = 4
	Fn9120(m, a+3808, a1)
	b = m.M
	mU = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	j = d + base.I32_trunc_sat_f64_u(mU)
	fY = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(fY)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4693642309491752960
	mV = *(*float64)(unsafe.Add(b, uint32(a)+3856))
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = mV
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(j1)
	fZ = 1864
	*(*uint16)(unsafe.Add(b, uint32(j)+18)) = uint16(fZ)
	*(*float64)(unsafe.Add(b, uint32(j)+40)) = base.F64_convert_i32_u(ai)
	*(*int64)(unsafe.Add(b, uint32(j)+48)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	if a2 != 0 {
		goto aX
	}
	f0 = Fn10115(m, 628200)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(f0)
	cM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cM
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j4
	Fn9394(m, a+3664, a+1352, 2380776, a+1336)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
aY:
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = kc
	Fn9876(m, a+3664, a+1320, a+1304, a+1288, a+1272)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ke
	Fn8778(m, a+3200, a+1256)
	b = m.M
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if 1 < uint64(cN+-1) {
		goto aZ
	}
	ef = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) == 1 {
		goto S
	}
T:
	kt = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ku
	Fn10157(m, a+3664, a+1096, 594632, 4706592)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cW
	Fn10157(m, a+3664, a+1080, 183536, 4706664)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cY
	Fn10157(m, a+3664, a+1064, 111736, 4706736)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = c1
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = kw
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c0
	Fn8871(m, a+3664, a+1048, a+1032)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ky
a0:
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = z
	I = *(*float64)(unsafe.Add(b, uint32(a)+3872))
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	c3 = c2 + -1
	if 3 < uint64(c3) {
		goto w
	}
	switch base.I32_wrap_i64(c3) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto a1
	}
	c4 = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(c4) {
		goto a2
	}
	c5 = c4
a3:
	as = c5
U:
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = as
	kA = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = kF
	Fn9927(m, a+3664, 2, X+7349, a+1016, l1, a+1000, a+984, 1, a+3128)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c6
	Fn9115(m, a+3664, a+968)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c8
	Fn10116(m, a+952)
	b = m.M
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Q
	kG = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = kH
	gf = Fn9956(m, a+936, a+920, 0)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf != 0 {
		goto a4
	}
a5:
	kI = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = kJ
	Fn9957(m, a+3664, a+904)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = kN
	gi = Fn9958(m, a+888)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		goto a6
	}
	kO = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = kP
	Fn9477(m, a+3664, a+872)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = kR
a6:
	da = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = db
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = kT
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = da
	Fn10157(m, a+3664, a+856, 183536, 4708464)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = dc
	kU = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = kV
	Fn10157(m, a+3664, a+840, 128032, 4708536)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = df
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = kZ
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = de
	Fn348(m, a+3664, l1, a+824, a+808, a+792)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = R
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = k1
	gp = Fn9956(m, a+776, a+760, 0)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		goto a5
	}
a4:
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	if k2 != 0 {
		goto a7
	}
	mW = *(*float64)(unsafe.Add(b, uint32(a)+4000))
	if base.I32_trunc_sat_f64_u(mW) == 0 {
		goto a8
	}
a7:
	Fn10117(m)
	b = m.M
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = k4
	Fn9116(m, a+3664, a+744)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
a8:
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = k6
	Fn10157(m, a+3664, a+728, 3152, 4713720)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = at
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = k7
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = A
	J = *(*float64)(unsafe.Add(b, uint32(a)+4016))
	dg = at + -1
	if 3 < uint64(dg) {
		goto x
	}
	switch base.I32_wrap_i64(dg) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto a9
	}
	dh = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(dh) {
		goto ba
	}
	di = dh
bb:
	au = di
V:
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = au
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = le
	Fn9927(m, a+3664, 2, X+7352, a+712, l1, a+696, a+680, 1, a+3056)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dj
	Fn9115(m, a+3664, a+664)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dl
	Fn10116(m, a+648)
	b = m.M
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = S
	lf = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = lg
	gv = Fn9956(m, a+632, a+616, 0)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != 0 {
		goto bc
	}
bd:
	lh = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = li
	Fn9957(m, a+3664, a+600)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = lm
	gy = Fn9958(m, a+584)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy == 0 {
		goto be
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = lo
	Fn9477(m, a+3664, a+568)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = lq
be:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = do
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = ls
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dn
	Fn10157(m, a+3664, a+552, 183536, 4713792)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = dp
	lt = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = lu
	Fn10157(m, a+3664, a+536, 128032, 4713864)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = ds
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ly
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dr
	Fn348(m, a+3664, l1, a+520, a+504, a+488)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = T
	lz = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = lz
	lA = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = lA
	gE = Fn9956(m, a+472, a+456, 0)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE == 0 {
		goto bd
	}
bc:
	lB = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	if lB != 0 {
		goto bf
	}
	mX = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.I32_trunc_sat_f64_u(mX) == 0 {
		g = E
		goto O
	}
bf:
	Fn10117(m)
	b = m.M
	lC = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = lD
	Fn9116(m, a+3664, a+440)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	g = E
	goto O
af:
	hP = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hQ
	Fn9207(m, a+3664, a+2520)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = hS
	mG = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	ad = d + base.I32_trunc_sat_f64_u(mG)
	eQ = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(eQ) < 3 {
		goto y
	}
	eR = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(eR) <= 2 {
		goto y
	}
	eS = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+eS)+16))
	if r == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(r) {
		goto bg
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = r
z:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if 1 < uint64(bG+-1) {
		goto bh
	}
	d3 = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) != 1 {
		F = f
		goto k
	}
	goto h
ag:
	if q&4398046511104 != 0 {
		aM = a + 3664
		*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
y:
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = bF
	goto z
bg:
	if r&4398046511104 != 0 {
		aN = a + 3552
		*(*int64)(unsafe.Add(b, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto z
bh:
	if bG == 0 {
		F = f
		goto k
	}
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = hU
	eT = Fn10003(m, a+2504)
	b = m.M
	if eT == 0 {
		F = f
		goto k
	}
	goto h
t:
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = b0
	goto u
s:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	if h6 != 0 {
		goto bi
	}
	mJ = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	if base.I32_trunc_sat_f64_u(mJ) == 0 {
		goto bj
	}
bi:
	Fn10117(m)
	b = m.M
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = h8
	Fn9116(m, a+3664, a+2392)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
bj:
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ia
	Fn10157(m, a+3664, a+2376, 622144, 4714728)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = y
	H = *(*float64)(unsafe.Add(b, uint32(a)+3664))
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	bP = bO + -1
	if 3 < uint64(bP) {
		goto A
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bk
	}
	bQ = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(bQ) {
		goto bl
	}
	bR = bQ
bm:
	ar = bR
W:
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ar
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ii
	Fn9927(m, a+3664, 2, X+7374, a+2360, l1, a+2344, a+2328, 1, a+2984)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bS
	Fn9115(m, a+3664, a+2312)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bU
	Fn10116(m, a+2296)
	b = m.M
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = O
	ij = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ik
	e8 = Fn9956(m, a+2280, a+2264, 0)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 != 0 {
		goto bn
	}
bo:
	il = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = im
	Fn9957(m, a+4032, a+2248)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = io
	fb = Fn9958(m, a+2232)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb == 0 {
		goto bp
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = iq
	Fn9477(m, a+3664, a+2216)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = is
bp:
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = iw
	Fn10157(m, a+3664, a+2200, 183536, 4714800)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bW
	ix = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = iy
	Fn10157(m, a+3664, a+2184, 128032, 4714872)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = bZ
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bY
	Fn348(m, a+3664, l1, a+2168, a+2152, a+2136)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = P
	iD = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = iE
	fh = Fn9956(m, a+2120, a+2104, 0)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto bo
	}
bn:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	if iF != 0 {
		goto bq
	}
	mK = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	if base.I32_trunc_sat_f64_u(mK) == 0 {
		e = B
		goto J
	}
bq:
	Fn10117(m)
	b = m.M
	iG = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = iH
	Fn9116(m, a+3664, a+2088)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	e = B
	goto J
aD:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = h3
	Fn9207(m, a+3856, a+2424)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	mI = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	af = d + base.I32_trunc_sat_f64_u(mI)
	e0 = *(*int32)(unsafe.Add(b, uint32(af)))
	if uint32(e0) < 3 {
		goto B
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if uint32(e1) <= 2 {
		goto B
	}
	e2 = *(*int32)(unsafe.Add(b, uint32(af)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+e2)+16))
	if t == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(t) {
		goto br
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = t
C:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	if 1 < uint64(bN+-1) {
		goto bs
	}
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) != 1 {
		D = a + 3856
		E = g
		goto v
	}
	goto s
aE:
	if s&4398046511104 != 0 {
		aQ = a + 3664
		*(*int64)(unsafe.Add(b, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto u
B:
	bM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bM
	goto C
br:
	if t&4398046511104 != 0 {
		aR = a + 3408
		*(*int64)(unsafe.Add(b, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto C
bs:
	aS = a + 3856
	if bN == 0 {
		D = aS
		E = g
		goto v
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = h5
	e3 = Fn10003(m, a+2408)
	b = m.M
	if e3 == 0 {
		D = aS
		E = g
		goto v
	}
	goto s
A:
	ar = bO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto W
bk:
	if base.F64_ge(H, float64(0)) == 0 {
		goto bt
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto A
	}
bt:
	ib = Fn9997(m, H)
	b = m.M
	ar = ib
	goto W
bl:
	bR = 9221120237041090560
	goto bm
aG:
	d8 = float64(0)
	goto aH
aI:
	d9 = d8
	goto aJ
aK:
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = iY
	Fn9072(m, a+3664, a+1944)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto aL
aM:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(aU)
	goto aN
aO:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(aX)
	goto aP
P:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = co
	cp = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = cp
	cq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cq
	Fn9303(m, a+3664, a+1704, a+1688, -1535856657)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = jt
	Fn10157(m, a+3664, a+1672, 594632, 4705728)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cr
	Fn10157(m, a+3664, a+1656, 183536, 4705800)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ct
	Fn10157(m, a+3664, a+1640, 111736, 4705872)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = cw
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = jx
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cv
	Fn9870(m, a+3664, a+1624, a+1608, a+1592)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jz
	goto aR
aQ:
	if cm == 0 {
		goto Q
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = jp
	fE = Fn10003(m, a+1720)
	b = m.M
	if fE == 0 {
		goto Q
	}
	goto P
aS:
	if base.B2i32(cD == 0) != 0 {
		ah = 1
		goto R
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = jH
	fO = Fn10003(m, a+1496)
	b = m.M
	ah = base.B2i32(fO == 0)
	goto R
aT:
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = jO
	Fn9072(m, a+3664, a+1448)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto aU
aV:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(a0)
	goto aW
aX:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(a2)
	goto aY
S:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cP
	cQ = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cR
	Fn9303(m, a+3664, a+1224, a+1208, -130334799)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = kk
	Fn10157(m, a+3968, a+1192, 594632, 4706376)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = km
	Fn10157(m, a+3664, a+1176, 183536, 4706448)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cS
	Fn10157(m, a+3664, a+1160, 111736, 4706520)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = cV
	kn = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = kq
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cU
	Fn9870(m, a+3664, a+1144, a+1128, a+1112)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ks
	goto a0
aZ:
	if cN == 0 {
		goto T
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = kg
	f3 = Fn10003(m, a+1240)
	b = m.M
	if f3 == 0 {
		goto T
	}
	goto S
w:
	as = c2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto U
a1:
	if base.F64_ge(I, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto w
	}
bu:
	kz = Fn9997(m, I)
	b = m.M
	as = kz
	goto U
a2:
	c5 = 9221120237041090560
	goto a3
x:
	au = at<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto V
a9:
	if base.F64_ge(J, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto x
	}
bv:
	k8 = Fn9997(m, J)
	b = m.M
	au = k8
	goto V
ba:
	di = 9221120237041090560
	goto bb
m:
	dF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = dF
	goto n
l:
	lY = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	if lY != 0 {
		goto bw
	}
	m0 = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	if base.I32_trunc_sat_f64_u(m0) == 0 {
		f = F
		goto M
	}
bw:
	Fn10117(m)
	b = m.M
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = lZ
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l3
	Fn9116(m, a+3664, a+248)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	f = F
	goto M
ak:
	lS = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = lT
	Fn9207(m, a+3664, a+280)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = lV
	mZ = *(*float64)(unsafe.Add(b, uint32(a)+3984))
	ak = d + base.I32_trunc_sat_f64_u(mZ)
	gQ = *(*int32)(unsafe.Add(b, uint32(ak)))
	if uint32(gQ) < 3 {
		goto D
	}
	gR = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(gR) <= 2 {
		goto D
	}
	gS = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+gS)+16))
	if v == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(v) {
		goto bx
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = v
E:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if 1 < uint64(dE+-1) {
		goto by
	}
	eh = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) != 1 {
		L = h
		goto o
	}
	goto l
al:
	if u&4398046511104 != 0 {
		a5 = a + 3664
		*(*int64)(unsafe.Add(b, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
D:
	dD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = dD
	goto E
bx:
	if v&4398046511104 != 0 {
		a6 = a + 3504
		*(*int64)(unsafe.Add(b, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto E
by:
	if dE == 0 {
		L = h
		goto o
	}
	lW = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = lX
	gT = Fn10003(m, a+264)
	b = m.M
	if gT == 0 {
		L = h
		goto o
	}
	goto l
an:
	m1 = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	dK = 0
	if G == 72 {
		V = dK
		goto F
	}
	if G == 195 {
		V = dK
		goto F
	}
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = l7
	Fn9115(m, a+3664, a+216)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dL
	Fn10116(m, a+200)
	b = m.M
	m2 = *(*float64)(unsafe.Add(b, uint32(a)+3936))
	a7 = base.I32_trunc_sat_f64_u(m2)
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	dN = ay & 4294967295
	if dN != 0 {
		goto bz
	}
	if a7 == 0 {
		V = ay
		goto F
	}
bz:
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l9
	Fn8912(m, a+3664, a+168)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = md
	Fn9207(m, a+3920, a+152)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ba = base.B2i32(dN == 0) | base.B2i32(a7 != 0)
	dW = ay
	goto aq
F:
	dO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dO
	if G != 72 {
		az = V
		goto ao
	}
	a8 = base.I32_trunc_sat_f64_u(m1)
	al = d + a8
	gZ = *(*int32)(unsafe.Add(b, uint32(al)))
	if uint32(gZ) < 2 {
		goto G
	}
	g0 = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(g0) <= 1 {
		goto G
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(al)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+g1)+8))
	if w == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(w) {
		goto bA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = w
H:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = dQ
	me = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = me
	if base.I32_wrap_i64(dQ) != 0 {
		goto bB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = base.F64_convert_i32_u(a8)
	dR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dR
	mf = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = mf
	Fn9424(m, a+3888, a+184, 1)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
bB:
	mg = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = mh
	aA = V
	goto N
G:
	dP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = dP
	goto H
bA:
	if w&4398046511104 != 0 {
		a9 = a + 3664
		*(*int64)(unsafe.Add(b, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto H
ap:
	dU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = dU
	dV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = dV
	mk = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ml
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dV
	Fn9878(m, a+3664, a+136, a+120)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = mn
	aA = az
	goto N
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dK, b, dL, dM, c, aO, dN, dO, dP, dQ, dR, dS, dT, aP, dU, dV int32
	var t, dW, dX, aQ, dY, dZ, aR, u, v, aS, d0, w, d1, aT, d2, d3 int32
	var d4, d5, x, d6, d7, aU, d8, d9, y, z, aV, ea, A, eb, aW, ec int32
	var ed, aX, o, aY, ee, ef, aZ, j, eg, a0, eh, ei, ej, ek, el, em int32
	var en, B, eo, a1, ep, eq, C, er, a2, es, et, a3, p, eu, a4, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, D, eE, a5, eF, eG, eH, eI, au int32
	var q, a6, eJ, eK, a7, r, a8, eL, eM, a9, e, eN, eO, ba, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, E, eX, bb, eY, eZ, F, e0, bc, e1, e2 int32
	var bd, k, e3, be, e4, e5, e6, e7, e8, e9, fa, fb, G, fc, bf, fd int32
	var fe, bg, l, ff, bh, fg, fh, fi, fj, fk, fl, bi, av, bj, s, fm int32
	var bk, fn, fo, H, fp, bl, fq, fr, fs, ft, bm, n, fu, bn, fv, fw int32
	var fx, fy, fz, fA, fB, I, fC, bo, fD, fE, J, fF, bp, fG, fH, fI int32
	var bq, h, br, bs, fJ, fK, fL, fM, fN, fO, fP, K, fQ, bt, fR, fS int32
	var L, fT, bu, fU, fV, fW, bv, i, bw, bx, fX, fY, fZ, f0, f1, N int32
	var f2, f3, by, f4, f5, f6, f7, f8, f9, ga, gb, O, gc, bz, gd, ge int32
	var P, gf, bA, gg, gh, gi, bB, f, gj, gk, bC, gl, gm, gn, gp, gq int32
	var gr, gs, gt, Q, gu, bD, gv, gw, R, gx, bE, gy, gz, gA, bF, g int32
	var gB, gC, bG, gD, gE, gF, gG, gH, S, gI, gJ, bH, gK, gL, gM, gN int32
	var gO, T, gP, gQ, bI, gR, gS, gT int32
	var d, bJ, gU, gV, gW, gX, U, bK, bL, gY, gZ, g0, g1, g2, g3, g4 int64
	var aw, bM, g5, g6, g7, g8, g9, bN, ha, hb, hc, hd, bO, he, hf, hg int64
	var hh, hi, bP, hj, hk, hl, hm, hn, bQ, ho, hp, hq, hr, bR, hs, ht int64
	var hu, hv, hw, hx, hy, bS, hz, hA, hB, hC, hD, hE, bT, hF, hG, hH int64
	var V, bU, bV, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, W, bW, bX, bY int64
	var bZ, hR, hS, hT, b0, hU, hV, hW, hX, hY, hZ, h0, h1, b1, h2, h3 int64
	var h4, h5, h6, h7, b2, h8, h9, ia, X, b3, b4, ib, ic, id, ie, ig int64
	var ih, ii, ax, ij, ik, ay, az, Y, b5, b6, il, im, in, io, ip, b7 int64
	var iq, ir, is, it, iu, iv, iw, aA, aB, Z, b8, b9, ix, iy, iz, iA int64
	var iB, ca, iC, iD, iE, iF, iG, iH, iI, cb, iJ, iK, iL, iM, iN, iO int64
	var cc, iP, iQ, iR, aa, cd, ce, iS, iT, iU, iV, iW, iX, iY, cf, iZ int64
	var i0, cg, ch, ab, ci, cj, i1, i2, i3, i4, i5, ck, i6, i7, i8, i9 int64
	var ja, jb, cl, jc, jd, je, jf, jg, jh, cm, ji, jj, jk, ac, cn, co int64
	var jl, jm, jn, jo, jp, jq, jr, cp, js, jt, aC, aD, ad, cq, ae, cr int64
	var ju, jv, jw, jx, jy, cs, jz, jA, jB, jC, jD, jE, jF, jG, ct, jH int64
	var jI, jJ, af, cu, cv, jK, jL, jM, jN, jO, jP, jQ, jR, jS, aE, aF int64
	var ag, cw, ah, cx, jT, jU, jV, jW, jX, cy, jY, jZ, j0, j1, j2, j3 int64
	var j4, j5, cz, j6, j7, j8, j9, ka, cA, kb, kc, kd, cB, ke, kf, kg int64
	var ai, cC, cD, kh, ki, kj, kk, kl, km, kn, ko, kp, aG, aH, aj, cE int64
	var cF, kq, kr, ks, kt, ku, cG, kv, kw, kx, ky, kz, kA, kB, kC, cH int64
	var kD, kE, kF, kG, kH, kI, kJ, kK, cI, kL, kM, kN, ak, cJ, cK, kO int64
	var kP, kQ, kR, kS, kT, kU, kV, kW, aI, aJ, al, cL, cM, kX, kY, kZ int64
	var k0, k1, cN, k2, k3, k4, k5, k6, k7, k8, k9, cO, la, lb, lc, ld int64
	var le, lf, lg, lh, cP, li, lj, lk, am, cQ, cR, ll, lm, ln, lo, lp int64
	var lq, lr, ls, lt, cS, lu, lv, lw, an, cT, cU, lx, ly, lz, lA, lB int64
	var lC, lD, cV, lE, lF, aK, aL, ao, cW, cX, lG, lH, lI, lJ, lK, cY int64
	var lL, lM, lN, lO, lP, lQ, lR, lS, cZ, lT, lU, lV, lW, lX, lY, lZ int64
	var l3, c0, l4, l5, l6, ap, c1, c2, l7, l8, l9, ma, mb, mc, md, c3 int64
	var me, mf, aM, aN, aq, c4, c5, mg, mh, mi, mj, mk, c6, ml, mm, mn int64
	var mo, mp, mq, mr, ms, c7, mt, mu, mv, mw, mx, my, mz, mA, c8, mB int64
	var mC, mD, ar, c9, da, mE, mF, mG, mH, mI, mJ, mK, mL, mM, db, mN int64
	var mO, mP, as, dc, dd, mQ, mR, mS, mT, mU, mV, mW, mX, mY, de, mZ int64
	var m0, m1, at, df, dg, m2, m3, m4, m5, dh int64
	var m6, m7, m8, di, dj, dk, m9, na, nb, dl, nc, nd, ne, nf, ng, nh float64
	var ni, nj, nk, dm, nl, nm, nn, no, np, nq, nr, dn, do, dp, ns, nt float64
	var nu, nv, nw, nx, ny, nz, nA, nB, dq, dr, nC, nD, nE, nF, nG, nH float64
	var nI, ds, dt, nJ, nK, nL, nM, nN, du, nO, nP, nQ, nR, dv, dw, nS float64
	var nT, nU, dx, nV, nW, nX, nY, dy, nZ, n0, n1, dz, n2, n3, n4, n5 float64
	var dA, n6, n7, n8, dB, n9, oa, dC, dD, ob, oc, od, oe, dE, of, og float64
	var oh, dF, dG, oi, oj, ok, ol, dH, om, on, oo, dI, op, oq, dJ, or float64
	dK = m.G0
	b = dK - 6864
	m.G0 = b
	if 33030144 <= uint32(b+4816) {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dL-(b+4816)) < 131073 {
		goto b
	}
	Fn8678(m, b+4816)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = c + l1
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+384)))
	m6 = *(*float64)(unsafe.Add(a, uint32(aO)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = d
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	Fn9881(m, b+4800, b+3056, b+3040)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gW
	Fn10157(m, b+4768, b+3024, 6328, 2747616)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = gX
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = m7
	Fn9120(m, b+4768, 2)
	a = m.M
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = U
	bK = 4681446732674891776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bL
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g1
	Fn9876(m, b+4704, b+3008, b+2992, b+2976, b+2960)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = g3
	Fn10157(m, b+4704, b+2944, 6328, 2747688)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = g4
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = m8
	dR = Fn10115(m, 167536)
	a = m.M
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aw
	di = base.F64_convert_i32_u(dR)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = di
	dS = Fn10115(m, 167568)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aw
	dj = base.F64_convert_i32_u(dS)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dj
	dT = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	dU = Fn10113(m, aP+462, dT)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(dU)
	dV = Fn10115(m, 167592)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aw
	dk = base.F64_convert_i32_u(dV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dk
	Fn9120(m, b+4704, 2)
	a = m.M
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	t = c + base.I32_trunc_sat_f64_u(m9)
	dW = 72
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(dW)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = dk
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(dX)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	if aQ != 0 {
		goto c
	}
	dY = Fn10115(m, 167616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.F64_convert_i32_u(dY)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bM
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = g7
	Fn9394(m, b+4432, b+2928, 2150592, b+2912)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	u = Fn10049(m, aR, 72)
	a = m.M
	v = c + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = g9
	Fn10109(m, u, aS, b+2896)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = base.F64_convert_i32_u(u)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bN
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hc
	Fn9309(m, b+4688, b+2880, b+2864)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Fn9120(m, b+4672, 2)
	a = m.M
	na = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	w = c + base.I32_trunc_sat_f64_u(na)
	nb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = nb
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(hd)
	d1 = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(d1)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if aT != 0 {
		goto e
	}
	d2 = Fn10115(m, 167640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_convert_i32_u(d2)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bO
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hg
	Fn9394(m, b+4432, b+2848, 2150664, b+2832)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
f:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = hi
	d4 = Fn10113(m, aP+463, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(d4)
	d5 = Fn10115(m, 167664)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 72
	dl = base.F64_convert_i32_u(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dl
	Fn9120(m, b+4608, 2)
	a = m.M
	nc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	x = c + base.I32_trunc_sat_f64_u(nc)
	d6 = 72
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(d6)
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = dl
	d7 = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(d7)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	if aU != 0 {
		goto g
	}
	d8 = Fn10115(m, 167688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = base.F64_convert_i32_u(d8)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bP
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hl
	Fn9394(m, b+4432, b+2816, 2150736, b+2800)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
h:
	y = Fn10049(m, aR, 72)
	a = m.M
	z = c + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hn
	Fn10109(m, y, aV, b+2784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = base.F64_convert_i32_u(y)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bQ
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hq
	Fn9309(m, b+4592, b+2768, b+2752)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn9120(m, b+4576, 2)
	a = m.M
	nd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	A = c + base.I32_trunc_sat_f64_u(nd)
	ne = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = ne
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(hr)
	eb = 1
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(eb)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if aW != 0 {
		goto i
	}
	ec = Fn10115(m, 167712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(ec)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bR
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hu
	Fn9394(m, b+4432, b+2736, 2150808, b+2720)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
j:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = hw
	aX = 2
	Fn9120(m, b+4544, aX)
	a = m.M
	nf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	o = c + base.I32_trunc_sat_f64_u(nf)
	ng = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ng
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(hx)
	nh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = nh
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(hy)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	if aY != 0 {
		goto k
	}
	ee = Fn10115(m, 167736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = base.F64_convert_i32_u(ee)
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bS
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hB
	Fn9394(m, b+4432, b+2704, 2150880, b+2688)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
l:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hD
	aZ = 3
	Fn9120(m, b+4512, aZ)
	a = m.M
	ni = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	j = c + base.I32_trunc_sat_f64_u(ni)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = dj
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = di
	eg = 18504
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(eg)
	nj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = nj
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(hE)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if a0 != 0 {
		goto m
	}
	eh = Fn10115(m, 167768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = base.F64_convert_i32_u(eh)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bT
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hH
	Fn9394(m, b+4432, b+2672, 2150952, b+2656)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
n:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = V
	bU = 4681484116070236160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = bV
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bV
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hL
	Fn9876(m, b+4432, b+2640, b+2624, b+2608, b+2592)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hN
	Fn10157(m, b+4432, b+2576, 6328, 2747760)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = hO
	nk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = nk
	el = Fn10115(m, 167808)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 72
	dm = base.F64_convert_i32_u(el)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dm
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hQ
	Fn10157(m, b+4752, b+2560, 129072, 2747832)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = W
	bW = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bY
	Fn9870(m, b+4720, b+2544, b+2528, b+2512)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn9120(m, b+4432, 2)
	a = m.M
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = hS
	nl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	B = c + base.I32_trunc_sat_f64_u(nl)
	nm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = nm
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(hT)
	eo = 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eo)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	if a1 != 0 {
		goto o
	}
	ep = Fn10115(m, 167832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(ep)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b0
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hW
	Fn9394(m, b+4432, b+2496, 2151024, b+2480)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
p:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hY
	Fn9120(m, b+4432, 2)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = h0
	nn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	C = c + base.I32_trunc_sat_f64_u(nn)
	no = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = no
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(h1)
	er = 1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(er)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	if a2 != 0 {
		goto q
	}
	es = Fn10115(m, 167856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.F64_convert_i32_u(es)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h4
	Fn9394(m, b+4432, b+2464, 2151096, b+2448)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
r:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = h6
	a3 = 2
	Fn9120(m, b+4640, a3)
	a = m.M
	np = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	p = c + base.I32_trunc_sat_f64_u(np)
	eu = 72
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(eu)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = dm
	nq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = nq
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(h7)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if a4 != 0 {
		goto s
	}
	ev = Fn10115(m, 167880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(ev)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b2
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ia
	Fn9394(m, b+4432, b+2432, 2151168, b+2416)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
t:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = X
	b3 = 4681653990616727552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b4
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b4
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ie
	Fn9876(m, b+4432, b+2400, b+2384, b+2368, b+2352)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ih
	Fn10157(m, b+4432, b+2336, 6328, 2747904)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ii
	nr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = nr
	ez = Fn10115(m, 167912)
	a = m.M
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ax
	dn = base.F64_convert_i32_u(ez)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dn
	eA = Fn10115(m, 167936)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ax
	do = base.F64_convert_i32_u(eA)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = do
	eB = Fn10115(m, 167968)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ax
	dp = base.F64_convert_i32_u(eB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dp
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ik
	Fn10157(m, b+4432, b+2320, 129072, 2747976)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ay
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Y
	b5 = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ay
	Fn9870(m, b+4432, b+2304, b+2288, b+2272)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = im
	Fn9120(m, b+4432, 2)
	a = m.M
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = io
	ns = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	D = c + base.I32_trunc_sat_f64_u(ns)
	nt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = nt
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ip)
	eE = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(eE)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	if a5 != 0 {
		goto u
	}
	eF = Fn10115(m, 167992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(eF)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b7
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = is
	Fn9394(m, b+4432, b+2256, 2151240, b+2240)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
v:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iw
	Fn10157(m, b+4432, b+2224, 129440, 2748048)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aA
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Z
	b8 = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b8
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aA
	Fn9870(m, b+4432, b+2208, b+2192, b+2176)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = iy
	au = 2
	Fn9120(m, b+4432, au)
	a = m.M
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = iA
	nu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	q = c + base.I32_trunc_sat_f64_u(nu)
	nv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = nv
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(iB)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(au)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	if a6 != 0 {
		goto w
	}
	eJ = Fn10115(m, 168016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(eJ)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ca
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iE
	Fn9394(m, b+4432, b+2160, 2151312, b+2144)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
x:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = iG
	a7 = 2
	Fn9120(m, b+4560, a7)
	a = m.M
	nw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	r = c + base.I32_trunc_sat_f64_u(nw)
	nx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = nx
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(iH)
	ny = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = ny
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(iI)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	if a8 != 0 {
		goto y
	}
	eL = Fn10115(m, 168048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(eL)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cb
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iL
	Fn9394(m, b+4432, b+2128, 2151384, b+2112)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
z:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iN
	a9 = 4
	Fn9120(m, b+4528, a9)
	a = m.M
	nz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	e = c + base.I32_trunc_sat_f64_u(nz)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = do
	eN = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(eN)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dn
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dp
	eO = 18504
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(eO)
	nA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = nA
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(iO)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	if ba != 0 {
		goto A
	}
	eP = Fn10115(m, 168080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(eP)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cc
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iR
	Fn9394(m, b+4432, b+2096, 2151456, b+2080)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
B:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = aa
	cd = 4681662236953935872
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ce
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ce
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iV
	Fn9876(m, b+4432, b+2064, b+2048, b+2032, b+2016)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iX
	Fn10157(m, b+4432, b+2000, 6328, 2748120)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = iY
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = nB
	eT = Fn10115(m, 168128)
	a = m.M
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cf
	dq = base.F64_convert_i32_u(eT)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dq
	eU = Fn10115(m, 168152)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cf
	dr = base.F64_convert_i32_u(eU)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dr
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = i0
	Fn10157(m, b+4736, b+1984, 129072, 2748192)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ch
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ab
	ci = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cg
	Fn9870(m, b+4432, b+1968, b+1952, b+1936)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = i2
	Fn9120(m, b+4432, 2)
	a = m.M
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = i4
	nC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	E = c + base.I32_trunc_sat_f64_u(nC)
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = nD
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(i5)
	eX = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(eX)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	if bb != 0 {
		goto C
	}
	eY = Fn10115(m, 168176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(eY)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ck
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i8
	Fn9394(m, b+4432, b+1920, 2151528, b+1904)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
D:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ja
	Fn9120(m, b+4656, 2)
	a = m.M
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	F = c + base.I32_trunc_sat_f64_u(nE)
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = nF
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(jb)
	e0 = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(e0)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	if bc != 0 {
		goto E
	}
	e1 = Fn10115(m, 168200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(e1)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cl
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = je
	Fn9394(m, b+4432, b+1888, 2151600, b+1872)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
F:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = jg
	bd = 3
	Fn9120(m, b+4624, bd)
	a = m.M
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	k = c + base.I32_trunc_sat_f64_u(nG)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = dr
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = dq
	e3 = 18504
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(e3)
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = nH
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(jh)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	if be != 0 {
		goto G
	}
	e4 = Fn10115(m, 168224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(e4)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cm
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jk
	Fn9394(m, b+4432, b+1856, 2151672, b+1840)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
H:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ac
	cn = 4681715013512069120
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = co
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = co
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jo
	Fn9876(m, b+4432, b+1824, b+1808, b+1792, b+1776)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jq
	Fn10157(m, b+4432, b+1760, 6328, 2748264)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = jr
	nI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = nI
	e8 = Fn10115(m, 168264)
	a = m.M
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cp
	ds = base.F64_convert_i32_u(e8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ds
	e9 = Fn10115(m, 168288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cp
	dt = base.F64_convert_i32_u(e9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dt
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jt
	Fn10157(m, b+4432, b+1744, 129888, 2748336)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aC
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ad
	cq = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cq
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ae
	cr = 4682098193314349056
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cr
	Fn9876(m, b+4432, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = jv
	Fn9120(m, b+4432, 2)
	a = m.M
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = jx
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	G = c + base.I32_trunc_sat_f64_u(nJ)
	nK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(G)+24)) = nK
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(jy)
	fc = 1
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(fc)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	if bf != 0 {
		goto I
	}
	fd = Fn10115(m, 168312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(fd)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cs
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jB
	Fn9394(m, b+4432, b+1664, 2151744, b+1648)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
J:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = jD
	bg = 3
	Fn9120(m, b+4432, bg)
	a = m.M
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jF
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	l = c + base.I32_trunc_sat_f64_u(nL)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = dt
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ds
	ff = 18504
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ff)
	nM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = nM
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(jG)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	if bh != 0 {
		goto K
	}
	fg = Fn10115(m, 168336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(fg)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ct
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jJ
	Fn9394(m, b+4432, b+1632, 2151816, b+1616)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
L:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = af
	cu = 4681744700326019072
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cv
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cv
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jN
	Fn9876(m, b+4432, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jP
	Fn10157(m, b+4432, b+1536, 6328, 2748408)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = jQ
	nN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = nN
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jS
	Fn10157(m, b+4432, b+1520, 128800, 2748480)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aE
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ag
	cw = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = cw
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ah
	cx = 4682098193314349056
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cx
	Fn9876(m, b+4432, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jU
	bi = 0
	av = 2
	bj = Fn10106(m, bi, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bj))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 72
	du = base.F64_convert_i32_u(bj)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = du
	Fn9120(m, b+4432, av)
	a = m.M
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = jW
	nO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	s = c + base.I32_trunc_sat_f64_u(nO)
	nP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = nP
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(jX)
	fm = 72
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(fm)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = du
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(av)
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	if bk != 0 {
		goto M
	}
	fn = Fn10115(m, 168376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(fn)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cy
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j0
	Fn9394(m, b+4432, b+1440, 2151888, b+1424)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
N:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = j2
	Fn9120(m, b+4432, 2)
	a = m.M
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = j4
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	H = c + base.I32_trunc_sat_f64_u(nQ)
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(H)+24)) = nR
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(j5)
	fp = 1
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(fp)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	if bl != 0 {
		goto O
	}
	fq = Fn10115(m, 168408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(fq)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cz
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j8
	Fn9394(m, b+4432, b+1408, 2151960, b+1392)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
P:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ka
	fs = Fn10115(m, 168432)
	a = m.M
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cA
	dv = base.F64_convert_i32_u(fs)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dv
	ft = Fn10115(m, 168456)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cA
	dw = base.F64_convert_i32_u(ft)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dw
	bm = 3
	Fn9120(m, b+4432, bm)
	a = m.M
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = kc
	nS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	n = c + base.I32_trunc_sat_f64_u(nS)
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = nT
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(kd)
	fu = 18504
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(fu)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dv
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = dw
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if bn != 0 {
		goto Q
	}
	fv = Fn10115(m, 168480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(fv)
	cB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cB
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kg
	Fn9394(m, b+4432, b+1376, 2152032, b+1360)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
R:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ai
	cC = 4681733155453927424
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cD
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cD
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kk
	Fn9876(m, b+4432, b+1344, b+1328, b+1312, b+1296)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = km
	Fn10157(m, b+4432, b+1280, 6328, 2748552)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = kn
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = nU
	fz = Fn10115(m, 168520)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 72
	dx = base.F64_convert_i32_u(fz)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dx
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = kp
	Fn10157(m, b+4432, b+1264, 129440, 2748624)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aG
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aj
	cE = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aG
	Fn9870(m, b+4432, b+1248, b+1232, b+1216)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = kr
	Fn9120(m, b+4432, 2)
	a = m.M
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = kt
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	I = c + base.I32_trunc_sat_f64_u(nV)
	nW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = nW
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(ku)
	fC = 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(fC)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	if bo != 0 {
		goto S
	}
	fD = Fn10115(m, 168544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(fD)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cG
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kx
	Fn9394(m, b+4432, b+1200, 2152104, b+1184)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
T:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = kz
	Fn9120(m, b+4432, 2)
	a = m.M
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = kB
	nX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	J = c + base.I32_trunc_sat_f64_u(nX)
	nY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = nY
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(kC)
	fF = 1
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(fF)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	if bp != 0 {
		goto U
	}
	fG = Fn10115(m, 168568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(fG)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cH
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kF
	Fn9394(m, b+4432, b+1168, 2152176, b+1152)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
V:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kH
	fI = Fn10115(m, 168592)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 72
	dy = base.F64_convert_i32_u(fI)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dy
	bq = 3
	Fn9120(m, b+4432, bq)
	a = m.M
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = kJ
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	h = c + base.I32_trunc_sat_f64_u(nZ)
	br = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dx
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = n0
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(kK)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dy
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bq)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	if bs != 0 {
		goto W
	}
	fJ = Fn10115(m, 168640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(fJ)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cI
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kN
	Fn9394(m, b+4432, b+1136, 2152248, b+1120)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
X:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ak
	cJ = 4681583072116736000
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cK
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cK
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kR
	Fn9876(m, b+4432, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kT
	Fn10157(m, b+4432, b+1040, 6328, 2748696)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = kU
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = n1
	fN = Fn10115(m, 168680)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 72
	dz = base.F64_convert_i32_u(fN)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dz
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kW
	Fn10157(m, b+4432, b+1024, 129072, 2748768)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aI
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = al
	cL = 4681488514116747264
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aI
	Fn9870(m, b+4432, b+1008, b+992, b+976)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = kY
	Fn9120(m, b+4432, 2)
	a = m.M
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = k0
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	K = c + base.I32_trunc_sat_f64_u(n2)
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(K)+24)) = n3
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(k1)
	fQ = 1
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(fQ)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	if bt != 0 {
		goto Y
	}
	fR = Fn10115(m, 168704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(fR)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k4
	Fn9394(m, b+4432, b+960, 2152320, b+944)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
Z:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = k6
	Fn9120(m, b+4432, 2)
	a = m.M
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = k8
	n4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	L = c + base.I32_trunc_sat_f64_u(n4)
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(L)+24)) = n5
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(k9)
	fT = 1
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(fT)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	if bu != 0 {
		goto aa
	}
	fU = Fn10115(m, 168728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(fU)
	cO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lc
	Fn9394(m, b+4432, b+928, 2152392, b+912)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
ab:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = le
	fW = Fn10115(m, 168752)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 72
	dA = base.F64_convert_i32_u(fW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = dA
	bv = 3
	Fn9120(m, b+4432, bv)
	a = m.M
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = lg
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	i = c + base.I32_trunc_sat_f64_u(n6)
	bw = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dz
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = n7
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(lh)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bw)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dA
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bv)
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	if bx != 0 {
		goto ac
	}
	fX = Fn10115(m, 168776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(fX)
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cP
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lk
	Fn9394(m, b+4432, b+896, 2152464, b+880)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
ad:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = am
	cQ = 4681746349593460736
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cR
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cR
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lo
	Fn9876(m, b+4432, b+864, b+848, b+832, b+816)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lq
	Fn10157(m, b+4432, b+800, 6328, 2748840)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = lr
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = n8
	f1 = Fn10115(m, 168816)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 72
	dB = base.F64_convert_i32_u(f1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dB
	Fn9120(m, b+4432, 2)
	a = m.M
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = lt
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	N = c + base.I32_trunc_sat_f64_u(n9)
	f2 = 72
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(f2)
	*(*float64)(unsafe.Add(a, uint32(N)+24)) = dB
	f3 = 1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(f3)
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	if by != 0 {
		goto ae
	}
	f4 = Fn10115(m, 168840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(f4)
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = lw
	Fn9394(m, b+4432, b+784, 2152536, b+768)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
af:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = an
	cT = 4681751297395785728
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cU
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cU
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lA
	Fn9876(m, b+4432, b+752, b+736, b+720, b+704)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lC
	Fn10157(m, b+4432, b+688, 6328, 2748912)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = lD
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = oa
	f8 = Fn10115(m, 168864)
	a = m.M
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = cV
	dC = base.F64_convert_i32_u(f8)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dC
	f9 = Fn10115(m, 168888)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cV
	dD = base.F64_convert_i32_u(f9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lF
	Fn10157(m, b+4432, b+672, 129072, 2748984)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aK
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ao
	cW = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	Fn9870(m, b+4432, b+656, b+640, b+624)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = lH
	Fn9120(m, b+4432, 2)
	a = m.M
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lJ
	ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	O = c + base.I32_trunc_sat_f64_u(ob)
	oc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(O)+24)) = oc
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(lK)
	gc = 1
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(gc)
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	if bz != 0 {
		goto ag
	}
	gd = Fn10115(m, 168912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(gd)
	cY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cY
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lN
	Fn9394(m, b+4432, b+608, 2152608, b+592)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
ah:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lP
	Fn9120(m, b+4432, 2)
	a = m.M
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = lR
	od = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	P = c + base.I32_trunc_sat_f64_u(od)
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(P)+24)) = oe
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(P)+16)) = uint8(lS)
	gf = 1
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(gf)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	if bA != 0 {
		goto ai
	}
	gg = Fn10115(m, 168936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(gg)
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cZ
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lV
	Fn9394(m, b+4432, b+576, 2152680, b+560)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
aj:
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = lX
	gi = Fn10115(m, 168960)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 72
	dE = base.F64_convert_i32_u(gi)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dE
	bB = 4
	Fn9120(m, b+4432, bB)
	a = m.M
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = lZ
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	f = c + base.I32_trunc_sat_f64_u(of)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dD
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dC
	gj = 18504
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gj)
	og = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = og
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(l3)
	gk = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(gk)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = dE
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	if bC != 0 {
		goto ak
	}
	gl = Fn10115(m, 168984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(gl)
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c0
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l6
	Fn9394(m, b+4432, b+544, 2152752, b+528)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
al:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ap
	c1 = 4681771638360899584
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c1
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c2
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c2
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ma
	Fn9876(m, b+4432, b+512, b+496, b+480, b+464)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mc
	Fn10157(m, b+4432, b+448, 6328, 2749056)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = md
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = oh
	gq = Fn10115(m, 169032)
	a = m.M
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c3
	dF = base.F64_convert_i32_u(gq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dF
	gr = Fn10115(m, 169056)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c3
	dG = base.F64_convert_i32_u(gr)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dG
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mf
	Fn10157(m, b+4432, b+432, 129072, 2749128)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aM
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aq
	c4 = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c4
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	Fn9870(m, b+4432, b+416, b+400, b+384)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = mh
	Fn9120(m, b+4432, 2)
	a = m.M
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = mj
	oi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	Q = c + base.I32_trunc_sat_f64_u(oi)
	oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(Q)+24)) = oj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(mk)
	gu = 1
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(gu)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	if bD != 0 {
		goto am
	}
	gv = Fn10115(m, 169080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(gv)
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mn
	Fn9394(m, b+4432, b+368, 2152824, b+352)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
an:
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mp
	Fn9120(m, b+4432, 2)
	a = m.M
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mr
	ok = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	R = c + base.I32_trunc_sat_f64_u(ok)
	ol = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = ol
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(ms)
	gx = 1
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(gx)
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	if bE != 0 {
		goto ao
	}
	gy = Fn10115(m, 169104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(gy)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c7
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mv
	Fn9394(m, b+4432, b+336, 2152896, b+320)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
ap:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = mx
	gA = Fn10115(m, 169128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 72
	dH = base.F64_convert_i32_u(gA)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dH
	bF = 4
	Fn9120(m, b+4432, bF)
	a = m.M
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = mz
	om = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	g = c + base.I32_trunc_sat_f64_u(om)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dG
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dF
	gB = 18504
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(gB)
	on = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = on
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(mA)
	gC = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(gC)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = dH
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	if bG != 0 {
		goto aq
	}
	gD = Fn10115(m, 169152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(gD)
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mD
	Fn9394(m, b+4432, b+304, 2152968, b+288)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
ar:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ar
	c9 = 4681736453988810752
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c9
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = da
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mH
	Fn9876(m, b+4432, b+272, b+256, b+240, b+224)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mJ
	Fn10157(m, b+4432, b+208, 6328, 2749200)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = mK
	oo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = oo
	gH = Fn10115(m, 169200)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 72
	dI = base.F64_convert_i32_u(gH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dI
	Fn9120(m, b+4432, 2)
	a = m.M
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mM
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	S = c + base.I32_trunc_sat_f64_u(op)
	gI = 72
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(gI)
	*(*float64)(unsafe.Add(a, uint32(S)+24)) = dI
	gJ = 1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(gJ)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	if bH != 0 {
		goto as
	}
	gK = Fn10115(m, 169224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(gK)
	db = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mP
	Fn9394(m, b+4432, b+192, 2153040, b+176)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
at:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = as
	dc = 4681783732988805120
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dd
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dd
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mT
	Fn9876(m, b+4432, b+160, b+144, b+128, b+112)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mV
	Fn10157(m, b+4432, b+96, 6328, 2749272)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = mW
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = oq
	gO = Fn10115(m, 169248)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = 72
	dJ = base.F64_convert_i32_u(gO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = dJ
	Fn9120(m, b+4432, 2)
	a = m.M
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mY
	or = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	T = c + base.I32_trunc_sat_f64_u(or)
	gP = 72
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(gP)
	*(*float64)(unsafe.Add(a, uint32(T)+24)) = dJ
	gQ = 1
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(gQ)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	if bI != 0 {
		goto au
	}
	gR = Fn10115(m, 169288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(gR)
	de = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m1
	Fn9394(m, b+4432, b+80, 2153112, b+64)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
av:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = at
	df = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = df
	dg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dg
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b))) = m5
	Fn9876(m, b+4432, b+48, b+32, b+16, b)
	a = m.M
	gT = m.ExcPending
	if gT == 0 {
		dh = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
		*(*int64)(unsafe.Add(a, uint32(l0))) = dh
		m.G0 = b + 6864
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aQ)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aT)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(aU)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(aW)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aY)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(a0)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(a1)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(a2)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(a4)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(a5)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(a6)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(a8)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ba)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(bb)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(bc)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(be)
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(bf)
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bh)
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bk)
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(bl)
	goto P
Q:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bn)
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(bo)
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(bp)
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bs)
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(K)+6)) = uint16(bt)
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(L)+6)) = uint16(bu)
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(bx)
	goto ad
ae:
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(by)
	goto af
ag:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(bz)
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(P)+6)) = uint16(bA)
	goto aj
ak:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bC)
	goto al
am:
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(bD)
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(bE)
	goto ap
aq:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bG)
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(S)+6)) = uint16(bH)
	goto at
au:
	*(*uint16)(unsafe.Add(a, uint32(T)+6)) = uint16(bI)
	goto av
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var eI, a, eJ, eK, eL, d, aC, A, H, eM, h, aD, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, aE, aF, W, i, aG, eY, eZ, aH, e0 int32
	var X, e1, e2, e3, aI, e4, e5, e6, e7, e8, e9, fa, fb, aJ, Y, j int32
	var aK, fc, fd, aL, fe, Z, ff, fg, fh, aM, aN, fi, fj, fk, fl, B int32
	var C, D, fm, aO, fn, fo, aP, aa, fp, fq, fr, aQ, fs, ft, fu, ab int32
	var fv, fw, fx, aR, ac, f, aS, fy, fz, aT, fA, ad, fB, fC, fD, aU int32
	var aV, fE, fF, fG, E, k, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, aW, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, F, G, gu, aX, gv, gw, aY, ae, gx int32
	var gy, gz, aZ, gA, gB, gC, af, gD, gE, gF, a0, ag, e, a1, gG, gH int32
	var a2, gI, ah, gJ, gK, gL, a3, gM, gN, gO, g, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, a4, a5, ai, I, g4, g5 int32
	var g6, g7, x, a6, g8, J, g9, ha, hb, a7, a8, aj, K, hc, hd, he int32
	var hf, y, a9, hg, L, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, ba, bb, ak, N, hN, hO, hP, hQ, z, bc, hR int32
	var O, hS, hT int32
	var c, bd, be, bf, bg, hU, hV, hW, hX, hY, bh, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, bi, bj, h7, h8, h9, ia, ib, ic, bk, bl, id, bm, ie int64
	var ig, bn, bo, al, n, ih, ii, ij, ik, o, bp, bq, il, im, in, io int64
	var ip, am, iq, br, ir, is, it, iu, iv, bs, bt, an, bu, bv, bw, iw int64
	var ix, bx, by, p, iy, iz, q, bz, bA, iA, iB, iC, iD, iE, iF, iG int64
	var bB, bC, bD, iH, bE, iI, iJ, iK, iL, bF, ao, bG, iM, iN, bH, bI int64
	var ap, bJ, iO, iP, iQ, iR, iS, P, r, bK, bL, bM, iT, iU, bN, bO int64
	var iV, iW, iX, bP, aq, iY, bQ, iZ, bR, i0, bS, ar, as, i1, i2, i3 int64
	var i4, bT, bU, bV, i5, i6, bW, bX, s, i7, i8, i9, ja, t, bY, bZ int64
	var jb, jc, jd, je, jf, b0, b1, jg, b2, jh, ji, jj, b3, b4, jk, jl int64
	var b5, jm, jn, b6, b7, b8, b9, jo, jp, jq, jr, ca, cb, cc, cd, ce int64
	var cf, js, jt, ju, jv, jw, jx, jy, jz, cg, ch, ci, cj, ck, cl, jA int64
	var jB, jC, jD, jE, jF, cm, cn, co, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, cp, cq, cr, cs, ct, jP, cu, cv, cw, cx, jQ, jR, jS, jT, jU int64
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, cy, cz, cA, cB, Q int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, cC, kg, kh, cD, cE, cF int64
	var cG, ki, kj, cH, cI, cJ, cK, cL, cM, kk, kl, km, kn, ko, kp, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, cN, cO, cP, cQ, cR, cS, R, kI, kJ, kK, kL, kM, kN, at, kO int64
	var kP, kQ, cT, cU, cV, kR, kS, kT, kU, kV, kW, kX, cW, cX, kY, cY int64
	var kZ, k0, au, cZ, c0, k1, k2, c1, c2, av, c3, k3, k4, k5, k6, k7 int64
	var S, u, c4, c5, c6, k8, k9, c7, c8, la, lb, lc, c9, aw, ld, da int64
	var le, lf, db, ax, ay, lg, lh, li, lj, dc, dd, de, lk, ll, lm, ln int64
	var lo, T, U, v, lp, lq, lr, ls, w, df, dg, lt, lu, lv, lw, lx int64
	var dh, di, ly, dj, lz, az, lA, lB, lC, dk, dl, lD, lE, dm, dn, do int64
	var dp, lF, lG, dq, dr, lH, lI, lJ, lK, ds, dt, du, dv, lL, lM, lN int64
	var lO, dw, lP, lQ, dx, dy, lR, lS, lT, lU, lV, lW, dz, lX, lY, lZ int64
	var l6, l7, l8, l9, dA, dB, ma, mb, mc, md, me, mf, dC, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, dD, mp, mq, dE, dF, dG, dH, mr, ms, mt int64
	var mu, dI, dJ, mv, mw, dK, dL, mx, my, mz, mA, mB, mC, mD, mE, mF int64
	var mG, dM, mH, mI, dN, dO, dP, dQ, mJ, mK, mL, mM, dR, dS, dT, dU int64
	var dV, dW, dX, dY, mN, mO, mP, mQ, mR, mS, mT, mU, dZ, d0, mV, mW int64
	var d1, d2, mX, mY, d3, d4, mZ, m0, d5, l, m1, m2, m3, m4, m5, m6 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, m7, m8, m9, na, nb, nc, ee, ef int64
	var eg, eh, ei, ej, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, ek, nn int64
	var no, np, nq, nr, ns, nt int64
	var nu, nv, el, em, nw, nx, en, eo, ny, nz, nA, nB, ep, eq, nC, nD float64
	var nE, nF, nG, nH, aA, er, nI, es, et, nJ, eu, ev, nK, nL, nM, ew float64
	var ex, nN, nO, nP, nQ, nR, nS, aB, ey, nT, V, nU, ez, eA, nV, nW float64
	var nX, nY, eB, eC, eD, eE, nZ, eF, eG, eH float64
	eI = m.G0
	a = eI - 6288
	m.G0 = a
	if 33030144 <= uint32(a+4240) {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(eJ-(a+4240)) < 131073 {
		goto L
	}
	Fn8678(m, a+4240)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
L:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = c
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
	bd = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bd
	be = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = be
	bf = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	Fn9121(m, a+4224, a+3112, a+3096, a+3080)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_u(l2)
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	aC = d + l2
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[148]))))
	nu = *(*float64)(unsafe.Add(b, uint32(aC)+uint32(_consts[149])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = nu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bg
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = hU
	A = a + 3600
	H = a + 3064
	eM = m.G0
	h = eM - 48
	m.G0 = h
	aD = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if aD == 6 {
		goto af
	}
	if aD != 33 {
		goto ag
	}
	hV = *(*int64)(unsafe.Add(b, uint32(H)+8))
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(H)))
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = hW
	Fn8721(m, h+32, h+16)
	b = m.M
	hX = *(*int64)(unsafe.Add(b, uint32(h)+40))
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(h)+32))
	*(*int64)(unsafe.Add(b, uint32(h))) = hY
	Fn8779(m, A, h)
	b = m.M
M:
	m.G0 = h + 48
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if 1 < uint64(bh+-1) {
		goto ah
	}
	el = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto N
	}
O:
	Fn10017(m, 42, 243456)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
af:
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = 2
	eN = *(*int32)(unsafe.Add(b, _consts[1]))
	nv = *(*float64)(unsafe.Add(b, uint32(H)))
	eO = *(*int32)(unsafe.Add(b, uint32(eN+base.I32_trunc_sat_f64_u(nv))))
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(eO)+uint32(_consts[150]))))
	*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_convert_i32_u(int32(uint32(eP)>>4) & 1)
	goto M
ag:
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(A))) = 0
	goto M
N:
	Fn9120(m, a+4160, 4)
	b = m.M
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = h2
	Fn10157(m, a+4144, a+3032, 376, 5125632)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = h6
	Fn9306(m, a+3584, a+3016, a+3000)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = -2251799813685248
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bj
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bj
	Fn9895(m, a+4208, a+2984, a+2968, a+2952, 0, a+3576)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ia
	Fn10157(m, a+4192, a+2936, 127048, 5125704)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ic
	Fn10157(m, a+4176, a+2920, 622128, 5125776)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bl
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = id
	bm = bl & 4294967295
	if bm == 72 {
		goto ai
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = ig
	Fn9115(m, a+3584, a+2904)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bn
	Fn10116(m, a+2888)
	b = m.M
ai:
	eX = 0
	aE = *(*int32)(unsafe.Add(b, _consts[5]))
	nw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	aF = base.I32_trunc_sat_f64_u(nw)
	W = d + aF
	al = 0
	i = eX
P:
	if bm != 72 {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(b, uint32(W)))
	if aG <= i {
		goto f
	}
	if uint32(aG) <= uint32(i) {
		goto g
	}
	eY = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(eY) <= uint32(i) {
		goto g
	}
	eZ = *(*int32)(unsafe.Add(b, uint32(W)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+eZ+i<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = n
h:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = cX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = kY
	if base.I32_wrap_i64(cX) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3560)) = base.F64_convert_i32_u(aF)
	cY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = kZ
	Fn9424(m, a+4112, a+1416, i)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
al:
	F = i + 1
i:
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = k0
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = au
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = cZ
	G = base.I32_wrap_i64(cZ)
	if uint32(G+-80) < 12 {
		c4 = au
		goto Q
	}
	nO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	c0 = 0
	if G == 72 {
		S = c0
		goto j
	}
	if G == 195 {
		S = c0
		goto j
	}
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = k2
	Fn9115(m, a+3584, a+1400)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c1
	Fn10116(m, a+1384)
	b = m.M
	nP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	aX = base.I32_trunc_sat_f64_u(nP)
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	c3 = av & 4294967295
	if c3 != 0 {
		goto am
	}
	if aX == 0 {
		S = av
		goto j
	}
am:
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = k4
	Fn8912(m, a+3584, a+1352)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = k6
	Fn9207(m, a+3584, a+1336)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	nQ = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	af = base.B2i32(c3 == 0) | base.B2i32(aX != 0)
	ax = k7
	aB = nQ
	ay = av
R:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ax
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = aB
	if ay != 0 {
		goto an
	}
	if af == 0 {
		goto ao
	}
an:
	Fn10117(m)
	b = m.M
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = lh
	Fn9116(m, a+3584, a+1256)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
ao:
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = lj
	Fn10157(m, a+3584, a+1240, 622176, 5125848)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = dd
	ey = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = ey
	de = dd & 4294967295
	if de == 72 {
		goto ap
	}
	lk = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ll
	Fn9115(m, a+4064, a+1224)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ln
	Fn10116(m, a+1208)
	b = m.M
ap:
	a0 = base.I32_trunc_sat_f64_u(ey)
	ag = d + a0
	lo = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	nT = *(*float64)(unsafe.Add(b, uint32(a)+3856))
	e = 0
	T = al
	V = nT
	U = lo
b:
	if de != 72 {
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(ag)))
	if a1 <= e {
		goto k
	}
	if uint32(a1) <= uint32(e) {
		goto l
	}
	gG = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	if uint32(gG) <= uint32(e) {
		goto l
	}
	gH = *(*int32)(unsafe.Add(b, uint32(ag)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+gH+e<<3)))
	if v == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(v) {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = v
m:
	di = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = di
	ly = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ly
	if base.I32_wrap_i64(di) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3480)) = base.F64_convert_i32_u(a0)
	dj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dj
	lz = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = lz
	Fn9424(m, a+4032, a+1144, e)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
as:
	g = e + 1
n:
	az = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = az
	lA = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = lA
	if az == 0 {
		goto S
	}
	if az != 7 {
		goto at
	}
	nW = *(*float64)(unsafe.Add(b, uint32(a)+4048))
	if base.I32_trunc_sat_f64_u(nW) == 0 {
		goto S
	}
at:
	lB = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = lC
	Fn10157(m, a+3584, a+1128, 594632, 5125920)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = dk
	lD = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = lE
	Fn10157(m, a+3984, a+1112, 3152, 5125992)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dm
	Fn10157(m, a+3584, a+1096, 139696, 5126064)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = do
	gS = Fn10129(m, a+1080, 599464, 10)
	b = m.M
	if gS == 0 {
		goto au
	}
	lF = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = lG
	Fn10157(m, a+3584, a+1064, 183536, 5126136)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dq
	Fn10157(m, a+3952, a+1048, 268120, 5126208)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = lK
	Fn10157(m, a+3584, a+1032, 111688, 5126280)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ds
	Fn10157(m, a+3584, a+1016, 183536, 5126352)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = du
	Fn10157(m, a+3920, a+1000, 268120, 5126424)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = lM
	gY = *(*int32)(unsafe.Add(b, uint32(a)+3976))
	if gY != 7 {
		goto av
	}
	nX = *(*float64)(unsafe.Add(b, uint32(a)+3968))
	if base.I32_trunc_sat_f64_u(nX) == 0 {
		goto aw
	}
av:
	gZ = *(*int32)(unsafe.Add(b, uint32(a)+3944))
	if gZ != 7 {
		goto ax
	}
	nY = *(*float64)(unsafe.Add(b, uint32(a)+3936))
	if base.I32_trunc_sat_f64_u(nY) == 0 {
		goto ay
	}
ax:
	g0 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	if g0 != 11 {
		goto az
	}
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = lO
	Fn8778(m, a+3448, a+888)
	b = m.M
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	if 1 < uint64(dw+-1) {
		goto aA
	}
	eB = *(*float64)(unsafe.Add(b, uint32(a)+3448))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) == 1 {
		goto T
	}
U:
	hM = 2
	ba = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(ba<<1)+uint32(_consts[151]))))
	ak = ba * 12
	N = *(*int32)(unsafe.Add(b, uint32(ak)+uint32(_consts[152])))
	hN = *(*int32)(unsafe.Add(b, uint32(ak)+uint32(_consts[153])))
	if uint32(hN) <= uint32(N) {
		goto aB
	}
	*(*int32)(unsafe.Add(b, uint32(ak)+uint32(_consts[152]))) = N + bb
	hO = *(*int32)(unsafe.Add(b, _consts[154]))
	hP = 72
	*(*uint8)(unsafe.Add(b, uint32(hO+int32(uint32(N)>>4)))) = uint8(hP)
	z = N
aC:
	bc = 0
	hR = *(*int32)(unsafe.Add(b, _consts[1]))
	O = hR + z
	*(*int32)(unsafe.Add(b, uint32(O)+12)) = bc
	*(*int32)(unsafe.Add(b, uint32(O)+8)) = hM
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = z + 16
	*(*int32)(unsafe.Add(b, uint32(O))) = bc
	nj = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = nk
	Fn10109(m, z, 0, a+760)
	b = m.M
	nl = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = nm
	Fn10109(m, z, 1, a+744)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(z)
	ek = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ek
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = no
	np = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = np
	Fn8951(m, a+3584, a+728, a+712)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = nr
aD:
	ns = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ns
	nt = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = nt
	e = g
	goto b
ah:
	if bh == 0 {
		goto O
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = h0
	eQ = Fn10003(m, a+3048)
	b = m.M
	if eQ == 0 {
		goto O
	}
	goto N
g:
	cW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = cW
	goto h
f:
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if in != 0 {
		goto aE
	}
	ny = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	if base.I32_trunc_sat_f64_u(ny) == 0 {
		goto aF
	}
aE:
	Fn10117(m)
	b = m.M
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = ip
	Fn9116(m, a+3584, a+2840)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
aF:
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = am
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = iq
	if am == 0 {
		goto aG
	}
	if am != 7 {
		goto V
	}
	nz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	if base.I32_trunc_sat_f64_u(nz) != 0 {
		goto V
	}
aG:
	Fn10017(m, 42, 97192)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = ii
	Fn9207(m, a+3584, a+2872)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ik
	nx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	X = d + base.I32_trunc_sat_f64_u(nx)
	e1 = *(*int32)(unsafe.Add(b, uint32(X)))
	if uint32(e1) < 3 {
		goto o
	}
	e2 = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if uint32(e2) <= 2 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(b, uint32(X)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+e3)+16))
	if o == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(o) {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = o
p:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	if 1 < uint64(bq+-1) {
		goto aI
	}
	en = *(*float64)(unsafe.Add(b, uint32(a)+3544))
	eo = float64(0)
	if base.F64_gt(en, eo)|base.F64_lt(en, eo) != 1 {
		F = i
		goto i
	}
	goto f
ak:
	if n&4398046511104 != 0 {
		aH = a + 3584
		*(*int64)(unsafe.Add(b, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
o:
	bp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = bp
	goto p
aH:
	if o&4398046511104 != 0 {
		aI = a + 3544
		*(*int64)(unsafe.Add(b, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3544)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto p
aI:
	if bq == 0 {
		F = i
		goto i
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = im
	e4 = Fn10003(m, a+2856)
	b = m.M
	if e4 == 0 {
		F = i
		goto i
	}
	goto f
V:
	e7 = Fn10113(m, aE+8282, l2)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = base.F64_convert_i32_u(e7)
	br = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = br
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = it
	Fn9892(m, a+3584, a+2824, a+2808)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = iv
	Fn10157(m, a+3584, a+2792, 127048, 5128584)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bs
	Fn10157(m, a+3584, a+2776, 622128, 5128656)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = an
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = bu
	bv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = bu
	bw = an & 4294967295
	if bw == 72 {
		goto aJ
	}
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ix
	Fn9115(m, a+3584, a+2760)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bx
	Fn10116(m, a+2744)
	b = m.M
aJ:
	nA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	aJ = base.I32_trunc_sat_f64_u(nA)
	Y = d + aJ
	j = 0
W:
	if bw != 72 {
		goto aK
	}
	aK = *(*int32)(unsafe.Add(b, uint32(Y)))
	if aK <= j {
		goto q
	}
	if uint32(aK) <= uint32(j) {
		goto r
	}
	fc = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(fc) <= uint32(j) {
		goto r
	}
	fd = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+fd+j<<3)))
	if p == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(p) {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = p
s:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bD
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = iH
	if base.I32_wrap_i64(bD) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3304)) = base.F64_convert_i32_u(aJ)
	bE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bE
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = iI
	Fn9424(m, a+3584, a+2680, j)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = iK
aM:
	B = j + 1
	C = a + 4112
t:
	iL = *(*int64)(unsafe.Add(b, uint32(C)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = iL
	bF = *(*int64)(unsafe.Add(b, uint32(C)+8))
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bF
	D = base.I32_wrap_i64(bF)
	if uint32(D+-80) < 12 {
		bK = ao
		goto X
	}
	nD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	bG = 0
	if D == 72 {
		P = bG
		goto u
	}
	if D == 195 {
		P = bG
		goto u
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = iN
	Fn9115(m, a+3584, a+2664)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bH
	Fn10116(m, a+2648)
	b = m.M
	nE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	aO = base.I32_trunc_sat_f64_u(nE)
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	bJ = ap & 4294967295
	if bJ != 0 {
		goto aN
	}
	if aO == 0 {
		P = ap
		goto u
	}
aN:
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = iP
	Fn8912(m, a+3584, a+2616)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = iR
	Fn9207(m, a+3584, a+2600)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	nF = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	ab = base.B2i32(bJ == 0) | base.B2i32(aO != 0)
	ar = iS
	aA = nF
	as = ap
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+3840)) = aA
	if as != 0 {
		goto aO
	}
	if ab == 0 {
		goto aP
	}
aO:
	Fn10117(m)
	b = m.M
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = i2
	Fn9116(m, a+3584, a+2520)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
aP:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = i4
	Fn10157(m, a+3584, a+2504, 622176, 5128728)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = bU
	er = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = er
	bV = bU & 4294967295
	if bV == 72 {
		goto aQ
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = i6
	Fn9115(m, a+3584, a+2488)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bW
	Fn10116(m, a+2472)
	b = m.M
aQ:
	aR = base.I32_trunc_sat_f64_u(er)
	ac = d + aR
	f = 0
c:
	if bV != 72 {
		goto aR
	}
	aS = *(*int32)(unsafe.Add(b, uint32(ac)))
	if aS <= f {
		goto v
	}
	if uint32(aS) <= uint32(f) {
		goto w
	}
	fy = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(fy) <= uint32(f) {
		goto w
	}
	fz = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+fz+f<<3)))
	if s == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(s) {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = s
x:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = b1
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = jg
	if base.I32_wrap_i64(b1) != 0 {
		goto aT
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3224)) = base.F64_convert_i32_u(aR)
	b2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = b2
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = jh
	Fn9424(m, a+3584, a+2408, f)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = jj
aT:
	E = a + 4032
	k = f + 1
y:
	b3 = *(*int64)(unsafe.Add(b, uint32(E)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(E)))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = b3
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = jl
	Fn8778(m, a+3192, a+2392)
	b = m.M
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	if 1 < uint64(b5+-1) {
		goto aU
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+3192))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto Z
	}
aa:
	jy = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = jz
	Fn10157(m, a+3584, a+2232, 594632, 5129016)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cg
	Fn10157(m, a+3584, a+2216, 183536, 5129088)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ci
	Fn10157(m, a+3584, a+2200, 111736, 5129160)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cl
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = jB
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ck
	Fn8757(m, a+3584, a+2184, a+2168)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = jD
aV:
	fR = *(*int32)(unsafe.Add(b, uint32(a)+4040))
	if fR != 0 {
		goto aW
	}
	nK = *(*float64)(unsafe.Add(b, uint32(a)+4032))
	if base.I32_trunc_sat_f64_u(nK) == 0 {
		goto aX
	}
aW:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = jF
	Fn10157(m, a+3584, a+2152, 594632, 5129232)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = cm
	Fn10157(m, a+3584, a+2136, 183536, 5129304)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = co
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jG
	if base.I32_wrap_i64(co) == 0 {
		goto aY
	}
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = jK
	Fn9166(m, a+3584, a+2120, 268120, a+2104, 5129376, 1)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = jM
	f = k
	goto c
aZ:
	Fn10017(m, 42, 96824)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bC
	goto s
q:
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	if iC != 0 {
		goto a0
	}
	nC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	if base.I32_trunc_sat_f64_u(nC) == 0 {
		goto a1
	}
a0:
	Fn10117(m)
	b = m.M
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = iE
	Fn9116(m, a+3584, a+2696)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
a1:
	fk = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if fk == 0 {
		goto a2
	}
	iF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = iG
a3:
	m.G0 = a + 6288
	return
aK:
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = iz
	Fn9207(m, a+3792, a+2728)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	nB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	Z = d + base.I32_trunc_sat_f64_u(nB)
	ff = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(ff) < 3 {
		goto z
	}
	fg = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(fg) <= 2 {
		goto z
	}
	fh = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+fh)+16))
	if q == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(q) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = q
A:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	if 1 < uint64(bA+-1) {
		goto a5
	}
	ep = *(*float64)(unsafe.Add(b, uint32(a)+3288))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) != 1 {
		B = j
		C = a + 3792
		goto t
	}
	goto q
aL:
	if p&4398046511104 != 0 {
		aL = a + 3584
		*(*int64)(unsafe.Add(b, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto s
z:
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bz
	goto A
a4:
	if q&4398046511104 != 0 {
		aM = a + 3288
		*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3288)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto A
a5:
	aN = a + 3792
	if bA == 0 {
		B = j
		C = aN
		goto t
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = iB
	fi = Fn10003(m, a+2712)
	b = m.M
	if fi == 0 {
		B = j
		C = aN
		goto t
	}
	goto q
a2:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(b, uint32(l0))) = bB
	goto a3
d:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = aq
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = iY
	if base.I32_wrap_i64(aq) != 0 {
		bS = aq
		goto a6
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3272)) = base.F64_convert_i32_u(aP)
	bQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bQ
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = iZ
	Fn9424(m, a+3584, a+2632, 1)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = bR
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = i0
	bS = bR
a6:
	nH = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	ab = 0
	ar = bS
	aA = nH
	as = P
	goto Y
B:
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bP
	goto d
X:
	if D&-129 != 67 {
		goto a7
	}
	bL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bL
	bM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bM
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = iU
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bM
	Fn9060(m, a+3584, a+2552, a+2536)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
a8:
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	nG = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	ab = 0
	ar = iX
	aA = nG
	as = bK
	goto Y
u:
	if D != 72 {
		bK = P
		goto X
	}
	aP = base.I32_trunc_sat_f64_u(nD)
	aa = d + aP
	fp = *(*int32)(unsafe.Add(b, uint32(aa)))
	if uint32(fp) < 2 {
		goto B
	}
	fq = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(fq) <= 1 {
		goto B
	}
	fr = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+fr)+8))
	if r == 0 {
		goto B
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3584)) = r
		goto d
	}
	if r&4398046511104 != 0 {
		aQ = a + 3584
		*(*int64)(unsafe.Add(b, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto d
a7:
	bN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bN
	bO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = bO
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = iW
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bO
	Fn9878(m, a+3584, a+2584, a+2568)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto a8
w:
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = b0
	goto x
v:
	jd = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	if jd != 0 {
		goto a9
	}
	nJ = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	if base.I32_trunc_sat_f64_u(nJ) == 0 {
		j = B
		goto W
	}
a9:
	Fn10117(m)
	b = m.M
	je = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = jf
	Fn9116(m, a+3584, a+2424)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	j = B
	goto W
aR:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = i8
	Fn9207(m, a+3584, a+2456)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ja
	nI = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	ad = d + base.I32_trunc_sat_f64_u(nI)
	fB = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(fB) < 3 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(fC) <= 2 {
		goto C
	}
	fD = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+fD)+16))
	if t == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(t) {
		goto ba
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = t
D:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	if 1 < uint64(bZ+-1) {
		goto bb
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+3208))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) != 1 {
		E = a + 3792
		k = f
		goto y
	}
	goto v
aS:
	if s&4398046511104 != 0 {
		aT = a + 3584
		*(*int64)(unsafe.Add(b, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto x
C:
	bY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bY
	goto D
ba:
	if t&4398046511104 != 0 {
		aU = a + 3208
		*(*int64)(unsafe.Add(b, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3208)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto D
bb:
	aV = a + 3792
	if bZ == 0 {
		E = aV
		k = f
		goto y
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = jc
	fE = Fn10003(m, a+2440)
	b = m.M
	if fE == 0 {
		E = aV
		k = f
		goto y
	}
	goto v
Z:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b7
	b8 = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = b9
	Fn9303(m, a+3584, a+2360, a+2344, -1892672149)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = jr
	Fn10157(m, a+3584, a+2328, 594632, 5128800)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ca
	Fn10157(m, a+3584, a+2312, 183536, 5128872)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cc
	Fn10157(m, a+3584, a+2296, 111736, 5128944)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cf
	js = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = jv
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ce
	Fn9870(m, a+3584, a+2280, a+2264, a+2248)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = jx
	goto aV
aU:
	if b5 == 0 {
		goto aa
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = jn
	fH = Fn10003(m, a+2376)
	b = m.M
	if fH == 0 {
		goto aa
	}
	goto Z
E:
	at = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = at
	kO = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = kO
	if at == 0 {
		f = k
		goto c
	}
	if at != 7 {
		goto bc
	}
	nN = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	if base.I32_trunc_sat_f64_u(nN) == 0 {
		f = k
		goto c
	}
bc:
	kP = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = kQ
	Fn10157(m, a+3584, a+1480, 594632, 5130672)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cT
	Fn10157(m, a+3584, a+1464, 183536, 5130744)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = cV
	kR = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = kR
	if base.I32_wrap_i64(cV) == 0 {
		goto aZ
	}
	kS = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = kV
	Fn9166(m, a+3584, a+1448, 268120, a+1432, 5130816, 1)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = kX
	f = k
	goto c
ab:
	kM = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = kN
	goto E
F:
	kG = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = kH
	Fn10157(m, a+3584, a+1896, 594632, 5130456)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cN
	Fn10157(m, a+3584, a+1880, 183536, 5130528)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cP
	Fn10157(m, a+3584, a+1864, 268120, 5130600)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cS
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = R
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = kJ
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cR
	Fn9626(m, a+3584, a+1848, a+1832, a+1816)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = kL
	goto ab
aY:
	Fn10017(m, 42, 96824)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	jN = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = jO
	Fn10157(m, a+3584, a+2088, 594632, 5129448)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cp
	Fn10157(m, a+3584, a+2072, 183536, 5129520)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cr
	Fn10157(m, a+3584, a+2056, 268120, 5129592)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ct
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = jP
	if base.I32_wrap_i64(ct) != 7 {
		goto bd
	}
	nL = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.I32_trunc_sat_f64_u(nL) == 0 {
		f = k
		goto c
	}
bd:
	aW = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	if aW == 81 {
		goto be
	}
	if aW != 72 {
		goto bf
	}
	nM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	fY = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(nM))+12))
	if fY == 0 {
		goto bg
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cu
	Fn10157(m, a+3584, a+1800, 296120, 5129664)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cw
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = jR
	Fn10157(m, a+3760, a+1784, 594632, 5129736)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = jT
	Fn10157(m, a+3744, a+1768, 183536, 5129808)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = jV
	Fn10157(m, a+3728, a+1752, 268120, 5129880)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = j1
	Fn9870(m, a+3584, a+1736, a+1720, a+1704)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = j3
bh:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = kd
	goto E
bf:
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = kr
	Fn10157(m, a+3712, a+1592, 296120, 6278784)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = kt
	Fn10157(m, a+3696, a+1576, 594632, 6278856)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = kv
	Fn10157(m, a+3680, a+1560, 183536, 6278928)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = kx
	Fn10157(m, a+3664, a+1544, 268120, 6279000)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = kD
	Fn9870(m, a+3584, a+1528, a+1512, a+1496)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = kF
	goto E
be:
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = kf
	Fn8778(m, a+3144, a+2040)
	b = m.M
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	if 1 < uint64(cC+-1) {
		goto bi
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+3144))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto ac
	}
	goto F
bg:
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = j5
	Fn10157(m, a+3584, a+1688, 594632, 5129952)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cy
	Fn10157(m, a+3584, a+1672, 183536, 5130024)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cA
	Fn10157(m, a+3776, a+1656, 268120, 5130096)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = Q
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = j9
	Fn8725(m, a+3584, a+1640, a+1624, a+1608)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = kb
	goto bh
ac:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = cD
	Fn10157(m, a+3584, a+2008, 296120, 5130168)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cF
	ki = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = kj
	Fn10157(m, a+3584, a+1992, 594632, 5130240)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cH
	Fn10157(m, a+3584, a+1976, 183536, 5130312)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cJ
	Fn10157(m, a+3584, a+1960, 268120, 5130384)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = cM
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = kn
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = cL
	Fn9870(m, a+3584, a+1944, a+1928, a+1912)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = kp
	goto ab
bi:
	if cC == 0 {
		goto F
	}
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = kh
	f8 = Fn10003(m, a+2024)
	b = m.M
	if f8 == 0 {
		goto F
	}
	goto ac
e:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = aw
	ld = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = ld
	if base.I32_wrap_i64(aw) != 0 {
		db = aw
		goto bj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3528)) = base.F64_convert_i32_u(aY)
	da = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = da
	le = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = le
	Fn9424(m, a+4080, a+1368, 1)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	db = lf
bj:
	nS = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	af = 0
	ax = db
	aB = nS
	ay = S
	goto R
G:
	c9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c9
	goto e
Q:
	if G&-129 != 67 {
		goto bk
	}
	c5 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c5
	c6 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c6
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = k9
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c6
	Fn9060(m, a+3584, a+1288, a+1272)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
bl:
	lc = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	nR = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	af = 0
	ax = lc
	aB = nR
	ay = c4
	goto R
j:
	if G != 72 {
		c4 = S
		goto Q
	}
	aY = base.I32_trunc_sat_f64_u(nO)
	ae = d + aY
	gx = *(*int32)(unsafe.Add(b, uint32(ae)))
	if uint32(gx) < 2 {
		goto G
	}
	gy = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if uint32(gy) <= 1 {
		goto G
	}
	gz = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+gz)+8))
	if u == 0 {
		goto G
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3584)) = u
		goto e
	}
	if u&4398046511104 != 0 {
		aZ = a + 3584
		*(*int64)(unsafe.Add(b, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto e
bk:
	c7 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c7
	c8 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c8
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = lb
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c8
	Fn9878(m, a+3584, a+1320, a+1304)
	b = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto bl
l:
	dh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = dh
	goto m
k:
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = U
	*(*float64)(unsafe.Add(b, uint32(a)+3856)) = V
	lv = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	if lv != 0 {
		goto bm
	}
	nV = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	if base.I32_trunc_sat_f64_u(nV) == 0 {
		al = T
		i = F
		goto P
	}
bm:
	Fn10117(m)
	b = m.M
	lw = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = lx
	Fn9116(m, a+3584, a+1160)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	al = T
	i = F
	goto P
aq:
	lp = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = lq
	Fn9207(m, a+3584, a+1192)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ls
	nU = *(*float64)(unsafe.Add(b, uint32(a)+4064))
	ah = d + base.I32_trunc_sat_f64_u(nU)
	gJ = *(*int32)(unsafe.Add(b, uint32(ah)))
	if uint32(gJ) < 3 {
		goto H
	}
	gK = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if uint32(gK) <= 2 {
		goto H
	}
	gL = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+gL)+16))
	if w == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(w) {
		goto bn
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = w
I:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	if 1 < uint64(dg+-1) {
		goto bo
	}
	ez = *(*float64)(unsafe.Add(b, uint32(a)+3464))
	eA = float64(0)
	if base.F64_gt(ez, eA)|base.F64_lt(ez, eA) != 1 {
		g = e
		goto n
	}
	goto k
ar:
	if v&4398046511104 != 0 {
		a2 = a + 3584
		*(*int64)(unsafe.Add(b, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto m
H:
	df = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = df
	goto I
bn:
	if w&4398046511104 != 0 {
		a3 = a + 3464
		*(*int64)(unsafe.Add(b, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3464)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto I
bo:
	if dg == 0 {
		g = e
		goto n
	}
	lt = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = lu
	gM = Fn10003(m, a+1176)
	b = m.M
	if gM == 0 {
		g = e
		goto n
	}
	goto k
J:
	nb = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = nc
	Fn10157(m, a+3584, a+520, 111688, 5126784)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ef
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ee
	Fn10157(m, a+3584, a+504, 183536, 5126856)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eg
	Fn10157(m, a+3584, a+488, 111736, 5126928)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = ej
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ne
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ej
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ei
	nf = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ng
	Fn8759(m, a+3584, a+472, a+456, a+440)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ni
	e = g
	goto b
K:
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = m6
	Fn10157(m, a+3584, a+248, 111688, 5127216)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d6
	Fn10157(m, a+3584, a+232, 183536, 5127288)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d8
	Fn10157(m, a+3584, a+216, 111736, 5127360)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = eb
	ec = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ec
	ed = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ed
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ed
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = m8
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ea
	Fn8759(m, a+3584, a+200, a+184, a+168)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = na
	e = g
	goto b
S:
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = U
	*(*float64)(unsafe.Add(b, uint32(a)+3856)) = V
	Fn10017(m, 42, 96968)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	mT = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = mU
	Fn10157(m, a+3584, a+152, 139696, 5127432)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dZ
	hw = Fn10129(m, a+136, 98552, 18)
	b = m.M
	if hw != 0 {
		goto bp
	}
	mV = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = mW
	Fn10157(m, a+3584, a+120, 139696, 5127504)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d1
	hy = Fn10129(m, a+104, 98512, 12)
	b = m.M
	if hy == 0 {
		e = g
		goto b
	}
bp:
	mX = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = mY
	Fn10157(m, a+3584, a+88, 597000, 5127576)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d3
	Fn10157(m, a+3584, a+72, 596928, 5127648)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = m0
	if T == 6 {
		eH = V
		d5 = U
		goto bq
	}
	hB = Fn10113(m, aE+8281, l2)
	b = m.M
	eH = base.F64_convert_i32_u(hB)
	d5 = 6
bq:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = l
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+3864))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = m2
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = m4
	Fn4808(m, a+3584, a+56, l2, a+40, a+24, a+8)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	e = g
	T = 6
	V = eH
	U = d5
	goto b
aw:
	ho = *(*int32)(unsafe.Add(b, uint32(a)+3944))
	if ho != 7 {
		goto br
	}
	nZ = *(*float64)(unsafe.Add(b, uint32(a)+3936))
	if base.I32_trunc_sat_f64_u(nZ) == 0 {
		e = g
		goto b
	}
br:
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = mG
	Fn8778(m, a+3400, a+424)
	b = m.M
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	if 1 < uint64(dM+-1) {
		goto bs
	}
	eF = *(*float64)(unsafe.Add(b, uint32(a)+3400))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto ad
	}
	goto K
ay:
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = mo
	Fn8778(m, a+3432, a+696)
	b = m.M
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	if 1 < uint64(dD+-1) {
		goto bt
	}
	eD = *(*float64)(unsafe.Add(b, uint32(a)+3432))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) == 1 {
		goto ae
	}
	goto J
az:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dA
	Fn10157(m, a+3872, a+984, 663496, 6278712)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = mb
	hb = 2
	a7 = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(a7<<1)+uint32(_consts[151]))))
	aj = a7 * 12
	K = *(*int32)(unsafe.Add(b, uint32(aj)+uint32(_consts[152])))
	hc = *(*int32)(unsafe.Add(b, uint32(aj)+uint32(_consts[153])))
	if uint32(hc) <= uint32(K) {
		goto bu
	}
	*(*int32)(unsafe.Add(b, uint32(aj)+uint32(_consts[152]))) = K + a8
	hd = *(*int32)(unsafe.Add(b, _consts[154]))
	he = 72
	*(*uint8)(unsafe.Add(b, uint32(hd+int32(uint32(K)>>4)))) = uint8(he)
	y = K
bv:
	a9 = 0
	hg = *(*int32)(unsafe.Add(b, _consts[1]))
	L = hg + y
	*(*int32)(unsafe.Add(b, uint32(L)+12)) = a9
	*(*int32)(unsafe.Add(b, uint32(L)+8)) = hb
	*(*int32)(unsafe.Add(b, uint32(L)+4)) = y + 16
	*(*int32)(unsafe.Add(b, uint32(L))) = a9
	mc = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = md
	Fn10109(m, y, 0, a+968)
	b = m.M
	me = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = me
	mf = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = mf
	Fn10109(m, y, 1, a+952)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_convert_i32_u(y)
	dC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dC
	mg = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = mg
	mh = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = mk
	Fn9870(m, a+3584, a+936, a+920, a+904)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = mm
	e = g
	goto b
T:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dx
	Fn10157(m, a+3904, a+856, 663496, 5126496)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = lS
	g3 = 2
	a4 = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	a5 = int32(*(*uint16)(unsafe.Add(b, uint32(a4<<1)+uint32(_consts[151]))))
	ai = a4 * 12
	I = *(*int32)(unsafe.Add(b, uint32(ai)+uint32(_consts[152])))
	g4 = *(*int32)(unsafe.Add(b, uint32(ai)+uint32(_consts[153])))
	if uint32(g4) <= uint32(I) {
		goto bw
	}
	*(*int32)(unsafe.Add(b, uint32(ai)+uint32(_consts[152]))) = I + a5
	g5 = *(*int32)(unsafe.Add(b, _consts[154]))
	g6 = 72
	*(*uint8)(unsafe.Add(b, uint32(g5+int32(uint32(I)>>4)))) = uint8(g6)
	x = I
bx:
	a6 = 0
	g8 = *(*int32)(unsafe.Add(b, _consts[1]))
	J = g8 + x
	*(*int32)(unsafe.Add(b, uint32(J)+12)) = a6
	*(*int32)(unsafe.Add(b, uint32(J)+8)) = g3
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = x + 16
	*(*int32)(unsafe.Add(b, uint32(J))) = a6
	lT = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = lU
	Fn10109(m, x, 0, a+840)
	b = m.M
	lV = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = lW
	Fn10109(m, x, 1, a+824)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3872)) = base.F64_convert_i32_u(x)
	dz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dz
	lX = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = lZ
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+3872))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l7
	Fn9870(m, a+3584, a+808, a+792, a+776)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = l9
	goto aD
aA:
	if dw == 0 {
		goto U
	}
	lP = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = lQ
	g1 = Fn10003(m, a+872)
	b = m.M
	if g1 == 0 {
		goto U
	}
	goto T
bw:
	g7 = Fn10019(m, a5, 72)
	b = m.M
	x = g7
	goto bx
bu:
	hf = Fn10019(m, a8, 72)
	b = m.M
	y = hf
	goto bv
ae:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dF
	dG = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = dG
	dH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dH
	Fn9303(m, a+3584, a+664, a+648, 1512546099)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = ms
	mt = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = mu
	Fn10157(m, a+3584, a+632, 111688, 5126568)
	b = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dI
	Fn10157(m, a+3888, a+616, 183536, 5126640)
	b = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = mw
	Fn10157(m, a+3584, a+600, 111736, 5126712)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = dL
	mx = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = my
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = mA
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dK
	mB = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = mC
	Fn9876(m, a+3584, a+584, a+568, a+552, a+536)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = mE
	e = g
	goto b
bt:
	if dD == 0 {
		goto J
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = mq
	hi = Fn10003(m, a+680)
	b = m.M
	if hi == 0 {
		goto J
	}
	goto ae
ad:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = dO
	dP = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = dP
	dQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dQ
	Fn9303(m, a+3584, a+392, a+376, 1512546099)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = mM
	Fn10157(m, a+3584, a+360, 111688, 5127000)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dR
	Fn10157(m, a+3584, a+344, 183536, 5127072)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dT
	Fn10157(m, a+3584, a+328, 111736, 5127144)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = dW
	dX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = dX
	dY = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = dY
	mN = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = mQ
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dX
	Fn9876(m, a+3584, a+312, a+296, a+280, a+264)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = mS
	e = g
	goto b
bs:
	if dM == 0 {
		goto K
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = mI
	hp = Fn10003(m, a+408)
	b = m.M
	if hp == 0 {
		goto K
	}
	goto ad
aB:
	hQ = Fn10019(m, bb, 72)
	b = m.M
	z = hQ
	goto aC
}
func Fn8733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, x, S, T, U, V, y, W, X, Y, k, Z, z, aa, ab, ac int64
	var f, A, ad, ae, af, B, ag, ah, ai, aj, l, ak, al, C, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, D, aH, aI, aJ, aK, aL, E, aM, aN, F, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, G, a1, a2, a3, a4, a5 int64
	var H, a6, a7, a8, a9, n, I, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, o int64
	var bv, b, bw, bx, by, bz, bA, p, q, bB, J, g, e, bC, bD, bE int32
	var bF, K, h, bG, bH, bI, L, bJ, bK, bL, bM, N, r, bN, bO, bP int32
	var bQ, O, s, bR, P, w, bS, bT, bU, bV, bW, bX, bY int32
	var j, t, bZ, u, d, b0, b1, Q, i, b2, b3, R, v float64
	_ = bF
	c = 0
	bv = m.G0
	b = bv - 928
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw != 0 {
		goto m
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l3))) = x
m:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	Fn8723(m, b+912, b+624)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	Fn9188(m, b+736, b+608)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz != 6 {
		goto n
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = y
	W = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Y = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Y
	Fn9145(m, b+736, b+592, b+576)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+736))
	k = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if base.I32_wrap_i64(k) != 72 {
		goto c
	}
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+920)))
	if Z != 72 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = base.I32_trunc_sat_f64_u(t)
	bB = *(*int32)(unsafe.Add(a, uint32(p+q)+12))
	if bB != 0 {
		goto c
	}
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	J = base.I32_trunc_sat_f64_u(bZ)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(J)
	u = base.F64_convert_i32_u(q)
	if base.F64_gt(j, float64(0)) == 0 {
		v = u
		o = z
		goto d
	}
	g = p + J
	e = 0
	d = float64(0)
o:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bC) <= uint32(e) {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bD) <= uint32(e) {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int64)(unsafe.Add(a, uint32(p+bE+e<<3)))
	if aa == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	bF = base.B2i32(-1 < e)
	if -1 < e {
		h = e
		goto p
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto q
	}
	K = 0
r:
	h = K
p:
	if 2147483646 < uint32(h) {
		goto h
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bG) <= uint32(h) {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bH) <= uint32(h) {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+bI+h<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
t:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	Fn9933(m, b+864, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if -1 < e {
		s = e
		goto u
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto v
	}
	O = 0
w:
	s = O
u:
	if 2147483646 < uint32(s) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto i
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	Fn10112(m, q, s, b+208)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
b:
	P = e + 1
	if P < e {
		goto x
	}
	w = P
y:
	Q = base.F64_convert_i32_s(w)
	if base.F64_gt(j, Q) != 0 {
		e = w
		d = Q
		goto o
	}
	v = u
	o = 72
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 928
	return
a:
	return
z:
	Fn10017(m, 42, 45512)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 45584)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_gt(j, float64(0)) == 0 {
		v = t
		o = k
		goto d
	}
	i = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	Fn9189(m, b+736, b+560, b+544)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_eq(b2, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = i
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a9
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	if n == 0 {
		goto j
	}
	if n != 7 {
		goto C
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto j
	}
C:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = i
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	ba = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	Fn9193(m, b+736, b+528, b+512)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = i
	if base.I32_wrap_i64(n) != 6 {
		goto z
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bo
	Fn9933(m, b+752, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	Fn9291(m, b+736, b+416, b+400, b+384)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
B:
	R = base.F64_add(i, float64(1))
	if base.F64_lt(R, j) != 0 {
		i = R
		goto A
	}
	v = t
	o = k
	goto d
n:
	Fn10017(m, 42, 45480)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	ai = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9189(m, b+736, b+192, b+176)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aj
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l
	if l == 0 {
		goto k
	}
	if l != 7 {
		goto D
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(b1) == 0 {
		goto k
	}
D:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = al
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	am = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn9290(m, b+736, b+160, b+144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	if base.I32_wrap_i64(l) != 6 {
		goto E
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ay = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	az = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn9933(m, b+800, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if -1 < e {
		r = e
		goto F
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto G
	}
	N = 0
H:
	r = N
F:
	if 2147483646 < uint32(r) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto l
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	Fn10112(m, q, r, b)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aG
	goto b
q:
	K = -1
	goto r
h:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	af = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	Fn9290(m, b+832, b+368, b+352)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto t
s:
	if f&4398046511104 != 0 {
		L = b + 736
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
E:
	Fn10017(m, 42, 45512)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 45584)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	N = -1
	goto H
l:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	aH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	Fn9292(m, b+784, b+48, b+32, b+16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
v:
	O = -1
	goto w
i:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn9292(m, b+848, b+256, b+240, b+224)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
x:
	w = 2147483647
	goto y
}
