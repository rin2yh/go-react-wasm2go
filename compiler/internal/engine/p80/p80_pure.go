package p80

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p79"
	"unsafe"
)

func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d6, b, d7, d8, d9, ea, eb, ec, ed, ee, f, i, ef, eg, eh, ei int32
	var aN, n, ej, o, Y, ek, aO, aP, aQ, el, em, en, eo, ep, eq, er int32
	var es, aR, p, et, q, Z, eu, aS, aT, aU, ev, ew, ex, aV, r, ey int32
	var s, aa, ez, aW, aX, aY, eA, eB, eC, aZ, t, eD, u, ab, eE, a0 int32
	var a1, a2, eF, eG, eH, eI, h, c, e, eJ, eK, eL, a3, eM, eN, eO int32
	var a4, eP, eQ, eR, a5, eS, eT, eU, a6, eV, eW, eX, a7, eY, eZ, e0 int32
	var e1, a8, e2, a9, v, e3, w, ac, e4, ba, bb, bc, e5, e6, bd, e7 int32
	var e8, e9, fa, be, fb, bf, x, fc, y, ad, fd, bg, bh, bi, fe, ff int32
	var bj, fg, fh, fi, fj, bk, fk, fl, fm, fn, fo, bl, z, fp, A, ae int32
	var fq, bm, bn, bo, fr, fs, bp, ft, bq, B, fu, C, af, fv, br, bs int32
	var bt, fw, fx, fy, fz, fA, fB, fC, bu, bv, fD, fE, fF, bw, bx, j int32
	var by, ag, fG, fH, fI, fJ, fK, fL, fM, bz, D, fN, E, ah, fO, bA int32
	var bB, bC, fP, fQ, fR, fS, fT, fU, fV, bD, F, fW, G, ai, fX, bE int32
	var bF, bG, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, bH int32
	var H, gb, I, aj, gc, bI, bJ, bK, gd, bL, ge, gf, gg, bM, J, gh int32
	var K, ak, gi, bN, bO, bP, gj, gk, gl, gm, gn, bQ, L, gp, N, al int32
	var gq, bR, bS, bT, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bU, O int32
	var gB, P, am, gC, bV, bW, bX, gD, gE, gF, bY, Q, gG, R, an, gH int32
	var bZ, b0, b1, gI, gJ, b2, S, gK, T, ao, gL, b3, b4, b5, gM, gN int32
	var gO, gP, gQ, b6, U, gR, V, ap, gS, b7, b8, b9, gT, gU int32
	var d, ca, gV, gW, gX, gY, gZ, g0, cb, g1, g2, cc, g3, g4, cd, W int64
	var g5, g6, g7, ce, g8, g9, ha, hb, cf, cg, hc, hd, he, hf, aq, ar int64
	var ch, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ci, cj int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, as, at, hD, hE, hF, hG int64
	var ck, hH, hI, hJ, hK, hL, hM, hN, hO, cl, cm, cn, hP, co, cp, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, cq, cr, cs, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, ct, id, cu, ie, ig, cv, cw int64
	var ih, ii, cx, cy, ij, ik, cz, cA, il, im, cB, cC, in, io, cD, cE int64
	var ip, iq, cF, cG, ir, is, cH, it, iu, iv, iw, cI, ix, iy, cJ, cK int64
	var cL, iz, iA, cM, iB, iC, iD, iE, cN, iF, iG, cO, iH, iI, cP, cQ int64
	var iJ, iK, iL, iM, cR, cS, cT, iN, iO, iP, iQ, iR, cU, cV, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, cW, i6, i7, cX int64
	var i8, i9, ja, jb, jc, jd, au, av, cY, cZ, je, jf, jg, jh, ji, jj int64
	var c0, jk, jl, jm, jn, jo, aw, jp, c1, c2, jq, jr, js, jt, ju, jv int64
	var c3, jw, jx, jy, jz, jA, jB, jC, c4, jD, k, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, c5, c6, jW int64
	var c7, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ax, ay int64
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, c8, c9, kk, kl, az, km int64
	var kn, ko, aA, kp, kq, kr, ks, kt, ku, kv, kw, kx, da, db, dc, ky int64
	var dd, de, kz, kA, df, dg, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int64
	var aB, aC, kL, kM, kN, kO, kP, kQ, kR, kS, aD, aE, dh, di, kT, kU int64
	var kV, kW, dj, dk, kX, kY, kZ, k0, dl, dm, dn, do, k1, k2, k3, k4 int64
	var k5, k6, k7, k8, dp, k9, la, lb, lc, ld, dq, dr, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, ds, dt, lq, lr, du, dv, ls, lt int64
	var lu, lv, lw, lx, ly, lz, aF, aG, dw, dx, lA, lB, lC, lD, lE, lF int64
	var lG, lH, lI, lJ, dy, dz, lK, lL, lM, lN, lO, lP, aH, lQ, dA, lR int64
	var lS, dB, dC, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, dD, l8, l9 int64
	var dE, dF, l, dG, dH, dI, dJ, ma, mb, mc, md, dK, dL, me, mf, dM int64
	var dN, mg, mh, mi, mj, mk, ml, aI, aJ, mm, mn, mo, mp, dO, mq, mr int64
	var ms, mt, mu, mv, dP, dQ, mw, mx, my, mz, mA, mB, mC, mD, dR, dS int64
	var mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT int64
	var mU, mV, mW, mX, mY, mZ, aK, aL, m0, m1, m2, m3, m4, m5, dT int64
	var m6, dU, dV, X, m7, dW, dX, m8, m9, na, nb, nc, dY, dZ, nd, ne float64
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu float64
	var nv, nw, d0, aM, g, nx, ny, d1, nz, nA, nB, d2, d3, nC, nD, nE float64
	var nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, d4, d5, nP, nQ, nR, nS float64
	var nT, nU float64
	_, _, _, _, _, _ = eM, eP, eS, eV, eY, eZ
	d6 = m.G0
	b = d6 - 5760
	m.G0 = b
	if 33030144 <= uint32(b+3696) {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d7-(b+3696)) < 131073 {
		goto k
	}
	Fn8678(m, b+3696)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
k:
	d = 0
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
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d9 != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
Q:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ca
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gW
	Fn10157(m, b+3664, b+2944, 97528, 3097464)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gY
	eb = Fn10129(m, b+2928, 102344, 23)
	a = m.M
	if eb != 0 {
		goto e
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = g0
	Fn10157(m, b+3648, b+2912, 207456, 3097536)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if cb == 0 {
		goto c
	}
	if cb != 7 {
		goto R
	}
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.I32_trunc_sat_f64_u(m6) == 0 {
		goto c
	}
R:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = g2
	Fn10157(m, b+3632, b+2896, 244688, 3097608)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if 1 < uint64(cc+-1) {
		goto S
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) == 1 {
		goto e
	}
c:
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ic
	Fn10157(m, b+5744, b+2320, 97528, 3098472)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ct
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = id
	h = base.I32_wrap_i64(ct)
	if h|128 != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	nj = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	e = c + base.I32_trunc_sat_f64_u(nj)
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	switch eJ + -10 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	default:
	case 10:
		goto ab
	case 13:
		goto ac
	}
b:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dT
	*(*int64)(unsafe.Add(a, uint32(l0))) = dT
	m.G0 = b + 5760
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 37
	X = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = X
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	i = f + l1
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(i)+880)))
	m7 = *(*float64)(unsafe.Add(a, uint32(i)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = m7
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = W
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = g7
	Fn9870(m, b+3680, b+2864, b+2848, b+2832)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ce+-1) {
		goto ad
	}
	dW = *(*float64)(unsafe.Add(a, uint32(l4)))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) == 1 {
		goto l
	}
m:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hX
	aZ = 0
	ng = *(*float64)(unsafe.Add(a, uint32(l2)))
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hY == 7 {
		goto ae
	}
	t = aZ
af:
	if t == 0 {
		u = aZ
		goto ag
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(f+t)+6)))
	u = eD
ag:
	if u == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+u<<2&28)+uint32(_consts[4])))
	if int32(uint32(ab)>>16) != u {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f+t)+12))
	a0 = f + eE
	a1 = ab & 65535
	a2 = a1 << 3
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hZ
	nh = *(*float64)(unsafe.Add(a, uint32(a0+a2+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nh
ah:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	ni = *(*float64)(unsafe.Add(a, uint32(i)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = ni
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cs
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h2
	Fn10157(m, b+3568, b+2400, 235848, 3098400)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h5
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ia
	Fn9876(m, b+5744, b+2384, b+2368, b+2352, b+2336)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto c
S:
	if cc == 0 {
		goto c
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = g4
	ee = Fn10003(m, b+2880)
	a = m.M
	if ee == 0 {
		goto c
	}
	goto e
l:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hb
	Fn10157(m, b+5744, b+2800, 97528, 3097680)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cf
	ei = Fn10129(m, b+2784, 102208, 10)
	a = m.M
	if ei == 0 {
		goto ai
	}
	aN = 0
	m8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hc == 7 {
		goto aj
	}
	n = aN
ak:
	if n == 0 {
		o = aN
		goto al
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(f+n)+6)))
	o = ej
al:
	if o == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+o<<2&28)+uint32(_consts[5])))
	if int32(uint32(Y)>>16) != o {
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	aO = f + ek
	aP = Y & 65535
	aQ = aP << 3
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hd
	m9 = *(*float64)(unsafe.Add(a, uint32(aO+aQ+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = m9
am:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aq
	Fn10157(m, b+3600, b+2752, 267424, 3097824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = X
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	na = *(*float64)(unsafe.Add(a, uint32(i)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = na
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ch
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hi
	Fn10157(m, b+3536, b+2736, 235848, 3097896)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hq
	Fn9876(m, b+5744, b+2720, b+2704, b+2688, b+2672)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto c
ad:
	if ce == 0 {
		goto m
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g9
	eg = Fn10003(m, b+2816)
	a = m.M
	if eg == 0 {
		goto m
	}
	goto l
ai:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hs
	Fn10157(m, b+5744, b+2656, 97528, 3097968)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ci
	eq = Fn10129(m, b+2640, 98904, 14)
	a = m.M
	if eq != 0 {
		goto c
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hu
	Fn10157(m, b+3616, b+2624, 97528, 3098040)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hw
	es = Fn10129(m, b+2608, 101888, 16)
	a = m.M
	if es != 0 {
		goto c
	}
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hy
	aR = 0
	nb = *(*float64)(unsafe.Add(a, uint32(l2)))
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hz == 7 {
		goto an
	}
	p = aR
ao:
	if p == 0 {
		q = aR
		goto ap
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(f+p)+6)))
	q = et
ap:
	if q == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+q<<2&28)+uint32(_consts[6])))
	if int32(uint32(Z)>>16) != q {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f+p)+12))
	aS = f + eu
	aT = Z & 65535
	aU = aT << 3
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hA
	nc = *(*float64)(unsafe.Add(a, uint32(aS+aU+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nc
aq:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = as
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hG
	Fn9870(m, b+3344, b+2576, b+2560, b+2544)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(ck+-1) {
		goto ar
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) != 1 {
		goto f
	}
	goto c
aj:
	n = base.I32_trunc_sat_f64_u(m8)
	goto ak
o:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hf
	Fn9162(m, b+5744, b+2768, 268152, 3097752)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto am
an:
	p = base.I32_trunc_sat_f64_u(nb)
	goto ao
p:
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hC
	Fn9162(m, b+5744, b+2592, 106520, 3098112)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aq
f:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hK
	aV = 0
	nd = *(*float64)(unsafe.Add(a, uint32(l2)))
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hL == 7 {
		goto as
	}
	r = aV
at:
	if r == 0 {
		s = aV
		goto au
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(f+r)+6)))
	s = ey
au:
	if s == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+s<<2&28)+uint32(_consts[7])))
	if int32(uint32(aa)>>16) != s {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(f+r)+12))
	aW = f + ez
	aX = aa & 65535
	aY = aX << 3
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hM
	ne = *(*float64)(unsafe.Add(a, uint32(aW+aY+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ne
av:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = X
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	nf = *(*float64)(unsafe.Add(a, uint32(i)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cn
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hP
	Fn10157(m, b+5744, b+2496, 235848, 3098256)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cp
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hS
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hV
	Fn9876(m, b+5744, b+2480, b+2464, b+2448, b+2432)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto c
ar:
	if ck == 0 {
		goto f
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hI
	ex = Fn10003(m, b+2528)
	a = m.M
	if ex != 0 {
		goto c
	}
	goto f
as:
	r = base.I32_trunc_sat_f64_u(nd)
	goto at
q:
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hO
	Fn9162(m, b+5744, b+2512, 269240, 3098184)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto av
ae:
	t = base.I32_trunc_sat_f64_u(ng)
	goto af
n:
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h1
	Fn9162(m, b+5744, b+2416, 269240, 3098328)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ah
r:
	mc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = md
	Fn10157(m, b+5744, b+1328, 130592, 3099336)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dK
	me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = mf
	Fn10157(m, b+5744, b+1312, 3152, 3099408)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dM
	mg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mh
	bU = 0
	nN = *(*float64)(unsafe.Add(a, uint32(l2)))
	mi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mi == 7 {
		goto aw
	}
	O = bU
ax:
	if O == 0 {
		P = bU
		goto ay
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = gB
ay:
	if P == 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[8])))
	if int32(uint32(am)>>16) != P {
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bV = c + gC
	bW = am & 65535
	bX = bW << 3
	mj = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mj
	nO = *(*float64)(unsafe.Add(a, uint32(bV+bX+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nO
az:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aI
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mp
	Fn9870(m, b+3088, b+1280, b+1264, b+1248)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(dO+-1) {
		goto aA
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto t
	}
g:
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mV
	b6 = 0
	nT = *(*float64)(unsafe.Add(a, uint32(l2)))
	mW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mW == 7 {
		goto aB
	}
	U = b6
aC:
	if U == 0 {
		V = b6
		goto aD
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = gR
aD:
	if V == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[9])))
	if int32(uint32(ap)>>16) != V {
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	b7 = c + gS
	b8 = ap & 65535
	b9 = b8 << 3
	mX = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mX
	nU = *(*float64)(unsafe.Add(a, uint32(b7+b9+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nU
v:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = m0
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = m5
	Fn9876(m, b+5744, b+1008, b+992, b+976, b+960)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto b
aE:
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dD
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l9
	dE = 4682098193314349056
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dD
	gw = Fn10130(m, b+160, b+144)
	a = m.M
	if gw == 0 {
		goto b
	}
	dF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dF
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = l
	dG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dG
	dH = 4688369807639183360
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dH
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = l
	dJ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	Fn9118(m, b+3072, b+128, b+112, b+96, b+80)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mb
	Fn10015(m, b+64)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aF
	dw = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aG
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dx
	Fn9876(m, b+5744, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lF
	bQ = 0
	nK = *(*float64)(unsafe.Add(a, uint32(l2)))
	lG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lG == 7 {
		goto aF
	}
	L = bQ
aG:
	if L == 0 {
		N = bQ
		goto aH
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = gp
aH:
	if N == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[10])))
	if int32(uint32(al)>>16) != N {
		goto x
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bR = c + gq
	bS = al & 65535
	bT = bS << 3
	lH = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lH
	nL = *(*float64)(unsafe.Add(a, uint32(bR+bT+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nL
aI:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dy
	lK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lL
	Fn10157(m, b+5744, b+1488, 130952, 3100128)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lP
	Fn10157(m, b+5744, b+1472, 207456, 3100200)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aH
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = lQ
	if aH == 0 {
		goto aJ
	}
	if aH != 7 {
		goto y
	}
	nM = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	if base.I32_trunc_sat_f64_u(nM) != 0 {
		goto y
	}
aJ:
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dA
aK:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lV
	l6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = l7
	Fn9933(m, b+5744, b+1440, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto b
z:
	ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lz
	Fn9162(m, b+5744, b+1584, 244464, 3099984)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto w
A:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aD
	dh = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dh
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aE
	kT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = di
	Fn9876(m, b+5744, b+1968, b+1952, b+1936, b+1920)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	dj = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dj
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dk
	kX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dk
	Fn8736(m, b+5744, b+1904, b+1888)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = k0
	Fn10157(m, b+5744, b+1872, 127160, 3100848)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dl
	Fn10157(m, b+5744, b+1856, 97528, 3100920)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dn
	ga = Fn10129(m, b+1840, 104024, 11)
	a = m.M
	if ga == 0 {
		goto aL
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = k2
	bH = 0
	nF = *(*float64)(unsafe.Add(a, uint32(l2)))
	k3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k3 == 7 {
		goto aM
	}
	H = bH
aN:
	if H == 0 {
		I = bH
		goto aO
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = gb
aO:
	if I == 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[11])))
	if int32(uint32(aj)>>16) != I {
		goto B
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bI = c + gc
	bJ = aj & 65535
	bK = bJ << 3
	k4 = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k4
	nG = *(*float64)(unsafe.Add(a, uint32(bI+bK+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nG
aP:
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(l1)
	bL = c + l1
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+144)))
	nH = *(*float64)(unsafe.Add(a, uint32(bL)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dp
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = k9
	Fn10157(m, b+5744, b+1808, 238384, 3101064)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ld
	Fn10157(m, b+5744, b+1792, 127160, 3101136)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dr
	le = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lh = *(*int64)(unsafe.Add(a, uint32(l2)))
	li = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dq
	Fn9876(m, b+5744, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
aL:
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ll
	bM = 0
	nI = *(*float64)(unsafe.Add(a, uint32(l2)))
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lm == 7 {
		goto aQ
	}
	J = bM
aR:
	if J == 0 {
		K = bM
		goto aS
	}
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = gh
aS:
	if K == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[12])))
	if int32(uint32(ak)>>16) != K {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bN = c + gi
	bO = ak & 65535
	bP = bO << 3
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ln
	nJ = *(*float64)(unsafe.Add(a, uint32(bN+bP+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nJ
aT:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ds
	lq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lr
	Fn10157(m, b+5744, b+1696, 127160, 3101280)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dv
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lu
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lx
	Fn9876(m, b+5744, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b
D:
	kR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kS
	Fn9162(m, b+5744, b+1984, 244464, 3100776)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto A
E:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aB
	kL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kL
	kP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kQ
	Fn9876(m, b+5744, b+2256, b+2240, b+2224, b+2208)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto b
F:
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kK
	Fn9162(m, b+5744, b+2272, 245352, 3101352)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto E
G:
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = au
	cY = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cY
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = av
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	Fn9876(m, b+5744, b+896, b+880, b+864, b+848)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jj
	Fn10157(m, b+5744, b+832, 130624, 3098616)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c0
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = jk
	if base.I32_wrap_i64(c0) != 72 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	nu = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fz = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(nu))))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(fz)
aV:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aw
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = jp
	if base.I32_wrap_i64(aw) != 4 {
		goto aW
	}
	c1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c1
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c2
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	Fn9070(m, b+5744, 1, b+784, b+768)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = jt
	nv = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	aM = nv
aX:
	bv = c + l1
	g = float64(0)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c3
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if jw != c3 {
		goto aZ
	}
	nx = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_lt(g, nx) != 0 {
		goto H
	}
	goto b
I:
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jd
	Fn9162(m, b+5744, b+912, 244464, 3098544)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto G
ac:
	if h != 195 {
		goto a0
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bp = fr
a1:
	if bp != 80 {
		goto b
	}
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cW
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = i7
	cX = 4681769439337644032
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cW
	ft = Fn10130(m, b+2304, b+2288)
	a = m.M
	if ft == 0 {
		goto b
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = i9
	bq = 0
	ns = *(*float64)(unsafe.Add(a, uint32(l2)))
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ja == 7 {
		goto a2
	}
	B = bq
a3:
	if B == 0 {
		C = bq
		goto a4
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = fu
a4:
	if C == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[13])))
	if int32(uint32(af)>>16) != C {
		goto F
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	br = c + fv
	bs = af & 65535
	bt = bs << 3
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(br+bs+bt&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jb
	nt = *(*float64)(unsafe.Add(a, uint32(br+bt+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nt
	goto E
ab:
	if h != 195 {
		goto a5
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bj = fe
a6:
	if bj != 65 {
		goto b
	}
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cN
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = iG
	cO = 4681464874616750080
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cN
	fg = Fn10130(m, b+2192, b+2176)
	a = m.M
	if fg == 0 {
		goto b
	}
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iI
	Fn10157(m, b+5744, b+2160, 131160, 3100344)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cP
	fi = Fn10129(m, b+2144, 127784, 1)
	a = m.M
	if fi != 0 {
		goto a7
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iM
	Fn10155(m, b+5744, b+2128, 245448, 3100416, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cR
	bk = c + l1
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+144)))
	np = *(*float64)(unsafe.Add(a, uint32(bk)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = np
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cT
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iN
	Fn10157(m, b+3552, b+2112, 236160, 3100488)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iR
	Fn10157(m, b+5744, b+2096, 127160, 3100560)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cU
	Fn10157(m, b+3424, b+2080, 128032, 3100632)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = iT
	Fn10157(m, b+3408, b+2064, 128040, 3100704)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iW
	Fn9876(m, b+5744, b+2048, b+2032, b+2016, b+2000)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
a7:
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = i3
	bl = 0
	nq = *(*float64)(unsafe.Add(a, uint32(l2)))
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i4 == 7 {
		goto a8
	}
	z = bl
a9:
	if z == 0 {
		A = bl
		goto ba
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fp
ba:
	if A == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[14])))
	if int32(uint32(ae)>>16) != A {
		goto D
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bm = c + fq
	bn = ae & 65535
	bo = bn << 3
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i5
	nr = *(*float64)(unsafe.Add(a, uint32(bm+bo+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nr
	goto A
Y:
	if h != 195 {
		goto bb
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	be = e9
bc:
	if be != 65 {
		goto b
	}
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cL
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iA
	cM = 4681450031209775104
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cL
	fb = Fn10130(m, b+1616, b+1600)
	a = m.M
	if fb == 0 {
		goto b
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = iC
	bf = 0
	nn = *(*float64)(unsafe.Add(a, uint32(l2)))
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iD == 7 {
		goto bd
	}
	x = bf
be:
	if x == 0 {
		y = bf
		goto bf
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fc
bf:
	if y == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[15])))
	if int32(uint32(ad)>>16) != y {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bg = c + fd
	bh = ad & 65535
	bi = bh << 3
	iE = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iE
	no = *(*float64)(unsafe.Add(a, uint32(bg+bi+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = no
	goto w
X:
	if h != 195 {
		goto bg
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bd = e5
bh:
	if bd != 79 {
		goto b
	}
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cI
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iy
	cJ = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cI
	e7 = Fn10130(m, b+1360, b+1344)
	a = m.M
	if e7 == 0 {
		goto b
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cK == 0 {
		goto bi
	}
	if cK != 7 {
		goto r
	}
	nm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(nm) != 0 {
		goto r
	}
bi:
	Fn10017(m, 42, 96968)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if h != 195 {
		goto bj
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a8 = e0
bk:
	if a8 != 79 {
		goto b
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cG
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = is
	cH = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cG
	e2 = Fn10130(m, b+944, b+928)
	a = m.M
	if e2 == 0 {
		goto b
	}
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = iu
	a9 = 0
	nk = *(*float64)(unsafe.Add(a, uint32(l2)))
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iv == 7 {
		goto bl
	}
	v = a9
bm:
	if v == 0 {
		w = a9
		goto bn
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = e3
bn:
	if w == 0 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[16])))
	if int32(uint32(ac)>>16) != w {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ba = c + e4
	bb = ac & 65535
	bc = bb << 3
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iw
	nl = *(*float64)(unsafe.Add(a, uint32(ba+bc+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nl
	goto G
U:
	if h != 195 {
		goto bo
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a7 = eW
bp:
	switch a7&65535 + -82 {
	case 0:
		goto bq
	default:
		goto b
	case 4:
		goto br
	}
aa:
	if h != 195 {
		goto bs
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a6 = eT
bt:
	if a6 != 65 {
		goto b
	}
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cA
	il = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = im
	cB = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	eV = Fn10130(m, b+224, b+208)
	a = m.M
	goto b
V:
	if h != 195 {
		goto bu
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a5 = eQ
bv:
	if a5 != 65 {
		goto b
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cy
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ik
	cz = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	eS = Fn10130(m, b+192, b+176)
	a = m.M
	goto b
W:
	if h != 195 {
		goto bw
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a4 = eN
bx:
	switch a4&65535 + -79 {
	case 0:
		goto by
	default:
		goto b
	case 4:
		goto aE
	}
T:
	if h != 195 {
		goto bz
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a3 = eK
bA:
	if a3 != 73 {
		goto b
	}
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cu
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ig
	cv = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cv
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	eM = Fn10130(m, b+16, b)
	a = m.M
	goto b
bz:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a3 = eL
	goto bA
bw:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a4 = eO
	goto bx
by:
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cw
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ii
	cx = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	eP = Fn10130(m, b+48, b+32)
	a = m.M
	goto b
bu:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a5 = eR
	goto bv
bs:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a6 = eU
	goto bt
bo:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a7 = eX
	goto bp
br:
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cE
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iq
	cF = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	eZ = Fn10130(m, b+288, b+272)
	a = m.M
	goto b
bq:
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cC
	in = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = io
	cD = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	eY = Fn10130(m, b+256, b+240)
	a = m.M
	goto b
bj:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a8 = e1
	goto bk
bl:
	v = base.I32_trunc_sat_f64_u(nk)
	goto bm
bg:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bd = e6
	goto bh
bb:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	be = fa
	goto bc
bd:
	x = base.I32_trunc_sat_f64_u(nn)
	goto be
a5:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bj = ff
	goto a6
a8:
	z = base.I32_trunc_sat_f64_u(nq)
	goto a9
a0:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bp = fs
	goto a1
a2:
	B = base.I32_trunc_sat_f64_u(ns)
	goto a3
aU:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jm
	Fn9872(m, b+5744, b+816)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jo
	goto aV
aW:
	if aw == 1 {
		bu = b + 3520
		goto bB
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jv
	Fn9067(m, b+5744, b+800)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bu = b + 5744
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	nw = *(*float64)(unsafe.Add(a, uint32(bu)))
	d0 = base.F64_add(nw, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = d0
	aM = d0
	goto aX
H:
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jC
	Fn10157(m, b+5744, b+720, 130624, 3098688)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c4
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = g
	bw = base.I32_wrap_i64(c4)
	if bw != 72 {
		goto bC
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto J
	}
	j = base.I32_trunc_sat_f64_u(g)
bD:
	if 2147483646 < uint32(j) {
		goto K
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto K
	}
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	by = base.I32_trunc_sat_f64_u(ny)
	ag = c + by
	fG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(fG) <= uint32(j) {
		goto h
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(fH) <= uint32(j) {
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+fI+j<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
i:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c6
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jW
	if base.I32_wrap_i64(c6) != 0 {
		goto bF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(by)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c7
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jX
	Fn9424(m, b+5744, b+608, j)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jZ
bF:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = j1
j:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 2
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = j5
	if base.F64_eq(g, aM) != 0 {
		goto bG
	}
	d1 = float64(0)
bH:
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = d1
	bz = 0
	nz = *(*float64)(unsafe.Add(a, uint32(l2)))
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j6 == 7 {
		goto bI
	}
	D = bz
bJ:
	if D == 0 {
		E = bz
		goto bK
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = fN
bK:
	if E == 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+3098760+E<<2&28)))
	if int32(uint32(ah)>>16) != E {
		goto L
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bA = c + fO
	bB = ah & 65535
	bC = bB << 3
	j7 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j7
	nA = *(*float64)(unsafe.Add(a, uint32(bA+bC+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nA
bL:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ka = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kh
	Fn9933(m, b+5744, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if base.F64_ne(g, aM) != 0 {
		goto d
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kj
	Fn10157(m, b+5744, b+496, 97528, 3098832)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c8
	fS = Fn10129(m, b+480, 104008, 11)
	a = m.M
	if fS == 0 {
		goto d
	}
	kk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kl
	Fn10157(m, b+5744, b+464, 207456, 3098904)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = az
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = km
	if az == 0 {
		goto d
	}
	if az != 7 {
		goto bM
	}
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.I32_trunc_sat_f64_u(nB) == 0 {
		goto d
	}
bM:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ko
	Fn10157(m, b+5744, b+448, 269256, 3098976)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aA
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kp
	if 1 < uint64(aA+-1) {
		goto bN
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) == 1 {
		goto M
	}
d:
	g = base.F64_add(g, float64(1))
	goto aY
aZ:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jA
	fD = Fn10149(m, b+752, b+736)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD != -1 {
		goto b
	}
	goto H
h:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c5
	goto i
bC:
	if bw&-129 != 67 {
		goto bO
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jN
	Fn9060(m, b+5744, b+672, b+656)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jP
	goto j
J:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bP
	}
	bx = 0
bQ:
	j = bx
	goto bD
bP:
	bx = -1
	goto bQ
K:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jH
	Fn9878(m, b+5744, b+640, b+624)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jJ
	goto j
bE:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
bO:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jT
	Fn9878(m, b+5744, b+704, b+688)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jV
	goto j
bG:
	d1 = float64(1)
	goto bH
bI:
	D = base.I32_trunc_sat_f64_u(nz)
	goto bJ
L:
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j9
	Fn9162(m, b+5744, b+592, 245408, 3098760)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto bL
M:
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = kt
	bD = 0
	nC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ku == 7 {
		goto bR
	}
	F = bD
bS:
	if F == 0 {
		G = bD
		goto bT
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = fW
bT:
	if G == 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+3099048+G<<2&28)))
	if int32(uint32(ai)>>16) != G {
		goto N
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bE = c + fX
	bF = ai & 65535
	bG = bF << 3
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kv
	nD = *(*float64)(unsafe.Add(a, uint32(bE+bG+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nD
bU:
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = db
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	nE = *(*float64)(unsafe.Add(a, uint32(bv)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = nE
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dc
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ky
	Fn10157(m, b+5744, b+400, 237056, 3099120)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dd
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kA
	Fn10157(m, b+5744, b+384, 207456, 3099192)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = df
	Fn10157(m, b+3472, b+368, 269256, 3099264)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kE = *(*int64)(unsafe.Add(a, uint32(l2)))
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kD
	Fn9876(m, b+5744, b+352, b+336, b+320, b+304)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto d
bN:
	if aA == 0 {
		goto d
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kr
	fV = Fn10003(m, b+432)
	a = m.M
	if fV == 0 {
		goto d
	}
	goto M
bR:
	F = base.I32_trunc_sat_f64_u(nC)
	goto bS
N:
	kw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kx
	Fn9162(m, b+5744, b+416, 245448, 3099048)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bU
aM:
	H = base.I32_trunc_sat_f64_u(nF)
	goto aN
B:
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = k6
	Fn9162(m, b+5744, b+1824, 245448, 3100992)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto aP
aQ:
	J = base.I32_trunc_sat_f64_u(nI)
	goto aR
C:
	lo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lp
	Fn9162(m, b+5744, b+1712, 245352, 3101208)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto aT
aF:
	L = base.I32_trunc_sat_f64_u(nK)
	goto aG
x:
	lI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lJ
	Fn9162(m, b+5744, b+1504, 269408, 3100056)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto aI
y:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lS
	Fn10157(m, b+5744, b+1456, 269256, 3100272)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dB
	goto aK
aw:
	O = base.I32_trunc_sat_f64_u(nN)
	goto ax
s:
	mk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ml
	Fn9162(m, b+5744, b+1296, 106784, 3099480)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto az
t:
	bY = 0
	nP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ms = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ms == 7 {
		goto bV
	}
	Q = bY
bW:
	if Q == 0 {
		R = bY
		goto bX
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = gG
bX:
	if R == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[17])))
	if int32(uint32(an)>>16) != R {
		goto O
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bZ = c + gH
	b0 = an & 65535
	b1 = b0 << 3
	mt = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mt
	nQ = *(*float64)(unsafe.Add(a, uint32(bZ+b1+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nQ
bY:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dP
	Fn10157(m, b+5744, b+1200, 245384, 3099624)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = mz
	b2 = 0
	nR = *(*float64)(unsafe.Add(a, uint32(l2)))
	mA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mA == 7 {
		goto bZ
	}
	S = b2
b0:
	if S == 0 {
		T = b2
		goto b1
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = gK
b1:
	if T == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[18])))
	if int32(uint32(ao)>>16) != T {
		goto P
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	b3 = c + gL
	b4 = ao & 65535
	b5 = b4 << 3
	mB = int64(*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mB
	nS = *(*float64)(unsafe.Add(a, uint32(b3+b5+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nS
b2:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dR
	mE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mF = *(*int64)(unsafe.Add(a, uint32(l2)))
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mH
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mE
	Fn9870(m, b+3408, b+1168, b+1152, b+1136)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mJ
	Fn10157(m, b+3392, b+1120, 128032, 3099768)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mL
	Fn10157(m, b+3376, b+1104, 128016, 3099840)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mT
	Fn9876(m, b+5744, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto g
aA:
	if dO == 0 {
		goto g
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mr
	gF = Fn10003(m, b+1232)
	a = m.M
	if gF == 0 {
		goto g
	}
	goto t
bV:
	Q = base.I32_trunc_sat_f64_u(nP)
	goto bW
O:
	mu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mv
	Fn9162(m, b+5744, b+1216, 245368, 3099552)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto bY
bZ:
	S = base.I32_trunc_sat_f64_u(nR)
	goto b0
P:
	mC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mD
	Fn9162(m, b+5744, b+1184, 244872, 3099696)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto b2
aB:
	U = base.I32_trunc_sat_f64_u(nT)
	goto aC
u:
	mY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mZ
	Fn9162(m, b+5744, b+1024, 245352, 3099912)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn3998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var eE, a, eF, eG, f, D, E, eH, g, ac, eI, eJ, eK, eL, eM, eN int32
	var ad, eO, eP, eQ, eR, eS, eT, ae, H, k, af, eU, eV, eW, eX, I int32
	var eY, eZ, e0, e1, F, e2, e3, ag, J, h, ah, e4, e5, e6, K, e7 int32
	var e8, e9, fa, fb, fc, fd, ai, L, d, aj, fe, ff, fg, N, fh, fi int32
	var fj, ak, al, fk, fl, fm, z, e, fn, fo, fp, x, i, fq, fr, fs int32
	var am, ft, fu, fv, an, fw, fx, fy, ao, ap, fz, fA, fB, aq, fC, fD int32
	var fE, ar, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, as, o, gg, gh, at, gi, gj, gk, gl int32
	var gm, gn, au, l, av, aw, gp, gq, gr, gs, ax, n, ay, az, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, A, hc, hd, he, aA int32
	var O, j, aB, hf, hg, hh, P, hi, hj, hk, hl, hm, B, hn, ho, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ int32
	var c, aC, hK, hL, hM, hN, hO, aD, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var aE, aF, hX, hY, aG, y, aH, aI, hZ, h0, h1, h2, h3, h4, aJ, h5 int64
	var aK, aL, h6, h7, aM, aN, aO, p, h8, Q, aP, h9, ia, R, ib, ic int64
	var S, q, aQ, aR, id, ie, C, ig, aS, aT, aU, ih, ii, ij, ik, r int64
	var il, im, in, io, s, aV, aW, ip, iq, ir, is, it, iu, iv, aX, aY int64
	var aZ, iw, ix, a0, a1, t, iy, iz, u, a2, a3, iA, iB, iC, iD, iE int64
	var iF, a4, a5, iG, a6, iH, iI, iJ, T, iK, iL, iM, a7, a8, iN, iO int64
	var U, V, a9, iP, ba, iQ, iR, bb, bc, iS, iT, bd, be, iU, iV, bf int64
	var bg, iW, iX, bh, bi, iY, iZ, bj, i0, i1, bk, bl, i2, i3, bm, i4 int64
	var i5, bn, i6, i7, bo, bp, bq, br, i8, i9, ja, jb, bs, bt, jc, jd int64
	var bu, bv, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, bw, bx, by, bz int64
	var jo, jp, jq, jr, bA, bB, bC, bD, bE, bF, js, jt, ju, jv, jw, jx int64
	var bG, jy, jz, bH, jA, jB, bI, jC, jD, bJ, bK, bL, bM, jE, jF, jG int64
	var jH, bN, bO, bP, bQ, bR, bS, jI, jJ, jK, jL, jM, jN, jO, jP, bT int64
	var bU, bV, bW, jQ, jR, bX, jS, jT, bY, bZ, b0, b1, jU, jV, jW, jX int64
	var b2, b3, b4, b5, b6, b7, jY, jZ, j0, j1, j2, j3, j4, j5, b8, b9 int64
	var ca, cb, cc, cd, j6, j7, j8, j9, W, ce, cf, cg, ch, ci, ka, cj int64
	var ck, kb, kc, cl, kd, ke, kf, kg, kh, ki, kj, kk, kl, cm, cn, km int64
	var kn, ko, kp, kq, co, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int64
	var cp, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int64
	var kR, kS, cq, cr, cs, ct, cu, cv, kT, kU, kV, kW, X, kX, kY, kZ int64
	var cw, k0, k1, cx, cy, cz, cA, k2, k3, k4, k5, cB, cC, cD, cE, k6 int64
	var k7, k8, k9, la, lb, lc, ld, le, lf, cF, cG, cH, cI, lg, lh, li int64
	var lj, lk, ll, lm, ln, cJ, lo, lp, cK, cL, cM, cN, lq, lr, ls, lt int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, lu, lv, lw, lx, ly, lz, lA, lB int64
	var lC, lD, cW, cX, cY, cZ, c0, c1, c2, c3, lE, lF, lG, lH, lI, lJ int64
	var lK, lL, c4, c5, c6, c7, lM, lN, c8, c9, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, da, db, dc, dd, de, df, lW, lX, lY, lZ, dg, l3, l4, dh int64
	var l5, l6, di, dj, dk, dl, l7, l8, l9, ma, dm, dn, do, dp, mb, mc int64
	var md, me, mf, mg, mh, mi, mj, mk, dq, dr, ds, dt, ml, mm, mn, mo int64
	var mp, mq, du, dv, mr, dw, ms, Y, Z, dx, dy, dz, dA, mt, mu, mv int64
	var mw, v, mx, my, mz, mA, w, dB, dC, mB, mC, dD, dE, mD, dF, mE int64
	var dG, dH, mF, mG, dI, mH, mI, dJ, dK, dL, dM, mJ, mK, mL, mM, mN int64
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, dN, dO, mZ, m0, m1 int64
	var m2, dP, m3, m4, dQ, m5, m6, dR, dS, dT, dU, m7, m8, m9, na, dV int64
	var dW, dX, dY, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, dZ int64
	var d0, d1, d2, d3, d4, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx int64
	var ny, nz, nA, d5, d6, nB, nC int64
	var d7, nD, nE, d8, d9, nF, nG, ea, nH, aa, ab, nI, eb, ec, G, ed float64
	var nJ, ee, ef, nK, eg, nL, eh, ei, nM, nN, nO, ej, ek, el, em, en float64
	var eo, ep, eq, er, nP, nQ, nR, nS, nT, nU, es, et, eu, ev, nV, ew float64
	var ex, nW, nX, ey, ez, eA, eB, nY, eC, eD, nZ, n0 float64
	eE = m.G0
	a = eE - 6928
	m.G0 = a
	if 33030144 <= uint32(a+4880) {
		goto F
	}
	eF = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(eF-(a+4880)) < 131073 {
		goto F
	}
	Fn8678(m, a+4880)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
F:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	d7 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 37
	f = *(*int32)(unsafe.Add(b, _consts[3]))
	D = f + l1
	aC = int64(*(*uint8)(unsafe.Add(b, uint32(D)+1120)))
	nD = *(*float64)(unsafe.Add(b, uint32(D)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = nD
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = aC
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = hK
	E = a + 3672
	eH = m.G0
	g = eH - 48
	m.G0 = g
	ac = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if ac == 6 {
		goto ad
	}
	if ac != 33 {
		goto ae
	}
	hL = *(*int64)(unsafe.Add(b, uint32(E)+8))
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(E)))
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = hM
	Fn8721(m, g+32, g+16)
	b = m.M
	hN = *(*int64)(unsafe.Add(b, uint32(g)+40))
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(g)+32))
	*(*int64)(unsafe.Add(b, uint32(g))) = hO
	Fn8779(m, a+4336, g)
	b = m.M
G:
	m.G0 = g + 48
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	if 1 < uint64(aD+-1) {
		goto af
	}
	d8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) == 1 {
		goto H
	}
I:
	Fn10017(m, 42, 243456)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = 2
	eI = *(*int32)(unsafe.Add(b, _consts[3]))
	nE = *(*float64)(unsafe.Add(b, uint32(E)))
	eJ = *(*int32)(unsafe.Add(b, uint32(eI+base.I32_trunc_sat_f64_u(nE))))
	eK = int32(*(*uint8)(unsafe.Add(b, uint32(eJ)+uint32(_consts[87]))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = base.F64_convert_i32_u(int32(uint32(eK)>>4) & 1)
	goto G
ae:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = 0
	goto G
H:
	Fn9120(m, a+4816, 4)
	b = m.M
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = hS
	Fn10157(m, a+4800, a+3640, 376, 5088840)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = hW
	Fn9306(m, a+4320, a+3624, a+3608)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = -2251799813685248
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = aF
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = hY
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aF
	ad = 0
	Fn9895(m, a+4864, a+3592, a+3576, a+3560, ad, a+4312)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = aG
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = y
	aH = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = y
	aI = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = y
	Fn9121(m, a+4784, a+3544, a+3528, a+3512)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = h0
	Fn10157(m, a+4848, a+3496, 127048, 5088912)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = h2
	Fn10157(m, a+4832, a+3480, 622128, 5088984)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = h4
	Fn9920(m, a+4320, a+3464)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = aJ
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = h5
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = aK
	aL = aJ & 4294967295
	if aL == 72 {
		goto ag
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = h7
	Fn9115(m, a+4320, a+3448)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = aM
	Fn10116(m, a+3432)
	b = m.M
ag:
	nF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	ae = base.I32_trunc_sat_f64_u(nF)
	H = f + ae
	aO = aL
	k = ad
ah:
	if base.I32_wrap_i64(aO) != 72 {
		goto ai
	}
	af = *(*int32)(unsafe.Add(b, uint32(H)))
	if af <= k {
		goto f
	}
	if uint32(af) <= uint32(k) {
		goto c
	}
	eU = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(eU) <= uint32(k) {
		goto c
	}
	eV = *(*int32)(unsafe.Add(b, uint32(H)+4))
	p = *(*int64)(unsafe.Add(b, uint32(f+eV+k<<3)))
	if p == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto aj
	}
	R = 1
	aa = base.F64_reinterpret_i64(p)
J:
	C = R
	G = aa
	F = k + 1
g:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = C
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ig
	Fn10157(m, a+4320, a+3304, 623648, 5089056)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aT
	ed = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = ed
	aU = aT & 4294967295
	if aU == 72 {
		goto ak
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ii
	Fn9115(m, a+4736, a+3288)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ik
	Fn10116(m, a+3272)
	b = m.M
ak:
	ag = base.I32_trunc_sat_f64_u(ed)
	J = f + ag
	h = 0
K:
	if aU != 72 {
		goto al
	}
	ah = *(*int32)(unsafe.Add(b, uint32(J)))
	if ah <= h {
		goto h
	}
	if uint32(ah) <= uint32(h) {
		goto i
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(e4) <= uint32(h) {
		goto i
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(J)+4))
	r = *(*int64)(unsafe.Add(b, uint32(f+e5+h<<3)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto am
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = r
j:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dv
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = mr
	if base.I32_wrap_i64(dv) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = base.F64_convert_i32_u(ag)
	dw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dw
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ms
	Fn9424(m, a+4704, a+616, h)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
an:
	A = h + 1
k:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = Y
	Fn10157(m, a+4320, a+600, 623672, 5089128)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dx
	Fn9920(m, a+4672, a+584)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dz
	dA = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))))
	if dA == 72 {
		goto ao
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = mu
	Fn9115(m, a+4656, a+568)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = mw
	Fn10116(m, a+552)
	b = m.M
ao:
	nW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	aA = base.I32_trunc_sat_f64_u(nW)
	O = f + aA
	j = 0
L:
	if dA != 72 {
		goto ap
	}
	aB = *(*int32)(unsafe.Add(b, uint32(O)))
	if aB <= j {
		goto d
	}
	if uint32(aB) <= uint32(j) {
		goto l
	}
	hf = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(hf) <= uint32(j) {
		goto l
	}
	hg = *(*int32)(unsafe.Add(b, uint32(O)+4))
	v = *(*int64)(unsafe.Add(b, uint32(f+hg+j<<3)))
	if v == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(v) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = v
m:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = dE
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = mD
	if base.I32_wrap_i64(dE) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = base.F64_convert_i32_u(aA)
	dF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dF
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = mE
	Fn9424(m, a+4608, a+504, j)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
ar:
	B = j + 1
n:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dG
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = mG
	Fn8778(m, a+4152, a+488)
	b = m.M
	dI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	if 1 < uint64(dI+-1) {
		goto as
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) == 1 {
		goto M
	}
N:
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = mW
	Fn10157(m, a+4592, a+344, 183536, 5089344)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = mY
	Fn10157(m, a+4320, a+328, 111736, 5089416)
	b = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = dO
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = m0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dN
	Fn8757(m, a+4320, a+312, a+296)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = m2
at:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	if dP == 0 {
		j = B
		goto L
	}
	if dP != 7 {
		goto au
	}
	nY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	if base.I32_trunc_sat_f64_u(nY) == 0 {
		j = B
		goto L
	}
au:
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = m4
	Fn8778(m, a+4120, a+280)
	b = m.M
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	if 1 < uint64(dQ+-1) {
		goto av
	}
	eC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		goto o
	}
O:
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = nm
	Fn10157(m, a+4320, a+104, 594416, 5089704)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dZ
	Fn10157(m, a+4320, a+88, 183536, 5089776)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d1
	Fn10157(m, a+4320, a+72, 111736, 5089848)
	b = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = d4
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = no
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d3
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = nq
	Fn8759(m, a+4320, a+56, a+40, a+24)
	b = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = ns
d:
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	if nt != 0 {
		goto aw
	}
	nZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(nZ) == 0 {
		h = A
		goto K
	}
aw:
	Fn10117(m)
	b = m.M
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = nu
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = nv
	Fn9116(m, a+4320, a+8)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	h = A
	goto K
af:
	if aD == 0 {
		goto I
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = hQ
	eL = Fn10003(m, a+3656)
	b = m.M
	if eL == 0 {
		goto I
	}
	goto H
f:
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if nw != 0 {
		goto ax
	}
	n0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if base.I32_trunc_sat_f64_u(n0) == 0 {
		goto ay
	}
ax:
	Fn10117(m)
	b = m.M
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ny
	Fn9116(m, a+4320, a+3384)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
ay:
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = nA
	Fn10157(m, a+4320, a+3368, 631168, 5093664)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = d5
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = nC
	Fn9881(m, l0, a+3352, a+3336)
	b = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	m.G0 = a + 6928
	return
ai:
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = ic
	Fn9207(m, a+4320, a+3416)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	ab = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	nI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	I = f + base.I32_trunc_sat_f64_u(nI)
	eY = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(eY) < 3 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(eZ) <= 2 {
		goto p
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(I)+4))
	q = *(*int64)(unsafe.Add(b, uint32(f+e0)+16))
	if q == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(q) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = q
q:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	if 1 < uint64(aR+-1) {
		goto aA
	}
	eb = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) != 1 {
		C = S
		G = ab
		F = k
		goto g
	}
	goto f
c:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = base.F64_convert_i32_u(ae)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aP
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = h9
	Fn9424(m, a+4320, a+3320, k)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	nH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	R = ia
	aa = nH
	goto J
aj:
	if p&4398046511104 == 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	nG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	Q = h8
	ea = nG
aC:
	if base.I32_wrap_i64(Q) != 0 {
		R = Q
		aa = ea
		goto J
	}
	goto c
aB:
	Q = int64(uint64(p)>>43) & 255
	ea = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aC
p:
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = aQ
	goto q
az:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto q
aA:
	if aR == 0 {
		C = S
		G = ab
		F = k
		goto g
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ie
	e1 = Fn10003(m, a+3400)
	b = m.M
	if e1 != 0 {
		goto f
	}
	C = S
	G = ab
	F = k
	goto g
i:
	du = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = du
	goto j
h:
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if ir != 0 {
		goto aD
	}
	nK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(nK) == 0 {
		goto aE
	}
aD:
	Fn10117(m)
	b = m.M
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = it
	Fn9116(m, a+4320, a+3224)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
aE:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iv
	Fn10157(m, a+4320, a+3208, 622176, 5089920)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = aY
	eg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = eg
	aZ = aY & 4294967295
	if aZ == 72 {
		goto aF
	}
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ix
	Fn9115(m, a+4320, a+3192)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = a0
	Fn10116(m, a+3176)
	b = m.M
aF:
	ai = base.I32_trunc_sat_f64_u(eg)
	L = f + ai
	d = 0
b:
	if aZ != 72 {
		goto aG
	}
	aj = *(*int32)(unsafe.Add(b, uint32(L)))
	if aj <= d {
		goto r
	}
	if uint32(aj) <= uint32(d) {
		goto s
	}
	fe = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(fe) <= uint32(d) {
		goto s
	}
	ff = *(*int32)(unsafe.Add(b, uint32(L)+4))
	t = *(*int64)(unsafe.Add(b, uint32(f+ff+d<<3)))
	if t == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(t) {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = t
t:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = a5
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = iG
	if base.I32_wrap_i64(a5) != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4088)) = base.F64_convert_i32_u(ai)
	a6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = a6
	iH = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = iH
	Fn9424(m, a+4320, a+3112, d)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = iJ
aI:
	z = a + 4704
	e = d + 1
u:
	T = *(*int64)(unsafe.Add(b, uint32(z)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = T
	iK = *(*int64)(unsafe.Add(b, uint32(z)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = iK
	if T == 0 {
		goto P
	}
	if T != 7 {
		goto aJ
	}
	nN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if base.I32_trunc_sat_f64_u(nN) == 0 {
		goto P
	}
aJ:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = iM
	Fn10157(m, a+4320, a+3096, 594632, 5089992)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = a7
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iO
	Fn10157(m, a+4320, a+3080, 3152, 5090064)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = U
	Fn10157(m, a+4320, a+3064, 139696, 5090136)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = a9
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = iP
	x = base.I32_wrap_i64(a9)
	if x|128 != 195 {
		d = e
		goto b
	}
	nO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	i = f + base.I32_trunc_sat_f64_u(nO)
	fq = *(*int32)(unsafe.Add(b, uint32(i)))
	switch fq + -9 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		d = e
		goto b
	case 4:
		goto aM
	case 5:
		goto aN
	case 9:
		goto aO
	}
al:
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = im
	Fn9207(m, a+4320, a+3256)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = io
	nJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	K = f + base.I32_trunc_sat_f64_u(nJ)
	e7 = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(e7) < 3 {
		goto v
	}
	e8 = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(e8) <= 2 {
		goto v
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(K)+4))
	s = *(*int64)(unsafe.Add(b, uint32(f+e9)+16))
	if s == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(s) {
		goto aP
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = s
w:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	if 1 < uint64(aW+-1) {
		goto aQ
	}
	ee = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) != 1 {
		A = h
		goto k
	}
	goto h
am:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
v:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = aV
	goto w
aP:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto w
aQ:
	if aW == 0 {
		A = h
		goto k
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = iq
	fa = Fn10003(m, a+3240)
	b = m.M
	if fa == 0 {
		A = h
		goto k
	}
	goto h
s:
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = a4
	goto t
r:
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	if iC != 0 {
		goto aR
	}
	nM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if base.I32_trunc_sat_f64_u(nM) == 0 {
		goto aS
	}
aR:
	Fn10117(m)
	b = m.M
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = iE
	Fn9116(m, a+4320, a+3128)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aS:
	iF = int64(*(*uint32)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))))
	aO = iF
	k = F
	goto ah
aG:
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = iz
	Fn9207(m, a+4464, a+3160)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	nL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	N = f + base.I32_trunc_sat_f64_u(nL)
	fh = *(*int32)(unsafe.Add(b, uint32(N)))
	if uint32(fh) < 3 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(fi) <= 2 {
		goto x
	}
	fj = *(*int32)(unsafe.Add(b, uint32(N)+4))
	u = *(*int64)(unsafe.Add(b, uint32(f+fj)+16))
	if u == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(u) {
		goto aT
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = u
y:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	if 1 < uint64(a3+-1) {
		goto aU
	}
	eh = *(*float64)(unsafe.Add(b, uint32(a)+4072))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) != 1 {
		z = a + 4464
		e = d
		goto u
	}
	goto r
aH:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto t
x:
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = a2
	goto y
aT:
	if u&4398046511104 != 0 {
		ak = a + 4072
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+4072)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto y
aU:
	al = a + 4464
	if a3 == 0 {
		z = al
		e = d
		goto u
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = iB
	fk = Fn10003(m, a+3144)
	b = m.M
	if fk == 0 {
		z = al
		e = d
		goto u
	}
	goto r
Q:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	if dg == 0 {
		d = e
		goto b
	}
	if dg != 7 {
		goto aV
	}
	nV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	if base.I32_trunc_sat_f64_u(nV) == 0 {
		d = e
		goto b
	}
aV:
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = l3
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = l4
	Fn8778(m, a+3880, a+2776)
	b = m.M
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	if 1 < uint64(dh+-1) {
		goto aW
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+3880))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto R
	}
S:
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = mk
	Fn10157(m, a+4320, a+2616, 183536, 5091216)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = dq
	Fn10157(m, a+4320, a+2600, 111736, 5091288)
	b = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dt
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = mm
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ds
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = mo
	Fn8759(m, a+4320, a+2584, a+2568, a+2552)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = mq
	d = e
	goto b
z:
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = lV
	Fn10157(m, a+4320, a+2856, 594416, 5090856)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = da
	Fn10157(m, a+4320, a+2840, 183536, 5090928)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = dc
	Fn10157(m, a+4320, a+2824, 111736, 5091000)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = df
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = lX
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = de
	Fn8757(m, a+4320, a+2808, a+2792)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = lZ
	goto Q
A:
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = lL
	Fn10157(m, a+4320, a+712, 183536, 5090424)
	b = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c4
	Fn10157(m, a+4320, a+696, 111736, 5090496)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c6
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = lN
	Fn10157(m, a+4320, a+680, 128032, 5090568)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c9
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = lR
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c8
	Fn8759(m, a+4320, a+664, a+648, a+632)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = lT
	d = e
	goto b
T:
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = X
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = kX
	if X == 0 {
		d = e
		goto b
	}
	if X != 7 {
		goto aX
	}
	nU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	if base.I32_trunc_sat_f64_u(nU) == 0 {
		d = e
		goto b
	}
aX:
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = kZ
	Fn8778(m, a+3816, a+2232)
	b = m.M
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	if 1 < uint64(cw+-1) {
		goto aY
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+3816))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto U
	}
V:
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = lf
	Fn10157(m, a+4320, a+2072, 183536, 5091936)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cF
	Fn10157(m, a+4320, a+2056, 111736, 5092008)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cI
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = lh
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = cH
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = lj
	Fn8759(m, a+4320, a+2040, a+2024, a+2008)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ll
aZ:
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ln
	Fn8778(m, a+3784, a+1992)
	b = m.M
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	if 1 < uint64(cJ+-1) {
		goto a0
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+3784))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto W
	}
X:
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = lD
	Fn10157(m, a+4320, a+1800, 594632, 5092368)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cW
	Fn10157(m, a+4320, a+1784, 594416, 5092440)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cY
	Fn10157(m, a+4320, a+1768, 183536, 5092512)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c0
	Fn10157(m, a+4320, a+1752, 111736, 5092584)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = c3
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = lF
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c2
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = lH
	Fn8759(m, a+4320, a+1736, a+1720, a+1704)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = lJ
	d = e
	goto b
B:
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = kS
	Fn10157(m, a+4320, a+2312, 3152, 5091576)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cq
	Fn10157(m, a+4320, a+2296, 183536, 5091648)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cs
	Fn10157(m, a+4320, a+2280, 111736, 5091720)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cv
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = kU
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cu
	Fn8757(m, a+4320, a+2264, a+2248)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = kW
	goto T
Y:
	er = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if W == 0 {
		d = e
		goto b
	}
	if W != 7 {
		goto a1
	}
	if base.I32_trunc_sat_f64_u(er) == 0 {
		d = e
		goto b
	}
a1:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ce
	Fn10157(m, a+4320, a+1336, 593312, 5093232)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = ch
	ci = int64(*(*uint8)(unsafe.Add(b, uint32(D)+1104)))
	nP = *(*float64)(unsafe.Add(b, uint32(D)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = nP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ci
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ka
	Fn10157(m, a+4320, a+1320, 465008, 5093304)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = cj
	as = 3
	Fn9120(m, a+4320, as)
	b = m.M
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = kc
	nQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	o = f + base.I32_trunc_sat_f64_u(nQ)
	gg = 195
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(gg)
	gh = 50115
	*(*uint16)(unsafe.Add(b, uint32(o)+17)) = uint16(gh)
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4694031536607985664
	*(*int64)(unsafe.Add(b, uint32(o)+32)) = 4694031742766415872
	*(*int64)(unsafe.Add(b, uint32(o)+40)) = 4694032155083276288
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(as)
	at = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[112])))
	if at != 0 {
		goto a2
	}
	gi = Fn10115(m, 673584)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3720)) = base.F64_convert_i32_u(gi)
	cl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cl
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = kf
	Fn9394(m, a+4320, a+1304, 2428656, a+1288)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
a3:
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = kl
	Fn9870(m, a+4320, a+1272, a+1256, a+1240)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cm
	Fn10157(m, a+4448, a+1224, 593496, 5093376)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = kn
	Fn10157(m, a+4432, a+1208, 150880, 5093448)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = kp
	Fn10157(m, a+4320, a+1192, 128032, 5093520)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	nR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	au = 3
	Fn9120(m, a+4416, au)
	b = m.M
	nS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	l = f + base.I32_trunc_sat_f64_u(nS)
	*(*uint8)(unsafe.Add(b, uint32(l)+17)) = uint8(kq)
	av = 195
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(av)
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(av)
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(l)+32)) = nR
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = 4694033598192287744
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(au)
	aw = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[113])))
	if aw != 0 {
		goto a4
	}
	gp = Fn10115(m, 673672)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3704)) = base.F64_convert_i32_u(gp)
	co = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = co
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = kt
	Fn9394(m, a+4320, a+1176, 2428728, a+1160)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
a5:
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = kz
	Fn9870(m, a+4400, a+1144, a+1128, a+1112)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = kB
	Fn10157(m, a+4384, a+1096, 593496, 5093592)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ax = 3
	Fn9120(m, a+4368, ax)
	b = m.M
	nT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	n = f + base.I32_trunc_sat_f64_u(nT)
	*(*uint8)(unsafe.Add(b, uint32(n)+17)) = uint8(W)
	ay = 195
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(ay)
	*(*uint8)(unsafe.Add(b, uint32(n)+18)) = uint8(ay)
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(n)+32)) = er
	*(*int64)(unsafe.Add(b, uint32(n)+40)) = 4694034354106531840
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(ax)
	az = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[114])))
	if az != 0 {
		goto a6
	}
	gt = Fn10115(m, 673760)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3688)) = base.F64_convert_i32_u(gt)
	cp = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cp
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = kE
	Fn9394(m, a+4320, a+1080, 2428800, a+1064)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
a7:
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = kK
	Fn9870(m, a+4352, a+1048, a+1032, a+1016)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = kO
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = kQ
	Fn9870(m, a+4320, a+1000, a+984, a+968)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	d = e
	goto b
C:
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = j5
	Fn10157(m, a+4320, a+1416, 150880, 5093016)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = b8
	Fn10157(m, a+4320, a+1400, 183536, 5093088)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ca
	Fn10157(m, a+4320, a+1384, 111736, 5093160)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = cd
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cc
	Fn8757(m, a+4320, a+1368, a+1352)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = j9
	goto Y
P:
	Fn10017(m, 42, 96968)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = jP
	Fn10157(m, a+4320, a+1624, 150880, 5092656)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bT
	Fn10157(m, a+4320, a+1608, 139696, 5092728)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bV
	f2 = Fn10129(m, a+1592, 102208, 10)
	b = m.M
	if f2 == 0 {
		d = e
		goto b
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = jR
	Fn8778(m, a+3752, a+1576)
	b = m.M
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	if 1 < uint64(bX+-1) {
		goto a9
	}
	ep = *(*float64)(unsafe.Add(b, uint32(a)+3752))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) == 1 {
		goto Z
	}
	goto C
ba:
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bG
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = jz
	bH = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bG
	fT = Fn10130(m, a+2504, a+2488)
	b = m.M
	if fT == 0 {
		d = e
		goto b
	}
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = jB
	Fn8778(m, a+3848, a+2472)
	b = m.M
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	if 1 < uint64(bI+-1) {
		goto bb
	}
	en = *(*float64)(unsafe.Add(b, uint32(a)+3848))
	eo = float64(0)
	if base.F64_gt(en, eo)|base.F64_lt(en, eo) == 1 {
		goto aa
	}
	goto B
ab:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bx
	by = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = by
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bz
	Fn9303(m, a+4320, a+2984, a+2968, -1892672149)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = jr
	Fn10157(m, a+4320, a+2952, 594416, 5090640)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bA
	Fn10157(m, a+4320, a+2936, 183536, 5090712)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bC
	Fn10157(m, a+4320, a+2920, 111736, 5090784)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = bF
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = jv
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bE
	Fn9870(m, a+4320, a+2904, a+2888, a+2872)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jx
	goto Q
bc:
	if bk == 0 {
		goto z
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = jn
	fN = Fn10003(m, a+3000)
	b = m.M
	if fN == 0 {
		goto z
	}
	goto ab
e:
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i5
	Fn8778(m, a+3944, a+888)
	b = m.M
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	if 1 < uint64(bn+-1) {
		goto bd
	}
	el = *(*float64)(unsafe.Add(b, uint32(a)+3944))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto ac
	}
	goto A
be:
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bl
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i3
	bm = 4681765591046946816
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bl
	fG = Fn10130(m, a+952, a+936)
	b = m.M
	if fG == 0 {
		d = e
		goto b
	}
	goto e
aK:
	if x != 195 {
		goto bf
	}
	fD = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	ar = fD
bg:
	if ar != 76 {
		d = e
		goto b
	}
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = bi
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iZ
	bj = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bi
	fF = Fn10130(m, a+3048, a+3032)
	b = m.M
	if fF == 0 {
		d = e
		goto b
	}
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = i1
	Fn8778(m, a+3912, a+3016)
	b = m.M
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	if 1 < uint64(bk+-1) {
		goto bc
	}
	ej = *(*float64)(unsafe.Add(b, uint32(a)+3912))
	ek = float64(0)
	if base.F64_gt(ej, ek)|base.F64_lt(ej, ek) == 1 {
		goto ab
	}
	goto z
aN:
	if x != 195 {
		goto bh
	}
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	aq = fA
bi:
	if aq != 67 {
		d = e
		goto b
	}
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bg
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = iX
	bh = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bg
	fC = Fn10130(m, a+2536, a+2520)
	b = m.M
	if fC == 0 {
		d = e
		goto b
	}
	goto e
aL:
	if x != 195 {
		goto bj
	}
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	ao = fx
bk:
	ap = ao & 65535
	if ap == 83 {
		goto ba
	}
	if ap != 77 {
		d = e
		goto b
	}
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = be
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = iV
	bf = 4693396568642945024
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = be
	fz = Fn10130(m, a+1688, a+1672)
	b = m.M
	if fz == 0 {
		d = e
		goto b
	}
	goto e
aM:
	if x != 195 {
		goto bl
	}
	fu = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	an = fu
bm:
	switch an&65535 + -74 {
	case 0:
		goto bn
	default:
		d = e
		goto b
	case 4:
		goto be
	}
aO:
	if x != 195 {
		goto bo
	}
	fr = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	am = fr
bp:
	if am != 70 {
		d = e
		goto b
	}
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = ba
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = iR
	bb = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ba
	ft = Fn10130(m, a+920, a+904)
	b = m.M
	if ft == 0 {
		d = e
		goto b
	}
	goto e
bo:
	fs = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	am = fs
	goto bp
bl:
	fv = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	an = fv
	goto bm
bn:
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = bc
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = iT
	bd = 4693453537089159168
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bc
	fw = Fn10130(m, a+1656, a+1640)
	b = m.M
	if fw != 0 {
		goto a8
	}
	d = e
	goto b
bj:
	fy = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	ao = fy
	goto bk
bh:
	fB = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	aq = fB
	goto bi
bf:
	fE = int32(*(*uint16)(unsafe.Add(b, uint32(i)+4)))
	ar = fE
	goto bg
ac:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bp
	bq = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = bq
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = br
	Fn9303(m, a+4640, a+856, a+840, 1512546099)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = i9
	Fn10157(m, a+4624, a+824, 183536, 5090208)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = jb
	Fn10157(m, a+4320, a+808, 111736, 5090280)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = bs
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = jd
	Fn10157(m, a+4320, a+792, 128032, 5090352)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = bv
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = jj
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bv
	Fn9876(m, a+4320, a+776, a+760, a+744, a+728)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jl
	d = e
	goto b
bd:
	if bn == 0 {
		goto A
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i7
	fH = Fn10003(m, a+872)
	b = m.M
	if fH == 0 {
		goto A
	}
	goto ac
aa:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = bK
	bL = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bL
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bM
	Fn9303(m, a+4320, a+2440, a+2424, -1892672149)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = jH
	Fn10157(m, a+4320, a+2408, 3152, 5091360)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bN
	Fn10157(m, a+4320, a+2392, 183536, 5091432)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bP
	Fn10157(m, a+4320, a+2376, 111736, 5091504)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = bS
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = jL
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bR
	Fn9870(m, a+4320, a+2360, a+2344, a+2328)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = jN
	goto T
bb:
	if bI == 0 {
		goto B
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3856))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = jD
	fU = Fn10003(m, a+2456)
	b = m.M
	if fU == 0 {
		goto B
	}
	goto aa
Z:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bZ
	b0 = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = b1
	Fn9303(m, a+4320, a+1544, a+1528, -1892672149)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = jX
	Fn10157(m, a+4320, a+1512, 150880, 5092800)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = b2
	Fn10157(m, a+4320, a+1496, 183536, 5092872)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = b4
	Fn10157(m, a+4320, a+1480, 111736, 5092944)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = b7
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = j1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b6
	Fn9870(m, a+4320, a+1464, a+1448, a+1432)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = j3
	goto Y
a9:
	if bX == 0 {
		goto C
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = jT
	f3 = Fn10003(m, a+1560)
	b = m.M
	if f3 == 0 {
		goto C
	}
	goto Z
a2:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(at)
	goto a3
a4:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(aw)
	goto a5
a6:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(az)
	goto a7
U:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cy
	cz = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cz
	cA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cA
	Fn9303(m, a+4320, a+2200, a+2184, 1512546099)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = k5
	Fn10157(m, a+4320, a+2168, 183536, 5091792)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = cB
	Fn10157(m, a+4320, a+2152, 111736, 5091864)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = cE
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = k9
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cD
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = lb
	Fn9876(m, a+4320, a+2136, a+2120, a+2104, a+2088)
	b = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ld
	goto aZ
aY:
	if cw == 0 {
		goto V
	}
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = k1
	gB = Fn10003(m, a+2216)
	b = m.M
	if gB == 0 {
		goto V
	}
	goto U
W:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = cL
	cM = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = cM
	cN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = cN
	Fn9303(m, a+4320, a+1960, a+1944, 1512546099)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = lt
	Fn10157(m, a+4320, a+1928, 594632, 5092080)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = cO
	Fn10157(m, a+4320, a+1912, 594416, 5092152)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = cQ
	Fn10157(m, a+4320, a+1896, 183536, 5092224)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cS
	Fn10157(m, a+4320, a+1880, 111736, 5092296)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = cV
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = lx
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cU
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = lz
	Fn9876(m, a+4320, a+1864, a+1848, a+1832, a+1816)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = lB
	d = e
	goto b
a0:
	if cJ == 0 {
		goto X
	}
	lo = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = lp
	gJ = Fn10003(m, a+1976)
	b = m.M
	if gJ == 0 {
		goto X
	}
	goto W
R:
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dj
	dk = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = dk
	dl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = dl
	Fn9303(m, a+4320, a+2744, a+2728, 1512546099)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ma
	Fn10157(m, a+4320, a+2712, 183536, 5091072)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = dm
	Fn10157(m, a+4320, a+2696, 111736, 5091144)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = dp
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = mc
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = me
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = do
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = mg
	Fn9876(m, a+4320, a+2680, a+2664, a+2648, a+2632)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = mi
	d = e
	goto b
aW:
	if dh == 0 {
		goto S
	}
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+3880))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = l6
	g3 = Fn10003(m, a+2760)
	b = m.M
	if g3 == 0 {
		goto S
	}
	goto R
l:
	dD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = dD
	goto m
ap:
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = my
	Fn9207(m, a+4320, a+536)
	b = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = mA
	nX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	P = f + base.I32_trunc_sat_f64_u(nX)
	hi = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(hi) < 3 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(hj) <= 2 {
		goto D
	}
	hk = *(*int32)(unsafe.Add(b, uint32(P)+4))
	w = *(*int64)(unsafe.Add(b, uint32(f+hk)+16))
	if w == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(w) {
		goto bq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = w
E:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if 1 < uint64(dC+-1) {
		goto br
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) != 1 {
		B = j
		goto n
	}
	goto d
aq:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto m
D:
	dB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = dB
	goto E
bq:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto E
br:
	if dC == 0 {
		B = j
		goto n
	}
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = mC
	hl = Fn10003(m, a+520)
	b = m.M
	if hl != 0 {
		goto d
	}
	B = j
	goto n
M:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = dK
	dL = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = dL
	dM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dM
	Fn9303(m, a+4576, a+456, a+440, -1892672149)
	b = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = mJ
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = mK
	Fn10157(m, a+4560, a+424, 183536, 5089200)
	b = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = mL
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = mM
	Fn10157(m, a+4544, a+408, 111736, 5089272)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = mN
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = mP
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = mR
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = mS
	Fn9870(m, a+4320, a+392, a+376, a+360)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = mU
	goto at
as:
	if dI == 0 {
		goto N
	}
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = mI
	hn = Fn10003(m, a+472)
	b = m.M
	if hn == 0 {
		goto N
	}
	goto M
o:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = dS
	dT = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = dT
	dU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dU
	Fn9303(m, a+4320, a+248, a+232, 1512546099)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = na
	Fn10157(m, a+4320, a+216, 594416, 5089488)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dV
	Fn10157(m, a+4320, a+200, 183536, 5089560)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dY
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dX
	Fn10157(m, a+4528, a+184, 111736, 5089632)
	b = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = nc
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ne
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ni
	Fn9876(m, a+4320, a+168, a+152, a+136, a+120)
	b = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = nk
	goto d
av:
	if dQ == 0 {
		goto O
	}
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = m6
	hv = Fn10003(m, a+264)
	b = m.M
	if hv == 0 {
		goto O
	}
	goto o
	goto o
}
func Fn4419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fl, b, fm, fn, bf, c, l, fo, n, aw, fp, bg, bh, bi, fq, fr int32
	var o, bj, p, fs, q, ax, ft, bk, bl, bm, fu, fv, fw, fx, e, r int32
	var bn, s, fy, t, ay, fz, bo, bp, bq, fA, fB, az, fC, br, u, fD int32
	var v, aA, fE, bs, bt, bu, bv, w, fF, x, aB, fG, bw, bx, by, fH int32
	var fI, fJ, bz, y, fK, z, aC, fL, bA, bB, bC, fM, bD, fN, fO, bE int32
	var A, fP, B, aD, fQ, bF, bG, bH, fR, fS, fT, fU, fV, fW, fX, bI int32
	var C, fY, D, aE, fZ, bJ, bK, bL, f0, bM, E, f1, F, aF, f2, bN int32
	var bO, bP, f3, f4, f5, f6, bQ, G, f7, H, aG, f8, bR, bS, bT, f9 int32
	var bU, I, ga, J, aH, gb, bV, bW, bX, gc, gd, ge, K, L, bY, gf int32
	var gg, gh, bZ, N, gi, O, aI, gj, b0, b1, b2, gk, b3, b4, b5, gl int32
	var gm, gn, gp, gq, gr, gs, b6, P, gt, Q, aJ, gu, b7, b8, b9, gv int32
	var gw, gx, ca, R, gy, S, aK, gz, cb, cc, cd, gA, gB, T, U, ce int32
	var gC, gD, gE, cf, V, gF, W, aL, gG, cg, ch, ci, gH, cj, ck, gI int32
	var gJ, gK, gL, cl, X, gM, Y, aM, gN, cm, cn, co, gO, cp, cq, gP int32
	var gQ, gR, cr, Z, gS, aa, aN, gT, cs, ct, cu, gU, cv, cw, gV, gW int32
	var ab, ac, cx, gX, gY, gZ, g0, g1, cy, ad, g2, ae, aO, g3, cz, cA int32
	var cB, g4, cC, cD, g5, g6, g7, g8, g9, ha, af, hb, cE, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, cF, aP, hr, hs int32
	var cG, ag, ht, ah, aQ, hu, cH, cI, cJ, hv, cK, cL, hw, hx, hy, hz int32
	var ai, hA, cM, hB, hC, hD, hE, hF, cN, aj, hG, ak, aR, hH, cO, cP int32
	var cQ, hI, hJ, hK, cR, al, hL, am, aS, hM, cS, cT, cU, hN, hO, an int32
	var ao, cV, cW, hP, cX, ap, hQ, aq, aT, hR, cY, cZ, c0, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, c1, ar, h6, as, aU int32
	var h7, c2, c3, c4, h8, h9, ia, ib, c5, at, ic, au, aV, id, c6, c7 int32
	var c8, ie, ig, ih, ii, c9, ij, ik, il, im, in int32
	var d, io, ip, iq, ir, is, it, aW, aX, iu, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, aY, aZ, iE, iF, iG, iH, iI, iJ, da, iK, iL, iM, iN int64
	var iO, iP, db, dc, k, iQ, iR, iS, iT, iU, iV, dd, de, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, i5, a0, df, dg, i6, i7, i8, dh, i9, ja int64
	var jb, jc, jd, je, jf, jg, a1, a2, jh, ji, jj, jk, jl, jm, di, jn int64
	var jo, jp, jq, dj, jr, js, dk, dl, dm, dn, jt, ju, jv, jw, jx, jy int64
	var do, dp, jz, jA, jB, jC, dq, dr, ds, dt, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, du, dv, jV, jW int64
	var jX, jY, dw, dx, dy, dz, jZ, j0, j1, j2, j3, j4, j5, j6, dA, j7 int64
	var j8, j9, ka, kb, dB, dC, kc, kd, ke, kf, kg, kh, ki, kj, kk, dD int64
	var dE, dF, kl, dG, dH, km, kn, ko, kp, kq, kr, dI, dJ, ks, kt, dK int64
	var ku, kv, kw, kx, dL, dM, dN, dO, ky, kz, kA, kB, kC, kD, a3, a4 int64
	var kE, kF, kG, kH, dP, dQ, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var a5, a6, kS, kT, kU, kV, kW, kX, kY, kZ, dR, k0, k1, k2, k3, k4 int64
	var k5, k6, k7, k8, k9, la, dS, dT, dU, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, dV, dW, dX, dY, lm, ln, lo, lp, lq, lr, dZ, d0 int64
	var ls, lt, d1, d2, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int64
	var lG, lH, lI, lJ, lK, lL, lM, lN, lO, d3, d4, lP, lQ, d5, d6, lR int64
	var d7, d8, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, d9, l6, l7, l8 int64
	var l9, ma, ea, mb, mc, md, me, eb, mf, mg, mh, mi, mj, mk, ml, mm int64
	var ec, ed, ee, mn, ef, eg, mo, mp, mq, mr, eh, f, ms, mt, mu, mv int64
	var mw, mx, my, mz, ei, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK int64
	var mL, mM, mN, mO, ej, mP, mQ, mR, mS, ek, mT, mU, mV, mW, mX, mY int64
	var el, g, mZ, m0, m1, m2, m3, h, m4, m5, m6, m7, em, en, m8, m9 int64
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, eo, ep, eq, er int64
	var nm, es, et, nn, no, eu, ev, i, np, nq, nr, ns, nt, ew, nu, nv int64
	var nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, ex, ey, nJ int64
	var nK, nL, nM, nN, nO, nP, nQ, a7, a8, nR, nS, nT, nU, nV, nW, nX int64
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6, a9, ba, n7, n8, n9, oa, ob int64
	var oc, ez, od, oe, of, og, oh, oi, oj, eA, eB, ok, ol, om, on, eC int64
	var oo, op, eD, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, eE int64
	var oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, eF, oO, oP, oQ int64
	var oR, oS, oT, eG, eH, oU, oV, eI, oW, oX, oY, oZ, eJ, o0, o1, o2 int64
	var o3, o4, o5, bb, bc, eK, eL, o6, o7, o8, o9, pa, pb, pc, pd, pe int64
	var pf, bd, be, eM, eN, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq int64
	var pr, eO, ps, eP, eQ, pt, pu, eR, eS, eT, eU, pv, pw, px, py, pz int64
	var pA, pB, pC int64
	var pD, pE, pF, pG, eV, eW, j, pH, pI, av, pJ, pK, pL, pM, pN, pO float64
	var pP, eX, eY, pQ, pR, eZ, e0, e1, e2, pS, pT, pU, pV, pW, pX, pY float64
	var pZ, p0, p1, p2, p3, e3, e4, p4, p5, p6, p7, p8, p9, qa, qb, qc float64
	var qd, qe, qf, qg, qh, qi, qj, e5, e6, e7, e8, qk, ql, qm, qn, qo float64
	var e9, fa, fb, fc, fd, fe, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy float64
	var qz, qA, ff, fg, fh, fi, fj, fk, qB, qC, qD, qE, qF float64
	_ = fC
	fl = m.G0
	b = fl - 6112
	m.G0 = b
	if 33030144 <= uint32(b+4048) {
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fm-(b+4048)) < 131073 {
		goto p
	}
	Fn8678(m, b+4048)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = d
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d
	bf = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	pD = *(*float64)(unsafe.Add(a, uint32(l2)))
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iq == 7 {
		goto ab
	}
	l = bf
ac:
	if l == 0 {
		n = bf
		goto ad
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = fo
ad:
	if n == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[121])))
	if int32(uint32(aw)>>16) != n {
		goto q
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bg = c + fp
	bh = aw & 65535
	bi = bh << 3
	ir = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ir
	pE = *(*float64)(unsafe.Add(a, uint32(bg+bi+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pE
ae:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aX
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ix
	Fn9870(m, b+4032, b+3248, b+3232, b+3216)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	o = 0
	bj = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bj))) = o
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(bj)
	pF = *(*float64)(unsafe.Add(a, uint32(l2)))
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iA == 7 {
		goto af
	}
	p = o
ag:
	if p == 0 {
		q = o
		goto ah
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = fs
ah:
	if q == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[124])))
	if int32(uint32(ax)>>16) != q {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bk = c + ft
	bl = ax & 65535
	bm = bl << 3
	iB = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = iB
	pG = *(*float64)(unsafe.Add(a, uint32(bk+bm+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pG
ai:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aZ
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iH
	Fn9870(m, b+3968, b+3184, b+3168, b+3152)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = 0
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iJ
	Fn10157(m, l0, b+3136, 164736, 3265296)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(da+-1) {
		goto aj
	}
	eV = *(*float64)(unsafe.Add(a, uint32(l0)))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) != 1 {
		goto g
	}
b:
	om = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = on
	Fn4417(m, b+6096, b+800)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(eC+-1) {
		goto ak
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	fg = float64(0)
	if base.F64_gt(ff, fg)|base.F64_lt(ff, fg) == 1 {
		goto s
	}
t:
	eE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4040)))
	if eE == 0 {
		goto al
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = oF
	Fn9166(m, b+6096, b+704, 164672, b+688, 3269184, 1)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = oL
	Fn9166(m, b+6096, b+672, 164696, b+656, 3269256, 1)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oN
	eF = eE
am:
	if base.I32_wrap_i64(eF) == 0 {
		goto an
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = oR
	Fn9166(m, b+6096, b+640, 164720, b+624, 3269328, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oT
	eG = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = eG
	eH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eH
	oU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eH
	Fn9906(m, b+3344, b+608, b+592)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(eI+-1) {
		goto ao
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) != 1 {
		goto h
	}
ap:
	pm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pp
	Fn10155(m, b+4016, b+560, 245448, 3269400, 1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(l1)
	ii = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	c9 = c + ii
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(c9)+1008)))
	qF = *(*float64)(unsafe.Add(a, uint32(c9)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eO
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ps
	Fn10157(m, b+6096, b+544, 288808, 3269472)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eP
	pt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pu
	Fn10155(m, b+6096, b+528, 245536, 3269544, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eR
	Fn10157(m, b+6096, b+512, 262944, 3269616)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = eU
	pv = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	py = *(*int64)(unsafe.Add(a, uint32(l2)))
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = py
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eT
	Fn9876(m, b+3312, b+496, b+480, b+464, b+448)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = pC
	Fn10015(m, b+432)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ab:
	l = base.I32_trunc_sat_f64_u(pD)
	goto ac
q:
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = it
	Fn9162(m, b+6096, b+3264, 269176, 3265152)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto ae
af:
	p = base.I32_trunc_sat_f64_u(pF)
	goto ag
r:
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iD
	Fn9162(m, b+6096, b+3200, 289272, 3265224)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto ai
g:
	e = c + l1
	r = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	j = base.F64_convert_i32_u(l1)
c:
	bn = 0
	pH = *(*float64)(unsafe.Add(a, uint32(l2)))
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iM == 7 {
		goto aq
	}
	s = bn
ar:
	if s == 0 {
		t = bn
		goto as
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = fy
as:
	if t == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+3265368+t<<2&28)))
	if int32(uint32(ay)>>16) != t {
		goto u
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bo = c + fz
	bp = ay & 65535
	bq = bp << 3
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = iN
	pI = *(*float64)(unsafe.Add(a, uint32(bo+bq+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pI
at:
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = db
	Fn10157(m, b+4000, b+3088, 97528, 3265440)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	k = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	if k != 1 {
		goto au
	}
	if base.F64_eq(av, float64(144)) != 0 {
		goto v
	}
	if base.F64_eq(av, float64(143)) != 0 {
		goto w
	}
	if base.F64_eq(av, float64(5)) != 0 {
		goto x
	}
y:
	cX = 0
	qz = *(*float64)(unsafe.Add(a, uint32(l2)))
	og = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if og == 7 {
		goto av
	}
	ap = cX
aw:
	if ap == 0 {
		aq = cX
		goto ax
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+ap)+6)))
	aq = hQ
ax:
	if aq == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+3267312+aq<<2&28)))
	if int32(uint32(aT)>>16) != aq {
		goto z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c+ap)+12))
	cY = c + hR
	cZ = aT & 65535
	c0 = cZ << 3
	oh = int64(*(*uint8)(unsafe.Add(a, uint32(cY+cZ+c0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = oh
	qA = *(*float64)(unsafe.Add(a, uint32(cY+c0+aT&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qA
ay:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eA
	ok = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ol
	Fn9881(m, b+6096, b+3056, b+3040)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto c
aj:
	if da == 0 {
		goto g
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iL
	fx = Fn10003(m, b+3120)
	a = m.M
	if fx != 0 {
		goto b
	}
	goto g
aq:
	s = base.I32_trunc_sat_f64_u(pH)
	goto ar
u:
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iP
	Fn9162(m, b+6096, b+3104, 245536, 3265368)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto at
i:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = nI
	qu = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	hE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(qu))+12))
	if hE == 0 {
		goto az
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ex
	Fn10157(m, b+3904, b+224, 111680, 3265800)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nM
	cN = 0
	qv = *(*float64)(unsafe.Add(a, uint32(l2)))
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nN == 7 {
		goto aA
	}
	aj = cN
aB:
	if aj == 0 {
		ak = cN
		goto aC
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(c+aj)+6)))
	ak = hG
aC:
	if ak == 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+3265872+ak<<2&28)))
	if int32(uint32(aR)>>16) != ak {
		goto A
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c+aj)+12))
	cO = c + hH
	cP = aR & 65535
	cQ = cP << 3
	nO = int64(*(*uint8)(unsafe.Add(a, uint32(cO+cP+cQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = nO
	qw = *(*float64)(unsafe.Add(a, uint32(cO+cQ+aR&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qw
aD:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	nR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nU
	Fn9870(m, b+3824, b+192, b+176, b+160)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n0
	Fn9870(m, b+6096, b+144, b+128, b+112)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto c
d:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ma
	Fn4417(m, b+6096, b+1600)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(ea+-1) {
		goto aE
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	e6 = float64(0)
	if base.F64_gt(e5, e6)|base.F64_lt(e5, e6) != 1 {
		goto j
	}
f:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = mO
	Fn4417(m, b+6096, b+1312)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(ej+-1) {
		goto aF
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	fa = float64(0)
	if base.F64_gt(e9, fa)|base.F64_lt(e9, fa) != 1 {
		goto k
	}
	goto b
l:
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ll
	qd = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	gK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(qd))+12))
	if gK == 0 {
		goto aG
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dV
	Fn10157(m, b+6096, b+2592, 111680, 3266952)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dX
	lm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ln
	cl = 0
	qe = *(*float64)(unsafe.Add(a, uint32(l2)))
	lo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lo == 7 {
		goto aH
	}
	X = cl
aI:
	if X == 0 {
		Y = cl
		goto aJ
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = gM
aJ:
	if Y == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+3267024+Y<<2&28)))
	if int32(uint32(aM)>>16) != Y {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	cm = c + gN
	cn = aM & 65535
	co = cn << 3
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(cm+cn+co&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = lp
	qf = *(*float64)(unsafe.Add(a, uint32(cm+co+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qf
aK:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dZ
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = d0
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = lt
	d1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = d1
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d1
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(cp)
	cq = c + cp
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+320)))
	qg = *(*float64)(unsafe.Add(a, uint32(cq)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = qg
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = d2
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = lu
	Fn10157(m, b+3744, b+2560, 246024, 3267096)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ly = *(*int64)(unsafe.Add(a, uint32(l2)))
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = lx
	Fn9876(m, b+3728, b+2544, b+2528, b+2512, b+2496)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = lI
	Fn9870(m, b+6096, b+2480, b+2464, b+2448)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto c
m:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+3960))
	if gE != 7 {
		goto aL
	}
	p9 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	if base.I32_trunc_sat_f64_u(p9) == 0 {
		goto d
	}
aL:
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = k6
	cf = 0
	qa = *(*float64)(unsafe.Add(a, uint32(l2)))
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k7 == 7 {
		goto aM
	}
	V = cf
aN:
	if V == 0 {
		W = cf
		goto aO
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = gF
aO:
	if W == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[126])))
	if int32(uint32(aL)>>16) != W {
		goto C
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	cg = c + gG
	ch = aL & 65535
	ci = ch << 3
	k8 = int64(*(*uint8)(unsafe.Add(a, uint32(cg+ch+ci&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = k8
	qb = *(*float64)(unsafe.Add(a, uint32(cg+ci+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qb
aP:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 37
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(cj)
	ck = c + cj
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+1008)))
	qc = *(*float64)(unsafe.Add(a, uint32(ck)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dU
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lb
	Fn10157(m, b+3888, b+1680, 288688, 3267600)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lf = *(*int64)(unsafe.Add(a, uint32(l2)))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = le
	Fn9876(m, b+6096, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto b
aQ:
	if dj == 0 {
		goto m
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k4
	gD = Fn10003(m, b+1712)
	a = m.M
	if gD != 0 {
		goto d
	}
	goto m
D:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = dB
	kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kd
	Fn9881(m, b+3776, b+3008, b+2992)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = kf
	bZ = 0
	p1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kg == 7 {
		goto aR
	}
	N = bZ
aS:
	if N == 0 {
		O = bZ
		goto aT
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = gi
aT:
	if O == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+3266592+O<<2&28)))
	if int32(uint32(aI)>>16) != O {
		goto E
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	b0 = c + gj
	b1 = aI & 65535
	b2 = b1 << 3
	kh = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	b3 = b0 + b2 + aI&65528 + 8
	dD = kh
aU:
	dE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dE
	p2 = *(*float64)(unsafe.Add(a, uint32(b3)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = p2
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = j
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(b4)
	b5 = c + b4
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(b5)+320)))
	p3 = *(*float64)(unsafe.Add(a, uint32(b5)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dF
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kl
	Fn10157(m, b+6096, b+2960, 245976, 3266664)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dH
	km = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ko
	Fn9870(m, b+6096, b+2944, b+2928, b+2912)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kr
	Fn9907(m, b+6096, b+2896)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dI
	dJ = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dJ
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dJ
	Fn9906(m, b+3584, b+2880, b+2864)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(dK+-1) {
		goto aV
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	e4 = float64(0)
	if base.F64_gt(e3, e4)|base.F64_lt(e3, e4) == 1 {
		goto F
	}
	goto l
G:
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kb
	Fn9162(m, b+6096, b+3024, 244960, 3266520)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto D
w:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = js
	pS = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	fW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(pS))+12))
	if fW == 0 {
		goto aW
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dk
	Fn10157(m, b+6096, b+2288, 111680, 3266016)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dm
	jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ju
	bI = 0
	pT = *(*float64)(unsafe.Add(a, uint32(l2)))
	jv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jv == 7 {
		goto aX
	}
	C = bI
aY:
	if C == 0 {
		D = bI
		goto aZ
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = fY
aZ:
	if D == 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+3266088+D<<2&28)))
	if int32(uint32(aE)>>16) != D {
		goto H
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bJ = c + fZ
	bK = aE & 65535
	bL = bK << 3
	jw = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = jw
	pU = *(*float64)(unsafe.Add(a, uint32(bJ+bL+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pU
a0:
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = do
	bM = 0
	pV = *(*float64)(unsafe.Add(a, uint32(l2)))
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jz == 7 {
		goto a1
	}
	E = bM
a2:
	if E == 0 {
		F = bM
		goto a3
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = f1
a3:
	if F == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+3266160+F<<2&28)))
	if int32(uint32(aF)>>16) != F {
		goto I
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bN = c + f2
	bO = aF & 65535
	bP = bO << 3
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = jA
	pW = *(*float64)(unsafe.Add(a, uint32(bN+bP+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pW
a4:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dq
	Fn10157(m, b+3808, b+2240, 3152, 3266232)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ds
	dt = 4681907428046929920
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dt
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ds
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jF
	Fn9876(m, b+3792, b+2224, b+2208, b+2192, b+2176)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jO
	Fn9870(m, b+6096, b+2160, b+2144, b+2128)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto c
v:
	bv = 0
	pL = *(*float64)(unsafe.Add(a, uint32(l2)))
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iS == 7 {
		goto a5
	}
	w = bv
a6:
	if w == 0 {
		x = bv
		goto a7
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = fF
a7:
	if x == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+3265512+x<<2&28)))
	if int32(uint32(aB)>>16) != x {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bw = c + fG
	bx = aB & 65535
	by = bx << 3
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = iT
	pM = *(*float64)(unsafe.Add(a, uint32(bw+by+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pM
a8:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dd
	Fn10157(m, b+6096, b+1936, 262944, 3265584)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	pN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = iW
	*(*float64)(unsafe.Add(a, uint32(l3))) = pN
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iY
	Fn9907(m, b+6096, b+1920)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = i0
	bz = 0
	pO = *(*float64)(unsafe.Add(a, uint32(l2)))
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i1 == 7 {
		goto a9
	}
	y = bz
ba:
	if y == 0 {
		z = bz
		goto bb
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = fK
bb:
	if z == 0 {
		goto K
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+3265656+z<<2&28)))
	if int32(uint32(aC)>>16) != z {
		goto K
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bA = c + fL
	bB = aC & 65535
	bC = bB << 3
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	bD = bA + bC + aC&65528 + 8
	a0 = i2
bc:
	pP = *(*float64)(unsafe.Add(a, uint32(bD)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = a0
	df = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = df
	dg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a0
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i7
	Fn9870(m, b+3680, b+1888, b+1872, b+1856)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(dh+-1) {
		goto bd
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) == 1 {
		goto L
	}
	goto i
x:
	br = 0
	pJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iQ == 7 {
		goto be
	}
	u = br
bf:
	if u == 0 {
		v = br
		goto bg
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = fD
bg:
	if v == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+3266520+v<<2&28)))
	if int32(uint32(aA)>>16) != v {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bs = c + fE
	bt = aA & 65535
	bu = bt << 3
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = iR
	pK = *(*float64)(unsafe.Add(a, uint32(bs+bu+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pK
	goto D
au:
	az = base.I32_trunc_sat_f64_u(av)
	fC = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto bh
	}
	if az == 144 {
		goto v
	}
bh:
	if base.I32_wrap_i64(k) != 1 {
		goto bi
	}
	if az == 143 {
		goto w
	}
bi:
	if base.I32_wrap_i64(k) != 1 {
		goto y
	}
	if az != 5 {
		goto y
	}
	goto x
be:
	u = base.I32_trunc_sat_f64_u(pJ)
	goto bf
a5:
	w = base.I32_trunc_sat_f64_u(pL)
	goto a6
J:
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iV
	Fn9162(m, b+6096, b+1952, 245536, 3265512)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto a8
a9:
	y = base.I32_trunc_sat_f64_u(pO)
	goto ba
K:
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i4
	Fn9162(m, b+6096, b+1904, 264544, 3265656)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	bD = b + 6096
	a0 = i5
	goto bc
L:
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = jc
	bE = 0
	pQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jd == 7 {
		goto bj
	}
	A = bE
bk:
	if A == 0 {
		B = bE
		goto bl
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = fP
bl:
	if B == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[127])))
	if int32(uint32(aD)>>16) != B {
		goto M
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bF = c + fQ
	bG = aD & 65535
	bH = bG << 3
	je = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = je
	pR = *(*float64)(unsafe.Add(a, uint32(bF+bH+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pR
bm:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a2
	jh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jk
	Fn9870(m, b+3952, b+1808, b+1792, b+1776)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jm
	Fn4417(m, b+6096, b+1760)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(di+-1) {
		goto bn
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	e0 = float64(0)
	if base.F64_gt(eZ, e0)|base.F64_lt(eZ, e0) == 1 {
		goto N
	}
	goto d
bd:
	if dh == 0 {
		goto i
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ja
	fO = Fn10003(m, b+1840)
	a = m.M
	if fO == 0 {
		goto i
	}
	goto L
bj:
	A = base.I32_trunc_sat_f64_u(pQ)
	goto bk
M:
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = jg
	Fn9162(m, b+6096, b+1824, 289304, 3265728)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto bm
N:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jq
	Fn4417(m, b+6096, b+1728)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(dj+-1) {
		goto aQ
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	e2 = float64(0)
	if base.F64_gt(e1, e2)|base.F64_lt(e1, e2) == 1 {
		goto d
	}
	goto m
bn:
	if di == 0 {
		goto d
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jo
	fU = Fn10003(m, b+1744)
	a = m.M
	if fU == 0 {
		goto d
	}
	goto N
aW:
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = jQ
	bQ = 0
	pX = *(*float64)(unsafe.Add(a, uint32(l2)))
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jR == 7 {
		goto bo
	}
	G = bQ
bp:
	if G == 0 {
		H = bQ
		goto bq
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = f7
bq:
	if H == 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+3266304+H<<2&28)))
	if int32(uint32(aG)>>16) != H {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bR = c + f8
	bS = aG & 65535
	bT = bS << 3
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(bR+bS+bT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = jS
	pY = *(*float64)(unsafe.Add(a, uint32(bR+bT+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pY
br:
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = du
	bU = 0
	pZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jV == 7 {
		goto bs
	}
	I = bU
bt:
	if I == 0 {
		J = bU
		goto bu
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = ga
bu:
	if J == 0 {
		goto P
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+3266376+J<<2&28)))
	if int32(uint32(aH)>>16) != J {
		goto P
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bV = c + gb
	bW = aH & 65535
	bX = bW << 3
	jW = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = jW
	p0 = *(*float64)(unsafe.Add(a, uint32(bV+bX+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = p0
bv:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dw
	Fn10157(m, b+3856, b+2080, 3152, 3266448)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dy
	dz = 4681907428046929920
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dz
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dy
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = j1
	Fn9876(m, b+3840, b+2064, b+2048, b+2032, b+2016)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	K = Fn10049(m, r, 72)
	a = m.M
	L = c + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j6
	Fn10109(m, K, bY, b+2000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(K)
	dA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dA
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j9
	Fn9301(m, b+6096, b+1984, b+1968)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto c
aX:
	C = base.I32_trunc_sat_f64_u(pT)
	goto aY
H:
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jy
	Fn9162(m, b+6096, b+2272, 244232, 3266088)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto a0
a1:
	E = base.I32_trunc_sat_f64_u(pV)
	goto a2
I:
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jC
	Fn9162(m, b+6096, b+2256, 245536, 3266160)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto a4
bo:
	G = base.I32_trunc_sat_f64_u(pX)
	goto bp
O:
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jU
	Fn9162(m, b+6096, b+2112, 244232, 3266304)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto br
bs:
	I = base.I32_trunc_sat_f64_u(pZ)
	goto bt
P:
	jX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jY
	Fn9162(m, b+6096, b+2096, 245536, 3266376)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto bv
aR:
	N = base.I32_trunc_sat_f64_u(p1)
	goto aS
E:
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kj
	Fn9162(m, b+6096, b+2976, 289144, 3266592)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	b3 = b + 6096
	dD = kk
	goto aU
F:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = kx
	p4 = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	gr = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(p4))+12))
	if gr == 0 {
		goto bw
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dL
	Fn10157(m, b+6096, b+2832, 111680, 3266736)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dN
	ky = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kz
	b6 = 0
	p5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kA == 7 {
		goto bx
	}
	P = b6
by:
	if P == 0 {
		Q = b6
		goto bz
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = gt
bz:
	if Q == 0 {
		goto Q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+3266808+Q<<2&28)))
	if int32(uint32(aJ)>>16) != Q {
		goto Q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	b7 = c + gu
	b8 = aJ & 65535
	b9 = b8 << 3
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(b7+b8+b9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = kB
	p6 = *(*float64)(unsafe.Add(a, uint32(b7+b9+aJ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = p6
bA:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a3
	kE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kH
	Fn9870(m, b+6096, b+2800, b+2784, b+2768)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dQ
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dP
	Fn9870(m, b+6096, b+2752, b+2736, b+2720)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto c
aV:
	if dK == 0 {
		goto l
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kv
	gq = Fn10003(m, b+2848)
	a = m.M
	if gq == 0 {
		goto l
	}
	goto F
bw:
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = kN
	ca = 0
	p7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kO == 7 {
		goto bB
	}
	R = ca
bC:
	if R == 0 {
		S = ca
		goto bD
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = gy
bD:
	if S == 0 {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+3266880+S<<2&28)))
	if int32(uint32(aK)>>16) != S {
		goto R
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	cb = c + gz
	cc = aK & 65535
	cd = cc << 3
	kP = int64(*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = kP
	p8 = *(*float64)(unsafe.Add(a, uint32(cb+cd+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = p8
bE:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a5
	kS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kV
	Fn9870(m, b+6096, b+2688, b+2672, b+2656)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kX
	T = Fn10049(m, r, 72)
	a = m.M
	U = c + T
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T + 16
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kZ
	Fn10109(m, T, ce, b+2640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(T)
	dR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dR
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = k2
	Fn9301(m, b+6096, b+2624, b+2608)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto c
bx:
	P = base.I32_trunc_sat_f64_u(p5)
	goto by
Q:
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kD
	Fn9162(m, b+6096, b+2816, 289224, 3266808)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto bA
bB:
	R = base.I32_trunc_sat_f64_u(p7)
	goto bC
R:
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kR
	Fn9162(m, b+6096, b+2704, 289224, 3266880)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto bE
aM:
	V = base.I32_trunc_sat_f64_u(qa)
	goto aN
C:
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = la
	Fn9162(m, b+6096, b+1696, 245448, 3267528)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto aP
aG:
	lJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = lK
	cr = 0
	qh = *(*float64)(unsafe.Add(a, uint32(l2)))
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lL == 7 {
		goto bF
	}
	Z = cr
bG:
	if Z == 0 {
		aa = cr
		goto bH
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = gS
bH:
	if aa == 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+3267168+aa<<2&28)))
	if int32(uint32(aN)>>16) != aa {
		goto S
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	cs = c + gT
	ct = aN & 65535
	cu = ct << 3
	lM = int64(*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = lM
	qi = *(*float64)(unsafe.Add(a, uint32(cs+cu+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qi
bI:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d3
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d4
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = lQ
	d5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = d5
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(cv)
	cw = c + cv
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+320)))
	qj = *(*float64)(unsafe.Add(a, uint32(cw)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d6
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = lR
	Fn10157(m, b+6096, b+2416, 246024, 3267240)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = d8
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lV = *(*int64)(unsafe.Add(a, uint32(l2)))
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d7
	Fn9876(m, b+6096, b+2400, b+2384, b+2368, b+2352)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = lZ
	ab = Fn10049(m, r, 72)
	a = m.M
	ac = c + ab
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab + 16
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = l5
	Fn10109(m, ab, cx, b+2336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(ab)
	d9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d9
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = l8
	Fn9301(m, b+6096, b+2320, b+2304)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto c
aH:
	X = base.I32_trunc_sat_f64_u(qe)
	goto aI
B:
	lq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = lr
	Fn9162(m, b+6096, b+2576, 289160, 3267024)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto aK
bF:
	Z = base.I32_trunc_sat_f64_u(qh)
	goto bG
S:
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lO
	Fn9162(m, b+6096, b+2432, 289160, 3267168)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto bI
j:
	md = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = me
	Fn4417(m, b+6096, b+1568)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(eb+-1) {
		goto bJ
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	e8 = float64(0)
	if base.F64_gt(e7, e8)|base.F64_lt(e7, e8) != 1 {
		goto f
	}
bK:
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = mi
	cy = 0
	qk = *(*float64)(unsafe.Add(a, uint32(l2)))
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mj == 7 {
		goto bL
	}
	ad = cy
bM:
	if ad == 0 {
		ae = cy
		goto bN
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad)+6)))
	ae = g2
bN:
	if ae == 0 {
		goto T
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[128])))
	if int32(uint32(aO)>>16) != ae {
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c+ad)+12))
	cz = c + g3
	cA = aO & 65535
	cB = cA << 3
	mk = int64(*(*uint8)(unsafe.Add(a, uint32(cz+cA+cB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = mk
	ql = *(*float64)(unsafe.Add(a, uint32(cz+cB+aO&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ql
bO:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 37
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(cC)
	cD = c + cC
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(cD)+1008)))
	qm = *(*float64)(unsafe.Add(a, uint32(cD)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ee
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mn
	Fn10157(m, b+6096, b+1520, 288656, 3267744)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ef
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mp
	Fn10157(m, b+6096, b+1504, 368, 3268608)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = mr
	g7 = *(*int32)(unsafe.Add(a, _consts[129]))
	g8 = Fn10113(m, g7+1891, l1)
	a = m.M
	eh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eh
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(g8)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = f
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = mu
	Fn4418(m, b+6096, b+1488, g9, b+1472, b+1456, b+1440)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = mw
	Fn9120(m, b+6096, 2)
	a = m.M
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = my
	qn = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	af = c + base.I32_trunc_sat_f64_u(qn)
	qo = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	*(*float64)(unsafe.Add(a, uint32(af)+24)) = qo
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(mz)
	hb = 1
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(hb)
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	if cE != 0 {
		goto bP
	}
	hc = Fn10115(m, 289392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(hc)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ei
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mC
	Fn9394(m, b+6096, b+1424, 2218704, b+1408)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
bQ:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mG = *(*int64)(unsafe.Add(a, uint32(l2)))
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mG
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = mF
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = mM
	Fn9933(m, b+6096, b+1392, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto b
aE:
	if ea == 0 {
		goto j
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mc
	gZ = Fn10003(m, b+1584)
	a = m.M
	if gZ != 0 {
		goto f
	}
	goto j
bJ:
	if eb == 0 {
		goto f
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = mg
	g1 = Fn10003(m, b+1552)
	a = m.M
	if g1 == 0 {
		goto f
	}
	goto bK
bL:
	ad = base.I32_trunc_sat_f64_u(qk)
	goto bM
T:
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mm
	Fn9162(m, b+6096, b+1536, 245448, 3267672)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bO
bP:
	*(*uint16)(unsafe.Add(a, uint32(af)+6)) = uint16(cE)
	goto bQ
k:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = mS
	Fn4417(m, b+6096, b+1280)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(ek+-1) {
		goto bR
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	fc = float64(0)
	if base.F64_gt(fb, fc)|base.F64_lt(fb, fc) != 1 {
		goto n
	}
	goto b
aF:
	if ej == 0 {
		goto k
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = mQ
	hg = Fn10003(m, b+1296)
	a = m.M
	if hg != 0 {
		goto b
	}
	goto k
n:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = j
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mW
	Fn10157(m, b+6096, b+1248, 368, 3268680)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mY
	hk = *(*int32)(unsafe.Add(a, _consts[129]))
	hl = Fn10113(m, hk+1891, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(hl)
	el = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = el
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = g
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = el
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = m1
	Fn4418(m, b+3936, b+1232, hm, b+1216, b+1200, b+1184)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = m3
	Fn10157(m, b+3920, b+1168, 368, 3268752)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = h
	hp = *(*int32)(unsafe.Add(a, uint32(e)))
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = m7
	Fn4418(m, b+3440, b+1152, hp, b+1136, b+1120, b+1104)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	em = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	en = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if en != 1 {
		goto bS
	}
	if em != 1 {
		goto e
	}
	if base.F64_ne(fd, fe) != 0 {
		goto e
	}
	goto b
bR:
	if ek == 0 {
		goto n
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mU
	hi = Fn10003(m, b+1264)
	a = m.M
	if hi != 0 {
		goto b
	}
	goto n
e:
	ng = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = nh
	cG = 0
	qp = *(*float64)(unsafe.Add(a, uint32(l2)))
	ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ni == 7 {
		goto bT
	}
	ag = cG
bU:
	if ag == 0 {
		ah = cG
		goto bV
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = ht
bV:
	if ah == 0 {
		goto U
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[131])))
	if int32(uint32(aQ)>>16) != ah {
		goto U
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	cH = c + hu
	cI = aQ & 65535
	cJ = cI << 3
	nj = int64(*(*uint8)(unsafe.Add(a, uint32(cH+cI+cJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = nj
	qq = *(*float64)(unsafe.Add(a, uint32(cH+cJ+aQ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qq
bW:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ep
	eq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = eq
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = eq
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(cK)
	cL = c + cK
	er = int64(*(*uint8)(unsafe.Add(a, uint32(cL)+1008)))
	qr = *(*float64)(unsafe.Add(a, uint32(cL)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = er
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nm
	Fn10157(m, b+6096, b+1008, 288656, 3268896)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = es
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = no
	Fn10157(m, b+6096, b+992, 368, 3268968)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ev
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = i
	hy = *(*int32)(unsafe.Add(a, uint32(e)))
	np = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eu
	Fn4418(m, b+6096, b+976, hy, b+960, b+944, b+928)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ns
	Fn9120(m, b+3696, 2)
	a = m.M
	qs = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	ai = c + base.I32_trunc_sat_f64_u(qs)
	qt = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = qt
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(nt)
	hA = 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(hA)
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if cM != 0 {
		goto bX
	}
	hB = Fn10115(m, 289416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(hB)
	ew = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ew
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = nw
	Fn9394(m, b+6096, b+912, 2218776, b+896)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
bY:
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	nA = *(*int64)(unsafe.Add(a, uint32(l2)))
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = nz
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nG
	Fn9933(m, b+6096, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto b
bS:
	cF = base.I32_wrap_i64(em)
	aP = base.I32_wrap_i64(en)
	if aP&-129 != 67 {
		goto bZ
	}
	if cF&-129 == 67 {
		goto b0
	}
bZ:
	if aP != cF {
		goto e
	}
	if aP != 4 {
		goto b1
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = nb
	hr = Fn10146(m, b+1088, b+1072)
	a = m.M
	if hr != 0 {
		goto e
	}
	goto b
b0:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nf
	hs = Fn10130(m, b+1056, b+1040)
	a = m.M
	if hs != 0 {
		goto b
	}
	goto e
b1:
	if base.I32_trunc_sat_f64_u(fd) != base.I32_trunc_sat_f64_u(fe) {
		goto e
	}
	goto b
bT:
	ag = base.I32_trunc_sat_f64_u(qp)
	goto bU
U:
	nk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nl
	Fn9162(m, b+6096, b+1024, 245448, 3268824)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bW
bX:
	*(*uint16)(unsafe.Add(a, uint32(ai)+6)) = uint16(cM)
	goto bY
az:
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = n2
	cR = 0
	qx = *(*float64)(unsafe.Add(a, uint32(l2)))
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n3 == 7 {
		goto b2
	}
	al = cR
b3:
	if al == 0 {
		am = cR
		goto b4
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(c+al)+6)))
	am = hL
b4:
	if am == 0 {
		goto V
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+3265944+am<<2&28)))
	if int32(uint32(aS)>>16) != am {
		goto V
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c+al)+12))
	cS = c + hM
	cT = aS & 65535
	cU = cT << 3
	n4 = int64(*(*uint8)(unsafe.Add(a, uint32(cS+cT+cU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = n4
	qy = *(*float64)(unsafe.Add(a, uint32(cS+cU+aS&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qy
b5:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oa
	Fn9870(m, b+3872, b+80, b+64, b+48)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	an = Fn10049(m, r, 72)
	a = m.M
	ao = c + an
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	cV = 16
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an + cV
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oc
	Fn10109(m, an, cW, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(an)
	ez = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ez
	od = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b))) = of
	Fn9301(m, b+6096, b+cV, b)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto c
aA:
	aj = base.I32_trunc_sat_f64_u(qv)
	goto aB
A:
	nP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nQ
	Fn9162(m, b+6096, b+208, 289336, 3265872)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto aD
b2:
	al = base.I32_trunc_sat_f64_u(qx)
	goto b3
V:
	n5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n6
	Fn9162(m, b+6096, b+96, 289336, 3265944)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto b5
av:
	ap = base.I32_trunc_sat_f64_u(qz)
	goto aw
z:
	oi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = oj
	Fn9162(m, b+6096, b+3072, 227976, 3267312)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto ay
W:
	m.G0 = b + 6112
	return
o:
	c5 = 0
	qD = *(*float64)(unsafe.Add(a, uint32(l2)))
	pc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pc == 7 {
		goto b6
	}
	at = c5
b7:
	if at == 0 {
		au = c5
		goto b8
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(c+at)+6)))
	au = ic
b8:
	if au == 0 {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+au<<2&28)+uint32(_consts[133])))
	if int32(uint32(aV)>>16) != au {
		goto X
	}
	id = *(*int32)(unsafe.Add(a, uint32(c+at)+12))
	c6 = c + id
	c7 = aV & 65535
	c8 = c7 << 3
	pd = int64(*(*uint8)(unsafe.Add(a, uint32(c6+c7+c8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = pd
	qE = *(*float64)(unsafe.Add(a, uint32(c6+c8+aV&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qE
Y:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bd
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eM
	eN = 4681761193000435712
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	pg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eM
	pi = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pj
	Fn9876(m, b+6096, b+288, b+272, b+256, b+240)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pl
	goto W
an:
	Fn10017(m, 42, 96824)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 96824)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4040)))
	if eD == 0 {
		goto b9
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ot
	Fn9166(m, b+6096, b+768, 166336, b+752, 3269040, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = oz
	Fn9166(m, b+6096, b+736, 166360, b+720, 3269112, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oB
	eF = eD
	goto am
ak:
	if eC == 0 {
		goto t
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = op
	hV = Fn10003(m, b+784)
	a = m.M
	if hV == 0 {
		goto t
	}
	goto s
b9:
	Fn10017(m, 42, 96824)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oZ
	Fn4417(m, b+6096, b+416)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if 1 < uint64(eJ+-1) {
		goto ca
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	fk = float64(0)
	if base.F64_gt(fj, fk)|base.F64_lt(fj, fk) == 1 {
		goto Z
	}
	goto o
ao:
	if eI == 0 {
		goto h
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = oX
	h3 = Fn10003(m, b+576)
	a = m.M
	if h3 != 0 {
		goto ap
	}
	goto h
Z:
	c1 = 0
	qB = *(*float64)(unsafe.Add(a, uint32(l2)))
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o2 == 7 {
		goto cb
	}
	ar = c1
cc:
	if ar == 0 {
		as = c1
		goto cd
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ar)+6)))
	as = h6
cd:
	if as == 0 {
		goto aa
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+as<<2&28)+uint32(_consts[134])))
	if int32(uint32(aU)>>16) != as {
		goto aa
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c+ar)+12))
	c2 = c + h7
	c3 = aU & 65535
	c4 = c3 << 3
	o3 = int64(*(*uint8)(unsafe.Add(a, uint32(c2+c3+c4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = o3
	qC = *(*float64)(unsafe.Add(a, uint32(c2+c4+aU&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qC
ce:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bb
	eK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eK
	eL = 4681768339826016256
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eK
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o9
	Fn9876(m, b+6096, b+368, b+352, b+336, b+320)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pb
	goto W
ca:
	if eJ == 0 {
		goto o
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o1
	h5 = Fn10003(m, b+400)
	a = m.M
	if h5 == 0 {
		goto o
	}
	goto Z
cb:
	ar = base.I32_trunc_sat_f64_u(qB)
	goto cc
aa:
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o5
	Fn9162(m, b+6096, b+384, 245008, 3269688)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto ce
b6:
	at = base.I32_trunc_sat_f64_u(qD)
	goto b7
X:
	pe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = pf
	Fn9162(m, b+6096, b+304, 245008, 3269760)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto Y
	goto Y
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var dE, b, dF, dG, dH, e, dI, aZ, dJ, a0, a1, a2, d, dK, dL, dM int32
	var dN, dO, dP, a3, K, L, g, a4, dQ, dR, dS, N, dT, dU, dV, a5 int32
	var dW, dX, dY, dZ, d0, d1, d2, a6, a7, d3, d4, d5, a8, a9, d6, d7 int32
	var d8, d9, ea, ba, O, h, bb, eb, ec, ed, P, ee, ef, eg, bc, bd int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, v int32
	var w, be, ew, ex, ey, ez, s, t, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, bf, j, bg int32
	var fr, fs, ft, x, y, bh, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var bi, k, bj, fU, fV, fW, fX, fY, u, i, fZ, bk, Q, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, bl, q, bm int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var bn, r, bo, gx, gy, gz, z, A, bp, bq, gA int32
	var c, br, gB, gC, gD, bs, gE, R, S, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, bt, bu, gR, bv, gS, gT, bw, bx, l, gU, gV int64
	var n, by, bz, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, bA, bB int64
	var B, g7, g8, g9, ha, T, hb, hc, hd, he, bC, hf, hg, hh, hi, bD int64
	var bE, hj, hk, bF, bG, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, C int64
	var bH, hv, hw, hx, hy, hz, bI, bJ, hA, hB, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, D, bK, hK, hL, hM, hN, hO, hP, hQ, hR, hS, U, bL, bM int64
	var bN, hT, hU, bO, bP, o, hV, hW, hX, hY, p, bQ, bR, hZ, h0, h1 int64
	var h2, h3, h4, h5, V, h6, h7, h8, h9, ia, bS, ib, W, X, Y, Z int64
	var ic, id, ie, ig, bT, bU, ih, ii, ij, ik, il, im, in, io, bV, bW int64
	var ip, iq, ir, is, it, iu, iv, iw, bX, bY, bZ, b0, b1, b2, ix, iy int64
	var iz, iA, iB, iC, iD, iE, b3, iF, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, b4, b5, iQ, b6, iR, iS, iT, aa, ab, iU, iV, b7, b8, b9 int64
	var ca, cb, iW, ac, ad, ae, af, iX, iY, iZ, i0, cc, i1, i2, ag, i3 int64
	var cd, ce, i4, i5, i6, i7, i8, i9, ja, jb, cf, jc, ah, ai, aj, ak int64
	var jd, je, jf, jg, jh, ji, cg, jj, al, am, an, ao, jk, jl, jm, jn int64
	var ch, jo, jp, ap, jq, ci, cj, jr, js, jt, ju, jv, jw, jx, jy, ck int64
	var jz, aq, ar, as, at, jA, jB, jC, jD, jE, jF, jG, jH, cl, cm, jI int64
	var jJ, cn, jK, jL, au, jM, co, cp, jN, jO, jP, jQ, jR, jS, jT, jU int64
	var cq, jV, av, aw, ax, ay, jW, jX, jY, jZ, az, j0, cr, cs, j1, j2 int64
	var j3, j4, j5, j6, j7, j8, ct, j9, aA, aB, aC, aD, ka, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, cu, cv, km, kn, cw, ko, aE, aF int64
	var aG, aH, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, cx, kA, kB int64
	var kC, E, kD, kE, kF, kG, kH, kI, kJ, kK, cy, kL, kM, kN, kO, kP int64
	var kQ, kR, cz, cA, kS, kT, cB, kU, kV, aI, kW, cC, cD, kX, kY, kZ int64
	var k0, k1, k2, k3, k4, cE, k5, aJ, aK, aL, aM, k6, k7, k8, k9, aN int64
	var la, cF, cG, lb, lc, ld, le, lf, lg, lh, li, cH, lj, aO, aP, aQ int64
	var aR, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, cI, cJ, lw int64
	var lx, cK, ly, aS, aT, aU, aV, lz, lA, lB, lC, lD, lE, lF, cL, lG int64
	var lH, lI, F, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, cM int64
	var cN, lV, cO, lW, G, H, lX, lY, aW, lZ, cP, l8, l9, ma, mb, mc int64
	var md, me, mf, mg, mh, cQ, cR, mi, mj, aX, mk, cS, cT, ml, mm, mn int64
	var mo, mp, mq, mr, ms, cU, mt, cV, cW, cX, cY, mu, mv, mw, mx, my int64
	var mz, cZ, mA, c0, c1, c2, c3, mB, mC, mD, mE, mF, mG, c4, mH, mI int64
	var mJ, I, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, aY, mW int64
	var c5, c6, mX, mY, mZ, m0, m1, m2, m3, m4, c7, m5, c8, c9, da, db int64
	var m6, m7, m8, m9, na, nb, dc, nc, dd, de, df, dg, nd, ne, nf, ng int64
	var nh, ni, nj, nk, dh, nl, nm, nn, J, no, np, nq, nr, ns, nt, di int64
	var nu, nv, nw, nx, ny int64
	var f, nz, nA, nB, nC, dj, dk, nD, dl, dm, dn, nE, do, dp, nF, nG float64
	var dq, dr, nH, ds, dt, nI, nJ, nK, du, dv, nL, nM, dw, dx, nN, dy float64
	var dz, nO, nP, nQ, nR, nS, nT, nU, dA, dB, nV, nW, nX, nY, nZ, n0 float64
	var n1, dC, dD, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc float64
	dE = m.G0
	b = dE - 6976
	m.G0 = b
	if 33030144 <= uint32(b+4928) {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dF-(b+4928)) < 131073 {
		goto t
	}
	Fn8678(m, b+4928)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = c
	dH = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if dH != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
C:
	f = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	dI = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if dI != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = f
	aZ = e + l1
	br = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+96)))
	nz = *(*float64)(unsafe.Add(a, uint32(aZ)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = br
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = gB
	Fn10157(m, b+4880, b+3712, 474344, 4305120)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = gD
D:
	a0 = 0
	a1 = Fn10106(m, a0, 2)
	a = m.M
	a2 = e + a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = f
	d = e + l1
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nA = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = nA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bs
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 72
	Fn10157(m, b+4352, b+3696, 128816, 4305192)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = R
	Fn10157(m, b+4816, b+3680, 183536, 4305264)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = gI
	Fn10157(m, b+4784, b+3664, 368, 4305336)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = gO
	Fn9870(m, b+4848, b+3648, b+3632, b+3616)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gQ
	Fn10157(m, b+4912, b+3600, 471728, 4305408)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = bu
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = gR
	bv = bu & 4294967295
	if bv == 72 {
		goto E
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = gT
	Fn9115(m, b+4352, b+3584)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bw
	Fn10116(m, b+3568)
	a = m.M
E:
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	a3 = base.I32_trunc_sat_f64_u(nB)
	K = e + a3
	L = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	g = 0
b:
	if bv != 72 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 <= g {
		goto f
	}
	if uint32(a4) <= uint32(g) {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dQ) <= uint32(g) {
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+dR+g<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = l
h:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cN
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lV
	if base.I32_wrap_i64(cN) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_convert_i32_u(a3)
	cO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lW
	Fn9424(m, b+4800, b+832, g)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
H:
	u = b + 4800
	i = g + 1
i:
	G = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	H = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = G
	lX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lY
	Fn10157(m, b+4352, b+816, 368, 4305480)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aW
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lZ
	dC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	dD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if cP != 1 {
		goto I
	}
	if aW != 1 {
		goto c
	}
	if base.F64_eq(dC, dD) != 0 {
		g = i
		goto b
	}
c:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mh
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	f2 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(n2))+12))
	if f2 == 0 {
		goto J
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cQ
	Fn10157(m, b+4736, b+736, 111680, 4305552)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = mj
	f4 = *(*int32)(unsafe.Add(a, _consts[141]))
	if f4 != 0 {
		goto K
	}
	f5 = Fn10115(m, 475752)
	a = m.M
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.F64_convert_i32_u(f5)
	f6 = Fn10115(m, 475776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = base.F64_convert_i32_u(f6)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aX
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mk
	Fn9552(m, b+4352, b+720)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cS = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mo
	Fn9136(m, b+4352, b+704, b+688, b+672, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mq
	Fn9552(m, b+4352, b+656)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[141])) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[142])) = ms
K:
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	n3 = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cU
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mt
	Fn10157(m, b+4672, b+640, 125840, 4305624)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cV
	Fn10157(m, b+4640, b+624, 220888, 4305696)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cX
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mv
	mw = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mw
	mx = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mx
	Fn9870(m, b+4608, b+608, b+592, b+576)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = f
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = mz
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	n4 = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cZ
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mA
	Fn10157(m, b+4544, b+560, 128816, 4305768)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c0
	Fn10157(m, b+4512, b+544, 216848, 4305840)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c2
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mE
	Fn9870(m, b+4480, b+528, b+512, b+496)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bl = 2
	Fn9120(m, b+4464, bl)
	a = m.M
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	q = e + base.I32_trunc_sat_f64_u(n5)
	n6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = n6
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(mF)
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = n7
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(mG)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	if bm != 0 {
		goto L
	}
	gg = Fn10115(m, 475824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = base.F64_convert_i32_u(gg)
	c4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c4
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mJ
	Fn9394(m, b+4352, b+480, 2291784, b+464)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
M:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = I
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mN
	Fn9870(m, b+4448, b+448, b+432, b+416)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mT
	Fn9870(m, b+4352, b+400, b+384, b+368)
	a = m.M
	gj = m.ExcPending
	if gj == 0 {
		mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = mU
		mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mV
		g = i
		goto b
	}
a:
	return
g:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = cM
	goto h
f:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if gY != 0 {
		goto N
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if base.I32_trunc_sat_f64_u(nD) == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g0
	Fn9116(m, b+4352, b+3520)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
O:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g6
	Fn10157(m, b+4352, b+3504, 446648, 4306200)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bB
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = B
	g7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = B
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bA
	Fn9876(m, b+4352, b+3488, b+3472, b+3456, b+3440)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	if T == 0 {
		goto u
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if T != 7 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto u
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = dl
Q:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = he
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bC+-1) {
		goto R
	}
	dm = *(*float64)(unsafe.Add(a, uint32(l6)))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) == 1 {
		goto v
	}
d:
	hR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hS
	Fn10157(m, b+4352, b+3072, 473568, 4308648)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = U
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = bL
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = bL
	bN = U & 4294967295
	if bN == 72 {
		goto S
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hU
	Fn9115(m, b+4352, b+3056)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bO
	Fn10116(m, b+3040)
	a = m.M
S:
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	ba = base.I32_trunc_sat_f64_u(nF)
	O = e + ba
	h = 0
w:
	if bN != 72 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if bb <= h {
		goto j
	}
	if uint32(bb) <= uint32(h) {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(eb) <= uint32(h) {
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+ec+h<<3)))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = o
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = b5
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iQ
	if base.I32_wrap_i64(b5) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(ba)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = b6
	iR = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iR
	Fn9424(m, b+4352, b+2592, h)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iT
V:
	s = b + 4800
	t = h + 1
m:
	aa = *(*int64)(unsafe.Add(a, uint32(s)))
	ab = *(*int64)(unsafe.Add(a, uint32(s)+8))
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ab
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	eA = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(nJ))+12))
	if eA == 0 {
		goto W
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b7
	Fn10157(m, b+4352, b+2576, 111680, 4308720)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b9
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nK = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cb
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iW
	Fn10157(m, b+4352, b+2560, 128816, 4308792)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ac
	Fn10157(m, b+4352, b+2544, 104176, 4308864)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ae
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = i0
	Fn9870(m, b+3984, b+2528, b+2512, b+2496)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if 1 < uint64(cc+-1) {
		goto X
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) != 1 {
		goto n
	}
Y:
	kQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kR
	Fn10157(m, b+4352, b+2464, 471856, 4309080)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cz
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kT
	Fn9886(m, b+3952, b+2448, b+2432)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(cB+-1) {
		goto Z
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) == 1 {
		goto x
	}
y:
	fH = *(*int32)(unsafe.Add(a, _consts[144]))
	if fH != 0 {
		goto aa
	}
	fI = Fn10115(m, 476432)
	a = m.M
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(fI)
	fJ = Fn10115(m, 476456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(fJ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aN
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = la
	Fn9552(m, b+4352, b+2240)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cF = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cG
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = le
	Fn9136(m, b+4352, b+2224, b+2208, b+2192, 0)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = lg
	Fn9552(m, b+4352, b+2176)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[144])) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[145])) = li
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nW = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cH
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lj
	Fn10157(m, b+4352, b+2160, 125840, 4309296)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aO
	Fn10157(m, b+4352, b+2144, 220888, 4309368)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aQ
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ll
	lm = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lm
	ln = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ln
	Fn9870(m, b+4352, b+2128, b+2112, b+2096)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = lp
ab:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = lr
ac:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lv
	Fn10157(m, b+4352, b+1920, 225600, 4309440)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cI
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nX = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cK
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ly
	Fn10157(m, b+4352, b+1904, 128816, 4309512)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aS
	Fn10157(m, b+4352, b+1888, 216848, 4309584)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aU
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lC
	Fn9870(m, b+4352, b+1872, b+1856, b+1840)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	nY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	bi = 3
	Fn9120(m, b+4400, bi)
	a = m.M
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	k = e + base.I32_trunc_sat_f64_u(nZ)
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = n0
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(lE)
	n1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = n1
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(lF)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(lD)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = nY
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	if bj != 0 {
		goto ad
	}
	fU = Fn10115(m, 476512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(fU)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cL
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lI
	Fn9394(m, b+4352, b+1824, 2292072, b+1808)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
ae:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = F
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lM
	Fn9870(m, b+4384, b+1792, b+1776, b+1760)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lS
	Fn9870(m, b+4352, b+1744, b+1728, b+1712)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lU
	h = t
	goto w
F:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = gV
	Fn9207(m, b+4752, b+3552)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	nC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	N = e + base.I32_trunc_sat_f64_u(nC)
	dT = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(dT) < 3 {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dU) <= 2 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+dV)+16))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = n
p:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if 1 < uint64(bz+-1) {
		goto ag
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) != 1 {
		u = b + 4752
		i = g
		goto i
	}
	goto f
G:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
o:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = by
	goto p
af:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
ag:
	a5 = b + 4752
	if bz == 0 {
		u = a5
		i = g
		goto i
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gX
	dW = Fn10003(m, b+3536)
	a = m.M
	if dW == 0 {
		u = a5
		i = g
		goto i
	}
	goto f
u:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = hc
	goto Q
v:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = hi
	nE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(nE))+12))
	if d1 == 0 {
		goto ah
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bD
	Fn10157(m, b+4832, b+3408, 111680, 4306272)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hk
	a6 = 0
	a7 = Fn10106(m, a6, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+a7))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 72
	bF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = bF
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bG
	do = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = do
	hl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bG
	hp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = hq
	Fn6216(m, b+4160, l1, b+3392, b+3376, b+3360, b+3344)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hu
	Fn9212(m, b+4352, b+3328, b+3312)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = do
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = C
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bH
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = hz
	Fn9894(m, b+4896, b+3296, b+3280, b+3264, b+3248)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto d
R:
	if bC == 0 {
		goto d
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = hg
	d0 = Fn10003(m, b+3424)
	a = m.M
	if d0 == 0 {
		goto d
	}
	goto v
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = 4680794722279620608
	a8 = 0
	a9 = Fn10106(m, a8, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+a9))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = 72
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bI
	bJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bJ
	dp = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dp
	hA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bJ
	hE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hF
	Fn6216(m, b+4080, l1, b+3232, b+3216, b+3200, b+3184)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hJ
	Fn9212(m, b+4352, b+3168, b+3152)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = dp
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = D
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bK
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hO
	Fn9894(m, b+4352, b+3136, b+3120, b+3104, b+3088)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = hQ
	goto d
k:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = b4
	goto l
j:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	if h1 != 0 {
		goto ai
	}
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if base.I32_trunc_sat_f64_u(nH) == 0 {
		goto aj
	}
ai:
	Fn10117(m)
	a = m.M
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h3
	Fn9116(m, b+4352, b+2992)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
aj:
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = h5
	Fn10157(m, b+4352, b+2976, 473592, 4310520)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = V
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = h6
	if 1 < uint64(V+-1) {
		goto ak
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto z
	}
e:
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ex == 0 {
		goto al
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iN
	Fn10004(m, l0, b+2624, b+2608)
	a = m.M
am:
	m.G0 = b + 6976
	return
T:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hW
	Fn9207(m, b+4352, b+3024)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = hY
	nG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	P = e + base.I32_trunc_sat_f64_u(nG)
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ee) < 3 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(ef) <= 2 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+eg)+16))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = p
r:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	if 1 < uint64(bR+-1) {
		goto ao
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) != 1 {
		s = b + 4496
		t = h
		goto m
	}
	goto j
U:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
q:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = bQ
	goto r
an:
	if p&4398046511104 != 0 {
		bc = b + 4000
		*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto r
ao:
	bd = b + 4496
	if bR == 0 {
		s = bd
		t = h
		goto m
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h0
	eh = Fn10003(m, b+3008)
	a = m.M
	if eh == 0 {
		s = bd
		t = h
		goto m
	}
	goto j
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = f
	h9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ia
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nI = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bS
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ib
	Fn10157(m, b+4352, b+2944, 128816, 4311168)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = W
	Fn10157(m, b+4352, b+2928, 216848, 4311240)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Y
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ig
	Fn9870(m, b+4352, b+2912, b+2896, b+2880)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bU
	ih = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bT
	ij = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ik
	Fn6218(m, b+4368, l1, b+2864, b+2848, b+2832)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = im
	in = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = io
	Fn10157(m, b+4352, b+2816, 473592, 4311312)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bV
	Fn10157(m, b+4352, b+2800, 128032, 4311384)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = iq
	er = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if er == 0 {
		goto ap
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iu
	Fn9166(m, b+4352, b+2784, 128032, b+2768, 4311456, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iw
	et = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if et == 0 {
		goto aq
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = bY
	bZ = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b0
	Fn9303(m, b+4352, b+2752, b+2736, -378767545)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b1
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iA
	Fn9870(m, b+4352, b+2720, b+2704, b+2688)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = iC
	goto e
ak:
	if V == 0 {
		goto e
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = h8
	ek = Fn10003(m, b+2960)
	a = m.M
	if ek == 0 {
		goto e
	}
	goto z
aq:
	v = Fn10049(m, L, 72)
	a = m.M
	w = e + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	be = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iE
	Fn10109(m, v, be, b+2672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(v)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b3
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iH
	Fn9301(m, b+4352, b+2656, b+2640)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = iJ
	goto e
al:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iP
	goto am
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nM = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cg
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jj
	Fn10157(m, b+4352, b+1696, 128816, 4309656)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = al
	Fn10157(m, b+4352, b+1680, 104176, 4309728)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = an
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jn
	Fn9870(m, b+3872, b+1664, b+1648, b+1632)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if 1 < uint64(ch+-1) {
		goto ar
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) != 1 {
		goto s
	}
as:
	jG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jH
	Fn10157(m, b+4352, b+1600, 471856, 4309944)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cl
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jJ
	Fn9886(m, b+3840, b+1584, b+1568)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if 1 < uint64(cn+-1) {
		goto at
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) == 1 {
		goto A
	}
B:
	fe = *(*int32)(unsafe.Add(a, _consts[144]))
	if fe != 0 {
		goto au
	}
	ff = Fn10115(m, 476648)
	a = m.M
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = az
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(ff)
	fg = Fn10115(m, 476672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_u(fg)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = az
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = j0
	Fn9552(m, b+4352, b+1376)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cr = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cs
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j4
	Fn9136(m, b+4352, b+1360, b+1344, b+1328, 0)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j6
	Fn9552(m, b+4352, b+1312)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[144])) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[145])) = j8
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = f
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nP = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ct
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j9
	Fn10157(m, b+4352, b+1296, 125840, 4310160)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aA
	Fn10157(m, b+4352, b+1280, 220888, 4310232)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aC
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = kb
	kc = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kc
	kd = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kd
	Fn9870(m, b+4352, b+1264, b+1248, b+1232)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kf
av:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = kh
aw:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kl
	Fn10157(m, b+4352, b+1056, 225600, 4310304)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = f
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cu
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nQ = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cw
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ko
	Fn10157(m, b+4352, b+1040, 128816, 4310376)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aE
	Fn10157(m, b+4352, b+1024, 216848, 4310448)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aG
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ks
	Fn9870(m, b+4352, b+1008, b+992, b+976)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ku
	bf = 3
	Fn9120(m, b+4352, bf)
	a = m.M
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = kw
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	j = e + base.I32_trunc_sat_f64_u(nR)
	nS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = nS
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(kx)
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = nT
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(ky)
	nU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = nU
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(kz)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	if bg != 0 {
		goto ax
	}
	fr = Fn10115(m, 476696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(fr)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cx
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kC
	Fn9394(m, b+4352, b+960, 2292144, b+944)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
ay:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = E
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kG
	Fn9870(m, b+4352, b+928, b+912, b+896)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = kI
	x = Fn10049(m, L, 72)
	a = m.M
	y = e + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kK
	Fn10109(m, x, bh, b+880)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(x)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cy
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kN
	Fn9301(m, b+4352, b+864, b+848)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = kP
	h = t
	goto w
n:
	eG = *(*int32)(unsafe.Add(a, _consts[148]))
	if eG != 0 {
		goto az
	}
	eH = Fn10115(m, 476272)
	a = m.M
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_u(eH)
	eI = Fn10115(m, 476296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.F64_convert_i32_u(eI)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ag
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = i3
	Fn9552(m, b+4352, b+2080)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cd = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ce
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = i7
	Fn9136(m, b+4352, b+2064, b+2048, b+2032, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = i9
	Fn9552(m, b+4352, b+2016)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[148])) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[149])) = jb
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = f
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nL = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cf
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jc
	Fn10157(m, b+4352, b+2000, 125840, 4308936)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ah
	Fn10157(m, b+4352, b+1984, 220888, 4309008)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aj
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = je
	jf = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = jf
	jg = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = jg
	Fn9870(m, b+4352, b+1968, b+1952, b+1936)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ji
	goto ac
X:
	if cc == 0 {
		goto n
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i2
	eF = Fn10003(m, b+2480)
	a = m.M
	if eF != 0 {
		goto Y
	}
	goto n
s:
	eT = *(*int32)(unsafe.Add(a, _consts[148]))
	if eT != 0 {
		goto aA
	}
	eU = Fn10115(m, 476552)
	a = m.M
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(eU)
	eV = Fn10115(m, 476576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(eV)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ap
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jq
	Fn9552(m, b+4352, b+1216)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ci = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cj
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ju
	Fn9136(m, b+4352, b+1200, b+1184, b+1168, 0)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jw
	Fn9552(m, b+4352, b+1152)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[148])) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[149])) = jy
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = f
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nN = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = nN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ck
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jz
	Fn10157(m, b+4352, b+1136, 125840, 4309800)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aq
	Fn10157(m, b+4352, b+1120, 220888, 4309872)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jB
	jC = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jC
	jD = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jD
	Fn9870(m, b+4352, b+1104, b+1088, b+1072)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = jF
	goto aw
ar:
	if ch == 0 {
		goto s
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jp
	eS = Fn10003(m, b+1616)
	a = m.M
	if eS != 0 {
		goto as
	}
	goto s
A:
	e5 = *(*int32)(unsafe.Add(a, _consts[150]))
	if e5 != 0 {
		goto aB
	}
	e6 = Fn10115(m, 476600)
	a = m.M
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(e6)
	e7 = Fn10115(m, 476624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = base.F64_convert_i32_u(e7)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = au
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jM
	Fn9552(m, b+4352, b+1536)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	co = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cp
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jQ
	Fn9136(m, b+4352, b+1520, b+1504, b+1488, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jS
	Fn9552(m, b+4352, b+1472)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[150])) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[151])) = jU
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = f
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nO = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cq
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jV
	Fn10157(m, b+4352, b+1456, 125840, 4310016)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = av
	Fn10157(m, b+4352, b+1440, 220888, 4310088)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ax
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jX
	jY = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jY
	jZ = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jZ
	Fn9870(m, b+4624, b+1424, b+1408, b+1392)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto av
at:
	if cn == 0 {
		goto B
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jL
	e4 = Fn10003(m, b+1552)
	a = m.M
	if e4 == 0 {
		goto B
	}
	goto A
ax:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bg)
	goto ay
x:
	fy = *(*int32)(unsafe.Add(a, _consts[150]))
	if fy != 0 {
		goto aC
	}
	fz = Fn10115(m, 476352)
	a = m.M
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(fz)
	fA = Fn10115(m, 476376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aI
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kW
	Fn9552(m, b+4352, b+2400)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cC = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cD
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = k0
	Fn9136(m, b+4352, b+2384, b+2368, b+2352, 0)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = k2
	Fn9552(m, b+4352, b+2336)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[150])) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[151])) = k4
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	nV = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cE
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = k5
	Fn10157(m, b+4352, b+2320, 125840, 4309152)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aJ
	Fn10157(m, b+4352, b+2304, 220888, 4309224)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aL
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = k7
	k8 = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k8
	k9 = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = k9
	Fn9870(m, b+4576, b+2288, b+2272, b+2256)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto ab
Z:
	if cB == 0 {
		goto y
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = kV
	fx = Fn10003(m, b+2416)
	a = m.M
	if fx == 0 {
		goto y
	}
	goto x
ad:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bj)
	goto ae
I:
	bk = base.I32_wrap_i64(aW)
	Q = base.I32_wrap_i64(cP)
	if Q&-129 != 67 {
		goto aD
	}
	if bk&-129 == 67 {
		goto aE
	}
aD:
	if Q != bk {
		goto c
	}
	if Q != 4 {
		goto aF
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mb
	f0 = Fn10146(m, b+800, b+784)
	a = m.M
	if f0 == 0 {
		g = i
		goto b
	}
	goto c
aE:
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mf
	f1 = Fn10130(m, b+768, b+752)
	a = m.M
	if f1 != 0 {
		g = i
		goto b
	}
	goto c
aF:
	if base.I32_trunc_sat_f64_u(dC) == base.I32_trunc_sat_f64_u(dD) {
		g = i
		goto b
	}
	goto c
J:
	gk = *(*int32)(unsafe.Add(a, _consts[141]))
	if gk != 0 {
		goto aG
	}
	gl = Fn10115(m, 475856)
	a = m.M
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(gl)
	gm = Fn10115(m, 475880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(gm)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mW
	Fn9552(m, b+4352, b+352)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	c5 = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c5
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c6
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = m0
	Fn9136(m, b+4352, b+336, b+320, b+304, 0)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = m2
	Fn9552(m, b+4352, b+288)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, _consts[141])) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, _consts[142])) = m4
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	n8 = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c7
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = m5
	Fn10157(m, b+4720, b+272, 125840, 4305912)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c8
	Fn10157(m, b+4688, b+256, 220888, 4305984)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = m7
	m8 = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = m8
	m9 = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = m9
	Fn9870(m, b+4656, b+240, b+224, b+208)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = f
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = nb
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	n9 = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dc
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nc
	Fn10157(m, b+4592, b+192, 128816, 4306056)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dd
	Fn10157(m, b+4560, b+176, 216848, 4306128)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = df
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ng
	Fn9870(m, b+4528, b+160, b+144, b+128)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	bn = 2
	Fn9120(m, b+4352, bn)
	a = m.M
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ni
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	r = e + base.I32_trunc_sat_f64_u(oa)
	ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = ob
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(nj)
	oc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = oc
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(nk)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	if bo != 0 {
		goto aH
	}
	gx = Fn10115(m, 475904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.F64_convert_i32_u(gx)
	dh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nn
	Fn9394(m, b+4352, b+112, 2291856, b+96)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
aI:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = J
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = np
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nr
	Fn9870(m, b+4496, b+80, b+64, b+48)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	z = Fn10049(m, L, 72)
	a = m.M
	A = e + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	bp = 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + bp
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nt
	Fn10109(m, z, bq, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = base.F64_convert_i32_u(z)
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nw
	Fn9301(m, b+4352, b+bp, b)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ny
	g = i
	goto b
L:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bm)
	goto M
aH:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(bo)
	goto aI
}
func Fn8697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, l0, l1, l2)
	return a & 65535
}
