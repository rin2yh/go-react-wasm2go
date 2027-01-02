package p62

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p61"
	"unsafe"
)

func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, e4, b, bF, o, c, r, u, v, x, S, T, U, V, bG, e5 int32
	var e6, q, n, p, t, bH, W, e7, X, aK, e8, bI, bJ, bK, e9, fa int32
	var fb, bL, Y, fc, Z, aL, fd, bM, bN, bO, fe, ff, bP, w, fg, aa int32
	var fh, ab, aM, fi, bQ, bR, bS, fj, fk, fl, fm, fn, bT, ac, fo, ad int32
	var aN, fp, bU, bV, bW, fq, fr, bX, ae, fs, af, aO, ft, bY, bZ, b0 int32
	var fu, fv, b1, ag, fw, ah, aP, fx, b2, b3, b4, fy, fz, fA, fB, fC int32
	var fD, fE, b5, ai, fF, aj, aQ, fG, b6, b7, b8, fH, fI, fJ, b9, aR int32
	var ca, cb, y, fK, fL, fM, fN, fO, J, fP, fQ, cc, aS, cd, ce, ak int32
	var fR, fS, cf, cg, fT, fU, ch, aT, aU, P, ci, fV, fW, cj, fX, ck int32
	var fY, cl, cm, C, z, D, E, A, F, G, H, aV, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, cn, aW, co, cp, al, f8, f9, i, j, k, l int32
	var g, h, e, d, f, ga, gb, cq, am, gc, an, aX, gd, cr, cs, ct int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, cu, Q, gp, ao, aY, gq int32
	var cv, cw, cx, cy, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, cz, cA, ap, gE, aq, aZ, gF, cB, cC, cD, gG, gH, gI, gJ, gK int32
	var gL, gM, cE, gN, gO, cF, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, cG, ar, g1, as, a0, g2, cH, cI, cJ, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, cK, a1, cL, cM int32
	var a2, hk, hl, cN, at, hm, au, a3, hn, cO, cP, cQ, ho, hp, hq, hr int32
	var cR, R, hs, av, a4, ht, cS, cT, cU, cV, hu, cW, aw, hv, ax, a5 int32
	var hw, cX, cY, cZ, hx, hy, hz, ay, az, aA, aB, aC, aD, aE, I, aF int32
	var c0, aG, hA, aH, a6, hB, c1, c2, c3, hC, hD, hE, c4, c5, a7, c6 int32
	var c7, hF, a8, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var s, a9, c8, c9, hR, hS, hT, hU, da, db, hV, hW, dc, hX, hY, hZ int64
	var h0, h1, h2, dd, de, h3, h4, h5, h6, h7, h8, df, dg, dh, di, h9 int64
	var ia, dj, ib, ic, id, ie, ig, ih, ii, ij, dk, dl, ik, il, im, in int64
	var io, ip, iq, ir, ba, bb, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	var iC, iD, dm, dn, iE, iF, iG, iH, bc, iI, iJ, iK, do, iL, iM, iN int64
	var dp, dq, iO, iP, dr, iQ, iR, iS, iT, iU, iV, bd, iW, ds, dt, iX int64
	var iY, iZ, i0, i1, i2, du, dv, dw, dx, i3, i4, i5, i6, dy, dz, i7 int64
	var i8, dA, dB, dC, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int64
	var jl, jm, be, bf, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, dD, dE int64
	var jx, jy, jz, jA, dF, dG, dH, jB, jC, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, bg, jR, jS, jT, jU, jV, jW, jX, dI int64
	var dJ, jY, jZ, dK, j0, j1, j2, j3, dL, dM, j4, j5, bh, j6, j7, j8 int64
	var j9, ka, kb, kc, kd, ke, kf, dN, kg, kh, ki, kj, kk, kl, km, kn int64
	var bi, bj, dO, dP, ko, kp, bk, kq, kr, ks, kt, ku, bl, kv, kw, kx int64
	var bm, ky, kz, kA, kB, kC, kD, kE, bn, kF, kG, kH, bo, kI, kJ, kK int64
	var bp, kL, kM, kN, kO, kP, dQ, dR, kQ, kR, kS, kT, kU, kV, kW, kX int64
	var kY, kZ, bq, k0, k1, dS, dT, k2, k3, k4, k5, aI, k6, k7, k8, k9 int64
	var la, lb, lc, ld, le, lf, dU, lg, lh, dV, dW, li, lj, lk, ll, lm int64
	var ln, dX, dY, dZ, d0, lo, lp, lq, lr, aJ, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, br, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, bs, bt, d1, d2, lP, lQ, lR, lS, lT, lU, d3, d4, d5, lV int64
	var lW, d6, lX, lY, d7, d8, lZ, l6, d9, l7, l8, ea, l9, ma, eb, mb int64
	var mc, md, me, bu, mf, mg, mh, mi, mj, bv, mk, ml, mm, mn, mo, bw int64
	var mp, ec, ed, mq, mr, ms, mt, mu, mv, mw, mx, ee, ef, my, mz, mA int64
	var mB, mC, mD, eg, eh, mE, mF, mG, ei, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, mP, mQ, ej, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, bx int64
	var by, m2, m3, m4, m5, m6, m7, m8 int64
	var m9, na, nb, nc, nd, ek, el, ne, nf, ng, nh, ni, nj, nk, nl, nm float64
	var nn, no, em, en, np, eo, ep, nq, nr, ns, K, eq, bz, er, es, bA float64
	var et, L, eu, bB, ev, N, ew, bC, ex, ey, ez, nt, nu, eA, eB, eC float64
	var eD, nv, nw, eE, eF, nx, eG, eH, ny, nz, nA, nB, nC, nD, nE, eI float64
	var eJ, eK, eL, nF, nG, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW float64
	var eX, eY, eZ, nH, O, e0, bD, e1, e2, bE, e3, nI, nJ, nK, nL, nM float64
	var nN, nO, nP float64
	_, _, _, _ = fS, fU, fV, f1
	B = 0
	e4 = m.G0
	b = e4 - 5984
	m.G0 = b
	bF = -1
	o = B
	c = B
	r = B
	u = B
	v = B
	x = B
	S = B
	T = B
	U = B
	V = B
	bG = B
ad:
	if bF == 1 {
		C = r
		z = u
		D = v
		E = x
		A = S
		F = T
		G = U
		H = V
		aV = bG
		goto p
	}
	if 33030144 <= uint32(b+3840) {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e5-(b+3840)) < 131073 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	Fn8678(m, b+3840)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
q:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = V
	q = Fn10114(m, l1, 4)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	p = n + q
	m9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(p)+56)) = m9
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+64)) = uint8(a9)
	t = l2 + 8
	if uint32(base.I32_wrap_i64(a9)) < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	Fn10056(m, q)
	a = m.M
ae:
	na = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = na
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(c8)
	if uint32(base.I32_wrap_i64(c8)) < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	Fn10056(m, q)
	a = m.M
af:
	nb = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = nb
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(c9)
	if uint32(base.I32_wrap_i64(c9)) < 3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	Fn10056(m, q)
	a = m.M
ag:
	bH = 0
	nc = *(*float64)(unsafe.Add(a, uint32(l2)))
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hR == 7 {
		goto ah
	}
	W = bH
ai:
	if W == 0 {
		X = bH
		goto aj
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(n+W)+6)))
	X = e7
aj:
	if X == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n+X<<2&28)+uint32(_consts[12])))
	if int32(uint32(aK)>>16) != X {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(n+W)+12))
	bI = n + e8
	bJ = aK & 65535
	bK = bJ << 3
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = hS
	nd = *(*float64)(unsafe.Add(a, uint32(bI+bK+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = nd
ak:
	da = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = db
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hW
	Fn9886(m, b+3408, b+2280, b+2264)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if 1 < uint64(dc+-1) {
		goto al
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) != 1 {
		goto i
	}
	ay = o
	az = r
	aA = u
	aB = v
	aC = x
	aD = t
	aE = p
	I = n
	aF = q
s:
	c0 = 0
	nO = *(*float64)(unsafe.Add(a, uint32(l2)))
	mY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mY == 7 {
		goto am
	}
	aG = c0
an:
	if aG == 0 {
		aH = c0
		goto ao
	}
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(I+aG)+6)))
	aH = hA
ao:
	if aH == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I+aH<<2&28)+uint32(_consts[13])))
	if int32(uint32(a6)>>16) != aH {
		goto t
	}
	hB = *(*int32)(unsafe.Add(a, uint32(I+aG)+12))
	c1 = I + hB
	c2 = a6 & 65535
	c3 = c2 << 3
	mZ = int64(*(*uint8)(unsafe.Add(a, uint32(c1+c2+c3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = mZ
	nP = *(*float64)(unsafe.Add(a, uint32(c1+c3+a6&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = nP
ap:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m7
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
u:
	m.G0 = b + 5984
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	hE = int32(m.ExcTag)
	m8 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if hE == 0 {
		goto aq
	}
	m.ExcPending = 1
ar:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jQ
	Fn10157(m, b+2944, b+1400, 268392, 3597432)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bg
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = jR
	if 1 < uint64(bg+-1) {
		goto as
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j5
	Fn10157(m, b+2880, b+1272, 268376, 3597648)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bh
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j6
	if 1 < uint64(bh+-1) {
		goto at
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	eD = float64(0)
	if base.F64_gt(eC, eD)|base.F64_lt(eC, eD) == 1 {
		goto x
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	km = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kn
	Fn10157(m, b+2848, b+1192, 214592, 3597864)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bj
	Fn10157(m, b+2832, b+1176, 97528, 3597936)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dP
	gu = Fn10129(m, b+1160, 97848, 23)
	a = m.M
	if gu == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kp
	Fn10157(m, b+2816, b+1144, 127960, 3598008)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bk
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = kq
	if 1 < uint64(bk+-1) {
		goto au
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto y
	}
f:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kC
	goto u
p:
	if aV != 0 {
		goto av
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jm
	Fn10155(m, b+3072, b+1608, 268336, 3597288, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bf
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jn
	Fn9876(m, b+3056, b+1592, b+1576, b+1560, b+1544)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ju
aw:
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = f2 + -1
	f3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f3 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	Fn10017(m, 42, 96824)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto b
ah:
	W = base.I32_trunc_sat_f64_u(nc)
	goto ai
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hU
	Fn9162(m, b+3424, b+2296, 262272, 3596136)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto ak
i:
	bL = 0
	ne = *(*float64)(unsafe.Add(a, uint32(l2)))
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hZ == 7 {
		goto ay
	}
	Y = bL
az:
	if Y == 0 {
		Z = bL
		goto aA
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(n+Y)+6)))
	Z = fc
aA:
	if Z == 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n+Z<<2&28)+uint32(_consts[15])))
	if int32(uint32(aL)>>16) != Z {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(n+Y)+12))
	bM = n + fd
	bN = aL & 65535
	bO = bN << 3
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = h0
	nf = *(*float64)(unsafe.Add(a, uint32(bM+bO+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = nf
aB:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = de
	Fn10157(m, b+3776, b+2216, 263632, 3596280)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	bP = 0
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	fg = Fn10113(m, w+2401, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(fg)
	ng = *(*float64)(unsafe.Add(a, uint32(l2)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h5 == 7 {
		goto aC
	}
	aa = bP
aD:
	if aa == 0 {
		ab = bP
		goto aE
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(n+aa)+6)))
	ab = fh
aE:
	if ab == 0 {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+ab<<2&28)+uint32(_consts[17])))
	if int32(uint32(aM)>>16) != ab {
		goto A
	}
	fi = *(*int32)(unsafe.Add(a, uint32(n+aa)+12))
	bQ = n + fi
	bR = aM & 65535
	bS = bR << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = h6
	nh = *(*float64)(unsafe.Add(a, uint32(bQ+bS+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = nh
aF:
	df = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dg
	Fn10157(m, b+3360, b+2184, 216864, 3596496)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = di
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ia
	Fn9881(m, b+3744, b+2168, b+2152)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if dj == 0 {
		goto aG
	}
	if dj != 7 {
		goto B
	}
	ni = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.I32_trunc_sat_f64_u(ni) != 0 {
		goto B
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	Fn10017(m, 42, 96968)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto b
al:
	if dc == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hY
	fb = Fn10003(m, b+2248)
	a = m.M
	if fb != 0 {
		ay = o
		az = r
		aA = u
		aB = v
		aC = x
		aD = t
		aE = p
		I = n
		aF = q
		goto s
	}
	goto i
ay:
	Y = base.I32_trunc_sat_f64_u(ne)
	goto az
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h2
	Fn9162(m, b+3392, b+2232, 245536, 3596208)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto aB
aC:
	aa = base.I32_trunc_sat_f64_u(ng)
	goto aD
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h8
	Fn9162(m, b+3376, b+2200, 245536, 3596424)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto aF
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ic
	Fn10157(m, b+3792, b+2136, 263304, 3596568)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ie
	bT = 0
	nj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ig == 7 {
		goto aH
	}
	ac = bT
aI:
	if ac == 0 {
		ad = bT
		goto aJ
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(n+ac)+6)))
	ad = fo
aJ:
	if ad == 0 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n+ad<<2&28)+uint32(_consts[18])))
	if int32(uint32(aN)>>16) != ad {
		goto C
	}
	fp = *(*int32)(unsafe.Add(a, uint32(n+ac)+12))
	bU = n + fp
	bV = aN & 65535
	bW = bV << 3
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ih
	nk = *(*float64)(unsafe.Add(a, uint32(bU+bW+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = nk
aK:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dl
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = il
	Fn9905(m, b+3328, b+2104, b+2088)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = in
	bX = 0
	nl = *(*float64)(unsafe.Add(a, uint32(l2)))
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if io == 7 {
		goto aL
	}
	ae = bX
aM:
	if ae == 0 {
		af = bX
		goto aN
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(n+ae)+6)))
	af = fs
aN:
	if af == 0 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n+af<<2&28)+uint32(_consts[19])))
	if int32(uint32(aO)>>16) != af {
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(n+ae)+12))
	bY = n + ft
	bZ = aO & 65535
	b0 = bZ << 3
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ip
	nm = *(*float64)(unsafe.Add(a, uint32(bY+b0+aO&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = nm
aO:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bb
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = is
	Fn9876(m, b+3296, b+2056, b+2040, b+2024, b+2008)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = iz
	b1 = 0
	nn = *(*float64)(unsafe.Add(a, uint32(l2)))
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iA == 7 {
		goto aP
	}
	ag = b1
aQ:
	if ag == 0 {
		ah = b1
		goto aR
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(n+ag)+6)))
	ah = fw
aR:
	if ah == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+ah<<2&28)+uint32(_consts[20])))
	if int32(uint32(aP)>>16) != ah {
		goto E
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n+ag)+12))
	b2 = n + fx
	b3 = aP & 65535
	b4 = b3 << 3
	iB = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = iB
	no = *(*float64)(unsafe.Add(a, uint32(b2+b4+aP&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = no
aS:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dn
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iF
	Fn9900(m, b+3680, b+1976, b+1960)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iH
	Fn10157(m, b+3264, b+1944, 268392, 3596856)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bc
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = iI
	if 1 < uint64(bc+-1) {
		goto aT
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	en = float64(0)
	if base.F64_gt(em, en)|base.F64_lt(em, en) == 1 {
		goto F
	}
	i = o
	j = r
	k = u
	l = v
	g = w
	h = t
	e = p
	d = n
	f = q
	goto d
aH:
	ac = base.I32_trunc_sat_f64_u(nj)
	goto aI
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ij
	Fn9162(m, b+3344, b+2120, 304832, 3596640)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto aK
aL:
	ae = base.I32_trunc_sat_f64_u(nl)
	goto aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ir
	Fn9162(m, b+3312, b+2072, 268336, 3596712)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto aO
aP:
	ag = base.I32_trunc_sat_f64_u(nn)
	goto aQ
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iD
	Fn9162(m, b+3280, b+1992, 304832, 3596784)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto aS
F:
	do = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = do
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iL
	if base.I32_wrap_i64(do) != 0 {
		goto aU
	}
	np = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.I32_trunc_sat_f64_u(np) == 0 {
		i = o
		j = r
		k = u
		l = v
		g = w
		h = t
		e = p
		d = n
		f = q
		goto d
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iN
	Fn10157(m, b+3248, b+1912, 268376, 3596928)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dq
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iP
	Fn2762(m, b+5896, b+1896, b+1880)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if 1 < uint64(dr+-1) {
		goto aV
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		i = o
		j = r
		k = u
		l = v
		g = w
		h = t
		e = p
		d = n
		f = q
		goto d
	}
G:
	b5 = 0
	nq = *(*float64)(unsafe.Add(a, uint32(l2)))
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iS == 7 {
		goto aW
	}
	ai = b5
aX:
	if ai == 0 {
		aj = b5
		goto aY
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(n+ai)+6)))
	aj = fF
aY:
	if aj == 0 {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n+aj<<2&28)+uint32(_consts[23])))
	if int32(uint32(aQ)>>16) != aj {
		goto H
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n+ai)+12))
	b6 = n + fG
	b7 = aQ & 65535
	b8 = b7 << 3
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(b6+b7+b8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = iT
	nr = *(*float64)(unsafe.Add(a, uint32(b6+b8+aQ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = nr
aZ:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bd
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iW
	if base.I32_wrap_i64(bd) != 4 {
		goto a0
	}
	ds = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ds
	dt = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ds
	Fn9070(m, b+3696, 6, b+1816, b+1800)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	ns = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	y = v
	bA = ns
a1:
	et = float64(0)
	if base.F64_gt(bA, et)|base.F64_lt(bA, et) != 0 {
		i = o
		j = r
		k = u
		l = y
		g = w
		h = t
		e = p
		d = n
		f = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = i2
	Fn10155(m, b+3184, b+1784, 245536, 3597072, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dv
	Fn10157(m, b+3168, b+1768, 216864, 3597144)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dx
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = i4
	Fn9881(m, b+3152, b+1752, b+1736)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = i6
	if a9&4294967295 != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	Fn10017(m, 42, 96824)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto b
aT:
	if bc == 0 {
		i = o
		j = r
		k = u
		l = v
		g = w
		h = t
		e = p
		d = n
		f = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iK
	fB = Fn10003(m, b+1928)
	a = m.M
	if fB == 0 {
		i = o
		j = r
		k = u
		l = v
		g = w
		h = t
		e = p
		d = n
		f = q
		goto d
	}
	goto F
aV:
	if dr == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iR
	fE = Fn10003(m, b+1864)
	a = m.M
	if fE != 0 {
		i = o
		j = r
		k = u
		l = v
		g = w
		h = t
		e = p
		d = n
		f = q
		goto d
	}
	goto G
aW:
	ai = base.I32_trunc_sat_f64_u(nq)
	goto aX
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iV
	Fn9162(m, b+3232, b+1848, 244056, 3597000)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto aZ
a0:
	if bd != 1 {
		goto a3
	}
	b9 = b + 3776
a4:
	K = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto a5
	}
	ca = v
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	es = base.F64_convert_i32_u(cb & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = es
	y = ca
	bA = es
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = i0
	Fn9067(m, b+3200, b+1832)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	b9 = b + 3200
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		aR = 0
		goto a7
	}
	eq = float64(4.294967296e+09)
	bz = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), eq)), K)
	if base.F64_lt(bz, float64(0)) != 0 {
		goto a8
	}
	er = bz
a9:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(er))
a7:
	ca = aR
	cb = aR
	goto a6
a8:
	er = base.F64_add(bz, eq)
	goto a9
a2:
	dy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dy
	dz = 4687625713145085952
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dy
	Fn9303(m, b+3648, b+1720, b+1704, -1623979936)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	J = b + 3656
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if base.I32_wrap_i64(dA) != 4 {
		goto ba
	}
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dB
	dC = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dB
	Fn9070(m, b+3632, 7, b+1672, b+1656)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ak = r
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jg
	Fn10156(m, b+3088, b+1640, 244056, b+1624, 3597216, 1, 2)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = 0
	cf = *(*int32)(unsafe.Add(a, _consts[14]))
	cg = cf + 1
	*(*int32)(unsafe.Add(a, _consts[14])) = cg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ji
	fT = *(*int32)(unsafe.Add(a, _consts[24]))
	if cf < fT {
		ck = cg
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	fU = 0
	ch = *(*int32)(unsafe.Add(a, _consts[14]))
	aT = *(*int32)(unsafe.Add(a, _consts[24]))
	if ch <= aT {
		ci = aT
		goto bc
	}
	aU = aT
bd:
	if aU != 0 {
		goto be
	}
	P = 8
bf:
	if P < ch {
		aU = P
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = P
	ci = P
bc:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[25]))
	cj = Fn8674(m, fW, ci*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = cj
	if cj != 0 {
		goto bg
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if dA != 1 {
		goto bh
	}
	cc = b + 3648
bi:
	L = *(*float64)(unsafe.Add(a, uint32(cc)))
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	cd = r
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_s(ce | 2048)
	ak = cd
	goto bb
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jc
	Fn9067(m, b+3104, b+1688)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cc = b + 3104
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = q
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		aS = 0
		goto bl
	}
	eu = float64(4.294967296e+09)
	bB = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), eu)), L)
	if base.F64_lt(bB, float64(0)) != 0 {
		goto bm
	}
	ev = bB
bn:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ev))
bl:
	cd = aS
	ce = aS
	goto bk
bm:
	ev = base.F64_add(bB, eu)
	goto bn
I:
	fY = *(*int32)(unsafe.Add(a, _consts[25]))
	cl = fY + ck*164 + -164
	cm = b + 2316
	if cm == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	C = ak
	z = J
	D = y
	E = w
	A = t
	F = p
	G = n
	H = q
	aV = 0
	goto p
bg:
	fX = *(*int32)(unsafe.Add(a, _consts[14]))
	ck = fX
	goto I
be:
	P = aU << 1
	goto bf
bo:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	jv = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = jv
	jw = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = jw
	goto aw
ax:
	dD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dD
	dE = 4687625713145085952
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dD
	Fn9303(m, b+3040, b+1528, b+1512, -1623979936)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = jA
	dF = *(*int64)(unsafe.Add(a, uint32(z)))
	if base.I32_wrap_i64(dF) != 4 {
		goto bp
	}
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dG
	dH = -4566647823130427392
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dG
	Fn9070(m, b+3008, 6, b+1480, b+1464)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jE
	al = o
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jK
	Fn10156(m, b+2960, b+1448, 244056, b+1432, 3597360, 1, 2)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jM
	if aV == 0 {
		i = al
		j = C
		k = z
		l = D
		g = E
		h = A
		e = F
		d = G
		f = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jO
	Fn10015(m, b+1416)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto b
bp:
	if dF != 1 {
		goto br
	}
	cn = b + 3648
bs:
	N = *(*float64)(unsafe.Add(a, uint32(cn)))
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto bt
	}
	co = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
	cp = o
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_s(co & -2049)
	al = cp
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jG
	Fn9067(m, b+2976, b+1496)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cn = b + 2976
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = H
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		aW = 0
		goto bv
	}
	ew = float64(4.294967296e+09)
	bC = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), ew)), N)
	if base.F64_lt(bC, float64(0)) != 0 {
		goto bw
	}
	ex = bC
bx:
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ex))
bv:
	co = aW
	cp = aW
	goto bu
bw:
	ex = base.F64_add(bC, ew)
	goto bx
e:
	cN = 0
	nI = *(*float64)(unsafe.Add(a, uint32(l2)))
	mA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mA == 7 {
		goto by
	}
	at = cN
bz:
	if at == 0 {
		au = cN
		goto bA
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(d+at)+6)))
	au = hm
bA:
	if au == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+au<<2&28)+uint32(_consts[28])))
	if int32(uint32(a3)>>16) != au {
		goto J
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d+at)+12))
	cO = d + hn
	cP = a3 & 65535
	cQ = cP << 3
	mB = int64(*(*uint8)(unsafe.Add(a, uint32(cO+cP+cQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = mB
	nJ = *(*float64)(unsafe.Add(a, uint32(cO+cQ+a3&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = nJ
bB:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eh
	mE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mF
	Fn9887(m, b+2368, b+184, b+168)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(h)))
	if hq != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10017(m, 42, 96824)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto b
v:
	cq = 0
	nt = *(*float64)(unsafe.Add(a, uint32(l2)))
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jU == 7 {
		goto bD
	}
	am = cq
bE:
	if am == 0 {
		an = cq
		goto bF
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(d+am)+6)))
	an = gc
bF:
	if an == 0 {
		goto K
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+an<<2&28)+uint32(_consts[29])))
	if int32(uint32(aX)>>16) != an {
		goto K
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d+am)+12))
	cr = d + gd
	cs = aX & 65535
	ct = cs << 3
	jV = int64(*(*uint8)(unsafe.Add(a, uint32(cr+cs+ct&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jV
	nu = *(*float64)(unsafe.Add(a, uint32(cr+ct+aX&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = nu
bG:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dJ
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jZ
	Fn9886(m, b+2912, b+1352, b+1336)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(dK+-1) {
		goto bH
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) != 1 {
		goto k
	}
	goto e
as:
	if bg == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jT
	gb = Fn10003(m, b+1384)
	a = m.M
	if gb == 0 {
		goto w
	}
	goto v
bD:
	am = base.I32_trunc_sat_f64_u(nt)
	goto bE
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jX
	Fn9162(m, b+2928, b+1368, 304832, 3597504)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto bG
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j3
	Fn10157(m, b+2896, b+1304, 268376, 3597576)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dM
	Fn10015(m, b+1288)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto b
bH:
	if dK == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j1
	gg = Fn10003(m, b+1320)
	a = m.M
	if gg != 0 {
		goto e
	}
	goto k
x:
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = kc
	Fn10157(m, b+2864, b+1240, 268424, 3597720)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ke
	gm = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if gm != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10017(m, 42, 96824)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto b
at:
	if bh == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j8
	gk = Fn10003(m, b+1256)
	a = m.M
	if gk == 0 {
		goto j
	}
	goto x
bI:
	cu = 0
	nv = *(*float64)(unsafe.Add(a, uint32(l2)))
	kf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kf == 7 {
		goto bJ
	}
	Q = cu
bK:
	if Q == 0 {
		ao = cu
		goto bL
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(d+Q)+6)))
	ao = gp
bL:
	if ao == 0 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+ao<<2&28)+uint32(_consts[30])))
	if int32(uint32(aY)>>16) != ao {
		goto L
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	gq = *(*int32)(unsafe.Add(a, uint32(d+Q)+12))
	cv = d + gq
	cw = aY & 65535
	cx = 3
	cy = cw << (uint(cx) % 32)
	nw = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(cv+cy+aY&65528)+8)) = nw
	*(*uint8)(unsafe.Add(a, uint32(cv+cw+cy&524224))) = uint8(dN)
	if uint32(base.I32_wrap_i64(dN)) < uint32(cx) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10056(m, Q)
	a = m.M
M:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kl
	goto j
bJ:
	Q = base.I32_trunc_sat_f64_u(nv)
	goto bK
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kj
	Fn9166(m, b+5912, b+1224, 245536, b+1208, 3597792, 1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kE
	Fn10157(m, b+2768, b+1064, 127960, 3598224)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bn
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = kF
	if bn == 0 {
		goto bM
	}
	if bn != 7 {
		goto N
	}
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.I32_trunc_sat_f64_u(ny) != 0 {
		goto N
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10017(m, 42, 96968)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ku
	Fn10157(m, b+2800, b+1112, 207456, 3598080)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bl
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = kv
	if bl == 0 {
		goto g
	}
	if bl != 7 {
		goto bN
	}
	nx = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if base.I32_trunc_sat_f64_u(nx) == 0 {
		goto g
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kx
	Fn10157(m, b+2784, b+1096, 244688, 3598152)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bm
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ky
	if 1 < uint64(bm+-1) {
		goto bO
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	eH = float64(0)
	if base.F64_gt(eG, eH)|base.F64_lt(eG, eH) == 1 {
		goto f
	}
	goto g
au:
	if bk == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ks
	gw = Fn10003(m, b+1128)
	a = m.M
	if gw == 0 {
		goto f
	}
	goto y
bO:
	if bm == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kA
	gz = Fn10003(m, b+1080)
	a = m.M
	if gz == 0 {
		goto g
	}
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kH
	Fn10157(m, b+2752, b+1048, 128016, 3598296)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bo
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = kI
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bo)
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = nz
	if uint32(base.I32_wrap_i64(bo)) < 3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10056(m, f)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kK
	Fn10157(m, b+2736, b+1032, 268376, 3598368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bp
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = kL
	if bp != 0 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = 0
O:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lF
	Fn10157(m, b+2608, b+600, 127936, 3598728)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = br
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = lG
	if 1 < uint64(br+-1) {
		goto bR
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	eL = float64(0)
	if base.F64_gt(eK, eL)|base.F64_lt(eK, eL) == 1 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lU
	Fn10157(m, b+2544, b+504, 135176, 3599592)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d4
	Fn2763(m, b+3696, b+488)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
bS:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(d5+-1) {
		goto bT
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) != 1 {
		goto l
	}
h:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if 1 < uint64(ea+-1) {
		goto bU
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	eT = float64(0)
	if base.F64_gt(eS, eT)|base.F64_lt(eS, eT) != 1 {
		goto e
	}
bV:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(eb+-1) {
		goto bW
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	eV = float64(0)
	if base.F64_gt(eU, eV)|base.F64_lt(eU, eV) == 1 {
		goto R
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mj
	Fn10157(m, b+2480, b+328, 268376, 3599736)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bv
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = mk
	if 1 < uint64(bv+-1) {
		goto bX
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) == 1 {
		goto S
	}
m:
	my = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mz
	goto u
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 2
	nA = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	cz = base.B2i32(bp != 7) | base.B2i32(base.I32_trunc_sat_f64_u(nA) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(cz)
	if cz != 1 {
		goto O
	}
	cA = 0
	nB = *(*float64)(unsafe.Add(a, uint32(l2)))
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kM == 7 {
		goto bY
	}
	ap = cA
bZ:
	if ap == 0 {
		aq = cA
		goto b0
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(d+ap)+6)))
	aq = gE
b0:
	if aq == 0 {
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+aq<<2&28)+uint32(_consts[31])))
	if int32(uint32(aZ)>>16) != aq {
		goto T
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d+ap)+12))
	cB = d + gF
	cC = aZ & 65535
	cD = cC << 3
	kN = int64(*(*uint8)(unsafe.Add(a, uint32(cB+cC+cD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kN
	nC = *(*float64)(unsafe.Add(a, uint32(cB+cD+aZ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = nC
b1:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dR
	Fn10157(m, b+2704, b+1000, 262976, 3598512)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kT
	Fn10157(m, b+3584, b+984, 262976, 3598584)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if gJ != 72 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	gK = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nD))))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(gK)
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kZ
	Fn9877(m, b+3552, b+952, b+936)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if bq == 0 {
		goto b4
	}
	nE = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	cE = base.I32_trunc_sat_f64_u(nE)
	if bq != 7 {
		goto U
	}
	if cE != 0 {
		goto U
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10017(m, 42, 97192)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto b
bY:
	ap = base.I32_trunc_sat_f64_u(nB)
	goto bZ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kP
	Fn9162(m, b+2720, b+1016, 245536, 3598440)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kV
	Fn9872(m, b+3568, b+968)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto b3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	gO = Fn10113(m, g+2402, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(gO)
	cF = base.I32_wrap_i64(bq)
	if cF == 81 {
		goto b5
	}
	if cF != 72 {
		goto b6
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d+cE)+12))
	if gP == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k1
	Fn10157(m, b+3488, b+776, 266656, 3598656)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dT
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k5
	Fn9870(m, b+3504, b+760, b+744, b+728)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
b8:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ld
V:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = lB
	goto O
W:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lz
	goto V
n:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	Fn9629(m, b+2640, b+824, b+808, b+792)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = lx
	goto W
b6:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dY
	Fn10157(m, b+3456, b+664, 266656, 6208800)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d0
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lr
	Fn9870(m, b+3520, b+648, b+632, b+616)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto V
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	le = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lf
	Fn8778(m, b+2656, b+920)
	a = m.M
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(dU+-1) {
		goto b9
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	eJ = float64(0)
	if base.F64_gt(eI, eJ)|base.F64_lt(eI, eJ) == 1 {
		goto X
	}
	goto n
b7:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
	Fn9195(m, b+2688, b+712, b+696, b+680)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lb
	goto b8
X:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dW
	Fn10157(m, b+3440, b+888, 266656, 6208728)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	li = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ln
	Fn9870(m, b+3472, b+872, b+856, b+840)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto W
b9:
	if dU == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = lh
	gT = Fn10003(m, b+904)
	a = m.M
	if gT == 0 {
		goto n
	}
	goto X
P:
	lJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = lK
	cG = 0
	nF = *(*float64)(unsafe.Add(a, uint32(l2)))
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lL == 7 {
		goto ca
	}
	ar = cG
cb:
	if ar == 0 {
		as = cG
		goto cc
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ar)+6)))
	as = g1
cc:
	if as == 0 {
		goto Y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+as<<2&28)+uint32(_consts[32])))
	if int32(uint32(a0)>>16) != as {
		goto Y
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d+ar)+12))
	cH = d + g2
	cI = a0 & 65535
	cJ = cI << 3
	lM = int64(*(*uint8)(unsafe.Add(a, uint32(cH+cI+cJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = lM
	nG = *(*float64)(unsafe.Add(a, uint32(cH+cJ+a0&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = nG
cd:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bs
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d1
	d2 = 4688570056194392064
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lP
	Fn9870(m, b+2576, b+552, b+536, b+520)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = lS
	goto bS
bR:
	if br == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lI
	g0 = Fn10003(m, b+584)
	a = m.M
	if g0 == 0 {
		goto Q
	}
	goto P
ca:
	ar = base.I32_trunc_sat_f64_u(nF)
	goto cb
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lO
	Fn9162(m, b+2592, b+568, 245184, 3598800)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto cd
l:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if 1 < uint64(d6+-1) {
		goto ce
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) != 1 {
		goto o
	}
	goto c
bT:
	if d5 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lW
	g7 = Fn10003(m, b+472)
	a = m.M
	if g7 != 0 {
		goto h
	}
	goto l
o:
	d7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d7
	d8 = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d7
	Fn9906(m, b+2528, b+440, b+424)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(d9+-1) {
		goto cf
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	eR = float64(0)
	if base.F64_gt(eQ, eR)|base.F64_lt(eQ, eR) != 1 {
		goto h
	}
	goto c
ce:
	if d6 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lY
	g8 = Fn10003(m, b+456)
	a = m.M
	if g8 != 0 {
		goto c
	}
	goto o
cf:
	if d9 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l8
	ha = Fn10003(m, b+408)
	a = m.M
	if ha != 0 {
		goto c
	}
	goto h
bU:
	if ea == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ma
	hb = Fn10003(m, b+392)
	a = m.M
	if hb == 0 {
		goto e
	}
	goto bV
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	md = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = me
	Fn10157(m, b+2496, b+360, 135208, 3599664)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bu
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = mf
	if 1 < uint64(bu+-1) {
		goto cg
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto e
	}
	goto c
bW:
	if eb == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = mc
	hc = Fn10003(m, b+376)
	a = m.M
	if hc == 0 {
		goto c
	}
	goto R
cg:
	if bu == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mh
	he = Fn10003(m, b+344)
	a = m.M
	if he != 0 {
		goto e
	}
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mo
	Fn10155(m, b+2464, b+296, 244056, 3599808, 1)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bw
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = mp
	if base.I32_wrap_i64(bw) != 4 {
		goto ch
	}
	ec = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ec
	ed = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ec
	Fn9070(m, b+2448, 6, b+264, b+248)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mt
	nH = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	a2 = c
	bE = nH
ci:
	e3 = float64(0)
	if base.F64_gt(bE, e3)|base.F64_lt(bE, e3) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mx
	Fn10157(m, b+2400, b+232, 268376, 3599880)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ef
	Fn10015(m, b+216)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto b
bX:
	if bv == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mm
	hg = Fn10003(m, b+312)
	a = m.M
	if hg == 0 {
		goto m
	}
	goto S
ch:
	if bw != 1 {
		goto cj
	}
	cK = b + 3696
ck:
	O = *(*float64)(unsafe.Add(a, uint32(cK)))
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto cl
	}
	cL = c
	cM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
cm:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	e2 = base.F64_convert_i32_u(cM & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = e2
	a2 = cL
	bE = e2
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mv
	Fn9067(m, b+2416, b+280)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	cK = b + 2416
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		a1 = 0
		goto cn
	}
	e0 = float64(4.294967296e+09)
	bD = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), e0)), O)
	if base.F64_lt(bD, float64(0)) != 0 {
		goto co
	}
	e1 = bD
cp:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e1))
cn:
	cL = a1
	cM = a1
	goto cm
co:
	e1 = base.F64_add(bD, e0)
	goto cp
by:
	at = base.I32_trunc_sat_f64_u(nI)
	goto bz
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mD
	Fn9162(m, b+2384, b+200, 262272, 3599952)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto bB
bC:
	cR = 0
	nK = *(*float64)(unsafe.Add(a, uint32(l2)))
	mG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mG == 7 {
		goto cq
	}
	R = cR
cr:
	if R == 0 {
		av = cR
		goto cs
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(d+R)+6)))
	av = hs
cs:
	if av == 0 {
		goto Z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+av<<2&28)+uint32(_consts[33])))
	if int32(uint32(a4)>>16) != av {
		goto Z
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	ht = *(*int32)(unsafe.Add(a, uint32(d+R)+12))
	cS = d + ht
	cT = a4 & 65535
	cU = 3
	cV = cT << (uint(cU) % 32)
	nL = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	*(*float64)(unsafe.Add(a, uint32(cS+cV+a4&65528)+8)) = nL
	*(*uint8)(unsafe.Add(a, uint32(cS+cT+cV&524224))) = uint8(ei)
	if uint32(base.I32_wrap_i64(ei)) < uint32(cU) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10056(m, R)
	a = m.M
aa:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mM
	cW = 0
	nM = *(*float64)(unsafe.Add(a, uint32(l2)))
	mN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mN == 7 {
		goto ct
	}
	aw = cW
cu:
	if aw == 0 {
		ax = cW
		goto cv
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(d+aw)+6)))
	ax = hv
cv:
	if ax == 0 {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+ax<<2&28)+uint32(_consts[34])))
	if int32(uint32(a5)>>16) != ax {
		goto ab
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d+aw)+12))
	cX = d + hw
	cY = a5 & 65535
	cZ = cY << 3
	mO = int64(*(*uint8)(unsafe.Add(a, uint32(cX+cY+cZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mO
	nN = *(*float64)(unsafe.Add(a, uint32(cX+cZ+a5&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = nN
cw:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = ej
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = mR
	if base.I32_wrap_i64(ej) != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	Fn10017(m, 42, 96824)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto b
cq:
	R = base.I32_trunc_sat_f64_u(nK)
	goto cr
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mK
	Fn9166(m, b+5928, b+152, 245536, b+136, 3600024, 1)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto aa
ct:
	aw = base.I32_trunc_sat_f64_u(nM)
	goto cu
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mQ
	Fn9162(m, b+2352, b+120, 245536, 3600096)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = f
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mV
	Fn9166(m, b+2336, b+104, 263304, b+88, 3600168, 1)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = mX
	ay = i
	az = j
	aA = k
	aB = l
	aC = g
	aD = h
	aE = e
	I = d
	aF = f
	goto s
am:
	aG = base.I32_trunc_sat_f64_u(nO)
	goto an
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aF
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m1
	Fn9162(m, b+2320, b+72, 309544, 3600240)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto ap
aq:
	c4 = int32(m8)
	m.G0 = b
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = b + 2316
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if c7 == 0 {
		goto ac
	}
	if c6 == 0 {
		goto ac
	}
	hF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hF == c6 {
		goto cy
	}
	a8 = 0
cz:
	if a8 != 0 {
		hG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		hH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		hI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		bF = a8
		o = hO
		c = hP
		r = hN
		u = hM
		v = hL
		x = hK
		S = hJ
		T = hI
		U = hH
		V = hG
		bG = c5
		goto ad
	}
	Fn66(m, a7, c5)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	a8 = c7
	goto cz
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var gc, b, gd, ge, bA, c, n, gf, o, av, gg, bB, bC, bD, gh, gi int32
	var bE, p, gj, q, aw, gk, bF, bG, bH, gl, gm, gn, bI, r, gp, s int32
	var ax, gq, bJ, bK, bL, gr, gs, gt, gu, bM, t, gv, u, ay, gw, bN int32
	var bO, bP, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, az, gH, bQ, v int32
	var g, w, gI, e, bR, gJ, gK, gL, gM, gN, gO, bS, gP, x, gQ, y int32
	var aA, gR, bT, bU, bV, gS, gT, gU, bW, bX, bY, gV, bZ, z, gW, A int32
	var aB, gX, b0, b1, b2, gY, gZ, g0, b3, f, h, b4, B, g1, C, aC int32
	var g2, b5, b6, b7, g3, g4, g5, g6, g7, g8, b8, D, g9, E, aD, ha int32
	var b9, ca, cb, hb, cc, F, hc, G, aE, hd, cd, ce, cf, he, hf, hg int32
	var hh, cg, H, hi, I, aF, hj, ch, ci, cj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, hs, ht, hu, hv, ck, J, hw, K, aG, hx, cl, cm, cn, hy int32
	var hz, hA, hB, hC, hD, co, L, hE, N, aH, hF, cp, cq, cr, hG, hH int32
	var hI, cs, O, hJ, P, aI, hK, ct, cu, cv, hL, hM, cw, aJ, hN, hO int32
	var cx, Q, hP, R, aK, hQ, cy, cz, cA, hR, hS, cB, S, hT, T, aL int32
	var hU, cC, cD, cE, hV, hW, hX, hY, cF, U, hZ, V, aM, h0, cG, cH int32
	var cI, h1, h2, cJ, W, h3, X, aN, h4, cK, cL, cM, h5, h6, h7, h8 int32
	var h9, ia, ib, ic, id, aO, ie, cN, Y, ig, Z, aP, ih, cO, cP, cQ int32
	var ii, ij, ik, cR, aa, il, ab, aQ, im, cS, cT, cU, in, cV, io, ip int32
	var cW, ac, iq, ad, aR, ir, cX, cY, cZ, is, it, c0, ae, iu, af, aS int32
	var iv, c1, c2, c3, iw, ix, c4, ag, iy, ah, aT, iz, c5, c6, c7, iA int32
	var iB, iC, iD, iE, iF, c8, ai, iG, aj, aU, iH, c9, da, db, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, i4, dc, ak, i5, al, aV, i6, dd, de, df, i7, i8 int32
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var dg, am, jp, an, aW, jq, dh, di, dj, jr, js, jt, ju, dk, ao, jv int32
	var ap, aX, jw, dl, dm, dn, jx, jy, jz, do, aq, jA, ar, aY, jB, dp int32
	var dq, dr, jC, ds, as, jD, at, aZ, jE, dt, du, dv, jF, jG, dw, dx int32
	var jH, a0, jI, jJ, jK int32
	var d, jL, jM, jN, jO, dy, dz, jP, jQ, jR, jS, jT, jU, jV, jW, a1 int64
	var a2, dA, dB, jX, jY, dC, jZ, j0, j1, j2, j3, j4, dD, dE, a3, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, a4, a5, kg, kh, ki, kj int64
	var dF, kk, kl, km, kn, dG, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int64
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var k4, k5, dH, k6, k7, dI, k8, k9, la, lb, lc, dJ, ld, le, lf, lg int64
	var lh, li, lj, lk, dK, dL, ll, lm, ln, lo, lp, lq, dM, dN, dO, dP int64
	var lr, ls, dQ, lt, lu, lv, lw, lx, ly, a6, a7, dR, dS, dT, lz, lA int64
	var lB, lC, lD, lE, lF, a8, lG, lH, lI, i, lJ, dU, dV, lK, dW, lL int64
	var lM, dX, lN, lO, lP, lQ, dY, dZ, lR, lS, lT, lU, d0, d1, lV, lW int64
	var lX, lY, lZ, l5, l6, l7, l8, l9, ma, mb, mc, md, a9, ba, me, mf int64
	var mg, mh, d2, mi, mj, mk, ml, d3, mm, mn, mo, mp, mq, mr, bb, bc int64
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, d4, d5 int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int64
	var mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, d6, d7, d8, d9 int64
	var ea, m8, m9, eb, ec, na, nb, ed, nc, nd, ne, nf, ng, nh, ee, ef int64
	var eg, eh, ei, ej, ni, nj, nk, nl, ek, el, bd, nm, em, nn, no, np int64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, be, bf, en, eo, nB int64
	var nC, nD, nE, nF, nG, nH, nI, ep, eq, er, es, nJ, nK, et, nL, nM int64
	var nN, nO, nP, nQ, bg, nR, nS, nT, eu, ev, nU, nV, nW, nX, nY, nZ int64
	var bh, bi, ew, ex, n0, n1, ey, n2, n3, n4, n5, n6, n7, n8, n9, bj int64
	var oa, ob, oc, ez, eA, od, oe, eB, of, og, oh, oi, eC, oj, ok, ol int64
	var om, on, oo, eD, eE, op, oq, eF, or, os, ot, ou, ov, ow, ox, oy int64
	var eG, eH, eI, oz, eJ, eK, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ int64
	var oK, oL, bk, bl, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX int64
	var bm, bn, oY, oZ, o0, o1, o2, o3, o4, o5, eL, eM, eN, eO, o6, o7 int64
	var o8, o9, pa, pb, eP, eQ, pc, pd, eR, pe, pf, pg, ph, pi, pj, pk int64
	var pl, bo, bp, eS, eT, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int64
	var px, eU, eV, py, pz, bq, pA, pB, pC, eW, eX, eY, pD, pE, pF, pG int64
	var pH, pI, eZ, e0, pJ, pK, pL, pM, pN, pO, br, pP, pQ, pR, e1, e2 int64
	var e3, pS, pT, pU, pV, pW, pX, e4, e5, pY, pZ, p0, p1, p2, p3, bs int64
	var p4, p5, p6, e6, e7, e8, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg int64
	var qh, qi, bt, bu, qj, qk, ql, qm, e9, fa, qn, qo, qp, qq, qr, qs int64
	var bv, qt, qu, qv, fb, fc, fd, qw, qx, qy, qz, qA, qB, fe, ff, qC int64
	var qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS int64
	var qT, fg, fh, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, fi int64
	var fj, fk, fl, q6, q7, q8, q9, ra, rb, rc, rd, fm, fn, re, rf, rg int64
	var rh, ri, rj, bw, bx, fo, fp, rk, rl, rm, rn, ro, rp, rq, rr, rs int64
	var rt, fq, fr, fs, ft, fu, ru, by, fv, fw, fx, fy, rv, bz, au, rw int64
	var rx, ry, rz, rA, rB, rC, rD int64
	var rE, rF, rG, rH, fz, fA, rI, rJ, fB, fC, rK, rL, fD, fE, fF, fG float64
	var fH, fI, fJ, rM, rN, fK, fL, rO, rP, fM, fN, rQ, rR, rS, rT, rU float64
	var rV, j, rW, rX, rY, rZ, r0, r1, fO, fP, fQ, fR, r2, r3, fS, fT float64
	var fU, fV, r4, r5, r6, r7, fW, fX, r8, r9, sa, sb, fY, fZ, sc, sd float64
	var se, sf, sg, f0, f1, f2, f3, f4, f5, f6, f7, sh, si, f8, f9, sj float64
	var sk, sl, sm, sn, so, sp, sq, sr, ga, gb, ss, st, su, sv, sw, sx float64
	var sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN float64
	var sO, sP, k, l float64
	gc = m.G0
	b = gc - 6224
	m.G0 = b
	if 33030144 <= uint32(b+4144) {
		goto t
	}
	gd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gd-(b+4144)) < 131073 {
		goto t
	}
	Fn8678(m, b+4144)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
t:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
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
	bA = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	rE = *(*float64)(unsafe.Add(a, uint32(l2)))
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jL == 7 {
		goto aH
	}
	n = bA
aI:
	if n == 0 {
		o = bA
		goto aJ
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = gf
aJ:
	if o == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[43])))
	if int32(uint32(av)>>16) != o {
		goto u
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	bB = c + gg
	bC = av & 65535
	bD = bC << 3
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(bB+bC+bD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = jM
	rF = *(*float64)(unsafe.Add(a, uint32(bB+bD+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rF
aK:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dy
	Fn10157(m, b+4096, b+3424, 262944, 3280992)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = jS
	bE = 0
	rG = *(*float64)(unsafe.Add(a, uint32(l2)))
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jT == 7 {
		goto aL
	}
	p = bE
aM:
	if p == 0 {
		q = bE
		goto aN
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = gj
aN:
	if q == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[44])))
	if int32(uint32(aw)>>16) != q {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bF = c + gk
	bG = aw & 65535
	bH = bG << 3
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = jU
	rH = *(*float64)(unsafe.Add(a, uint32(bF+bH+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rH
aO:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = a1
	dA = 4637370610052235264
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dA
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a1
	jX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jX
	Fn9870(m, b+4080, b+3392, b+3376, b+3360)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	if 1 < uint64(dC+-1) {
		goto aP
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	fA = float64(0)
	if base.F64_gt(fz, fA)|base.F64_lt(fz, fA) == 1 {
		goto w
	}
e:
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(dH+-1) {
		goto aQ
	}
	az = 1
	fH = *(*float64)(unsafe.Add(a, uint32(l3)))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == az {
		f = az
		h = az
		goto f
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 37
	fJ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fJ
	v = c + l1
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1072)))
	rM = *(*float64)(unsafe.Add(a, uint32(v)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dI
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k8
	g = b + 3824
	w = b + 2880
	gI = m.G0
	e = gI - 48
	m.G0 = e
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bR == 6 {
		goto aR
	}
	if bR != 33 {
		goto aS
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = la
	Fn8721(m, e+32, e+16)
	a = m.M
	lb = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = lc
	Fn8779(m, g, e)
	a = m.M
y:
	m.G0 = e + 48
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if 1 < uint64(dJ+-1) {
		goto aT
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	fL = float64(0)
	if base.F64_gt(fK, fL)|base.F64_lt(fK, fL) == 1 {
		goto z
	}
A:
	Fn10017(m, 42, 243456)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
aH:
	n = base.I32_trunc_sat_f64_u(rE)
	goto aI
u:
	jN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = jO
	Fn9162(m, b+6208, b+3440, 245536, 3280920)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto aK
aL:
	p = base.I32_trunc_sat_f64_u(rG)
	goto aM
v:
	jV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = jW
	Fn9162(m, b+6208, b+3408, 267832, 3281064)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto aO
aU:
	Fn10017(m, 42, 96824)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 6224
	return
w:
	bI = 0
	rI = *(*float64)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j1 == 7 {
		goto aV
	}
	r = bI
aW:
	if r == 0 {
		s = bI
		goto aX
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = gp
aX:
	if s == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[45])))
	if int32(uint32(ax)>>16) != s {
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bJ = c + gq
	bK = ax & 65535
	bL = bK << 3
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = j2
	rJ = *(*float64)(unsafe.Add(a, uint32(bJ+bL+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rJ
aY:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dD
	Fn10157(m, b+6208, b+3312, 267640, 3281208)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = a3
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = j5
	if 1 < uint64(a3+-1) {
		goto aZ
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) != 1 {
		goto e
	}
a0:
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = j9
	Fn9907(m, b+6208, b+3280)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = kb
	bM = 0
	rK = *(*float64)(unsafe.Add(a, uint32(l2)))
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kc == 7 {
		goto a1
	}
	t = bM
a2:
	if t == 0 {
		u = bM
		goto a3
	}
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = gv
a3:
	if u == 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[46])))
	if int32(uint32(ay)>>16) != u {
		goto C
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bN = c + gw
	bO = ay & 65535
	bP = bO << 3
	kd = int64(*(*uint8)(unsafe.Add(a, uint32(bN+bO+bP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = kd
	rL = *(*float64)(unsafe.Add(a, uint32(bN+bP+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rL
a4:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a4
	kg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kj
	Fn9870(m, b+4048, b+3248, b+3232, b+3216)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(dF+-1) {
		goto a5
	}
	fD = *(*float64)(unsafe.Add(a, uint32(l4)))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto D
	}
n:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k5
	goto h
aP:
	if dC == 0 {
		goto e
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j0
	gn = Fn10003(m, b+3344)
	a = m.M
	if gn == 0 {
		goto e
	}
	goto w
aV:
	r = base.I32_trunc_sat_f64_u(rI)
	goto aW
B:
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = j4
	Fn9162(m, b+6208, b+3328, 268136, 3281136)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto aY
aZ:
	if a3 == 0 {
		goto e
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j7
	gt = Fn10003(m, b+3296)
	a = m.M
	if gt == 0 {
		goto e
	}
	goto a0
a1:
	t = base.I32_trunc_sat_f64_u(rK)
	goto a2
C:
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kf
	Fn9162(m, b+6208, b+3264, 289864, 3281280)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto a4
D:
	gA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gA != 6 {
		goto a6
	}
	km = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kn
	Fn8778(m, b+3840, b+3088)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if 1 < uint64(dG+-1) {
		goto a7
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) == 1 {
		goto E
	}
F:
	kQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l2)))
	kW = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kV
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kZ
	Fn9876(m, b+4032, b+2960, b+2944, b+2928, b+2912)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
a8:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = k1
a9:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = k3
	goto n
a5:
	if dF == 0 {
		goto n
	}
	kk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kl
	gz = Fn10003(m, b+3200)
	a = m.M
	if gz == 0 {
		goto n
	}
	goto D
a6:
	kE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kF
	Fn10157(m, b+3968, b+3184, 96720, 6203616)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kP
	Fn9933(m, b+4064, b+3168, b+3152, b+3136, b+3120, b+3104)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto a9
E:
	kq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = kt
	Fn10157(m, b+4000, b+3056, 96720, 3281352)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kD
	Fn9933(m, b+4032, b+3040, b+3024, b+3008, b+2992, b+2976)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto a8
a7:
	if dG == 0 {
		goto F
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kp
	gB = Fn10003(m, b+3072)
	a = m.M
	if gB == 0 {
		goto F
	}
	goto E
f:
	b4 = 0
	rT = *(*float64)(unsafe.Add(a, uint32(l2)))
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lC == 7 {
		goto ba
	}
	B = b4
bb:
	if B == 0 {
		C = b4
		goto bc
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = g1
bc:
	if C == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[47])))
	if int32(uint32(aC)>>16) != C {
		goto G
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	b5 = c + g2
	b6 = aC & 65535
	b7 = b6 << 3
	lD = int64(*(*uint8)(unsafe.Add(a, uint32(b5+b6+b7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = lD
	rU = *(*float64)(unsafe.Add(a, uint32(b5+b7+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rU
bd:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a8
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = lG
	if a8 == 0 {
		goto H
	}
	if a8 != 7 {
		goto be
	}
	rV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.I32_trunc_sat_f64_u(rV) == 0 {
		goto H
	}
be:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = lI
	Fn10157(m, b+6208, b+2576, 97528, 3281856)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = i
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = lJ
	j = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if i != 1 {
		goto bf
	}
	if base.F64_eq(j, float64(10)) != 0 {
		goto i
	}
	if base.F64_ge(j, float64(93)) == 0 {
		goto j
	}
	if base.F64_le(j, float64(134)) != 0 {
		goto i
	}
j:
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = l9
	cg = 0
	r0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ma = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ma == 7 {
		goto bg
	}
	H = cg
bh:
	if H == 0 {
		I = cg
		goto bi
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = hi
bi:
	if I == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[48])))
	if int32(uint32(aF)>>16) != I {
		goto I
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	ch = c + hj
	ci = aF & 65535
	cj = ci << 3
	mb = int64(*(*uint8)(unsafe.Add(a, uint32(ch+ci+cj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = mb
	r1 = *(*float64)(unsafe.Add(a, uint32(ch+cj+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r1
bj:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ba
	me = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = mh
	Fn9870(m, b+3952, b+2400, b+2384, b+2368)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(d2+-1) {
		goto bk
	}
	fO = *(*float64)(unsafe.Add(a, uint32(l4)))
	fP = float64(0)
	if base.F64_gt(fO, fP)|base.F64_lt(fO, fP) == 1 {
		goto J
	}
o:
	ck = 0
	r2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m4 == 7 {
		goto bl
	}
	J = ck
bm:
	if J == 0 {
		K = ck
		goto bn
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = hw
bn:
	if K == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[49])))
	if int32(uint32(aG)>>16) != K {
		goto K
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	cl = c + hx
	cm = aG & 65535
	cn = cm << 3
	m5 = int64(*(*uint8)(unsafe.Add(a, uint32(cl+cm+cn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = m5
	r3 = *(*float64)(unsafe.Add(a, uint32(cl+cn+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r3
bo:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d6
	Fn10157(m, b+6208, b+2032, 97528, 3282432)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d8
	Fn5573(m, b+6208, b+2016)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if 1 < uint64(ea+-1) {
		goto bp
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	fT = float64(0)
	if base.F64_gt(fS, fT)|base.F64_lt(fS, fT) == 1 {
		goto L
	}
d:
	if h != 0 {
		goto M
	}
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = nw
	cx = 0
	r8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	nx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nx == 7 {
		goto bq
	}
	Q = cx
br:
	if Q == 0 {
		R = cx
		goto bs
	}
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = hP
bs:
	if R == 0 {
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[50])))
	if int32(uint32(aK)>>16) != R {
		goto N
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	cy = c + hQ
	cz = aK & 65535
	cA = cz << 3
	ny = int64(*(*uint8)(unsafe.Add(a, uint32(cy+cz+cA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ny
	r9 = *(*float64)(unsafe.Add(a, uint32(cy+cA+aK&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r9
bt:
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = be
	en = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = en
	eo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eo
	Fn9876(m, b+6208, b+576, b+560, b+544, b+528)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if f != 0 {
		goto M
	}
	cB = 0
	sa = *(*float64)(unsafe.Add(a, uint32(l2)))
	nF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nF == 7 {
		goto bu
	}
	S = cB
bv:
	if S == 0 {
		T = cB
		goto bw
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = hT
bw:
	if T == 0 {
		goto O
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[51])))
	if int32(uint32(aL)>>16) != T {
		goto O
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	cC = c + hU
	cD = aL & 65535
	cE = cD << 3
	nG = int64(*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nG
	sb = *(*float64)(unsafe.Add(a, uint32(cC+cE+aL&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sb
bx:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ep
	Fn10157(m, b+6208, b+496, 214584, 3285240)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = er
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nK
	Fn9881(m, b+6208, b+480, b+464)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
M:
	et = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	if 1 < uint64(et+-1) {
		goto by
	}
	fY = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	fZ = float64(0)
	if base.F64_gt(fY, fZ)|base.F64_lt(fY, fZ) == 1 {
		goto P
	}
c:
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oR
	goto h
aQ:
	if dH == 0 {
		goto x
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = k7
	gH = Fn10003(m, b+2896)
	a = m.M
	if gH == 0 {
		goto x
	}
	bQ = 1
	f = bQ
	h = bQ
	goto f
aR:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	gJ = *(*int32)(unsafe.Add(a, _consts[11]))
	rN = *(*float64)(unsafe.Add(a, uint32(w)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+base.I32_trunc_sat_f64_u(rN))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(gL)>>4) & 1)
	goto y
aS:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto y
z:
	Fn9120(m, b+4064, 8)
	a = m.M
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lg
	Fn10157(m, b+4032, b+2848, 376, 3281424)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lk
	Fn9306(m, b+6208, b+2832, b+2816)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = -2251799813685248
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dL
	ll = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dL
	bS = 0
	Fn9895(m, l3, b+2800, b+2784, b+2768, bS, b+3816)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	rO = *(*float64)(unsafe.Add(a, uint32(l2)))
	ln = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ln == 7 {
		goto bz
	}
	x = 0
bA:
	if x == 0 {
		y = bS
		goto bB
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = gQ
bB:
	if y == 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[53])))
	if int32(uint32(aA)>>16) != y {
		goto Q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bT = c + gR
	bU = aA & 65535
	bV = bU << 3
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = lo
	rP = *(*float64)(unsafe.Add(a, uint32(bT+bV+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rP
bC:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dM
	Fn10157(m, b+6208, b+2736, 267360, 3281568)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dO
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ls
	Fn9881(m, b+3800, b+2720, b+2704)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	if 1 < uint64(dQ+-1) {
		goto bD
	}
	bW = 1
	fM = *(*float64)(unsafe.Add(a, uint32(b)+3800))
	fN = float64(0)
	if base.F64_gt(fM, fN)|base.F64_lt(fM, fN) == bW {
		goto R
	}
	b3 = bW
bE:
	f = b3
	h = 0
	goto f
aT:
	if dJ == 0 {
		goto A
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = le
	gM = Fn10003(m, b+2864)
	a = m.M
	if gM == 0 {
		goto A
	}
	goto z
bz:
	x = base.I32_trunc_sat_f64_u(rO)
	goto bA
Q:
	lp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = lq
	Fn9162(m, b+6208, b+2752, 268152, 3281496)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto bC
R:
	bZ = 0
	rQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	lv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lv == 7 {
		goto bF
	}
	z = bZ
bG:
	if z == 0 {
		A = bZ
		goto bH
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = gW
bH:
	if A == 0 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[54])))
	if int32(uint32(aB)>>16) != A {
		goto S
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	b0 = c + gX
	b1 = aB & 65535
	b2 = b1 << 3
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = lw
	rR = *(*float64)(unsafe.Add(a, uint32(b0+b2+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rR
bI:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a6
	Fn10157(m, b+4016, b+2656, 214544, 3281712)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = dS
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1088)))
	rS = *(*float64)(unsafe.Add(a, uint32(v)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dR
	lz = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dT
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = lB
	Fn9870(m, b+6208, b+2640, b+2624, b+2608)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	b3 = 0
	goto bE
bD:
	bX = 0
	bY = 1
	if dQ == 0 {
		f = bY
		h = bX
		goto f
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = lu
	gV = Fn10003(m, b+2688)
	a = m.M
	if gV == 0 {
		f = bY
		h = bX
		goto f
	}
	goto R
bF:
	z = base.I32_trunc_sat_f64_u(rQ)
	goto bG
S:
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ly
	Fn9162(m, b+6208, b+2672, 268152, 3281640)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto bI
ba:
	B = base.I32_trunc_sat_f64_u(rT)
	goto bb
G:
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = lF
	Fn9162(m, b+6208, b+2592, 245536, 3281784)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto bd
T:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = m3
	goto o
U:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = m1
	goto T
p:
	mO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mX
	Fn9876(m, b+6208, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mZ
	goto U
bJ:
	Fn10017(m, 42, 96824)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96968)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b8 = 0
	rW = *(*float64)(unsafe.Add(a, uint32(l2)))
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lN == 7 {
		goto bK
	}
	D = b8
bL:
	if D == 0 {
		E = b8
		goto bM
	}
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = g9
bM:
	if E == 0 {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[55])))
	if int32(uint32(aD)>>16) != E {
		goto V
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	b9 = c + ha
	ca = aD & 65535
	cb = ca << 3
	lO = int64(*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = lO
	rX = *(*float64)(unsafe.Add(a, uint32(b9+cb+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rX
bN:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = dY
	cc = 0
	rY = *(*float64)(unsafe.Add(a, uint32(l2)))
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lR == 7 {
		goto bO
	}
	F = cc
bP:
	if F == 0 {
		G = cc
		goto bQ
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = hc
bQ:
	if G == 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[56])))
	if int32(uint32(aE)>>16) != G {
		goto W
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	cd = c + hd
	ce = aE & 65535
	cf = ce << 3
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(cd+ce+cf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = lS
	rZ = *(*float64)(unsafe.Add(a, uint32(cd+cf+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = rZ
bR:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d0
	Fn10157(m, b+6208, b+2464, 128016, 3282072)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = lW
	hg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if hg == 0 {
		goto bJ
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = l5
	Fn9166(m, b+6208, b+2448, 262992, b+2432, 3282144, 1)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = l7
	goto j
bf:
	if base.I32_wrap_i64(i) != 1 {
		goto bS
	}
	if base.I32_trunc_sat_f64_u(j) == 10 {
		goto i
	}
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i
	dU = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dU
	dV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dV
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dU
	g5 = Fn10149(m, b+2560, b+2544)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if 2 <= uint32(g5) {
		goto j
	}
	dW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dW
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = lM
	dX = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dW
	g7 = Fn10149(m, b+2528, b+2512)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if 0 < g7 {
		goto j
	}
	goto i
bK:
	D = base.I32_trunc_sat_f64_u(rW)
	goto bL
V:
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = lQ
	Fn9162(m, b+6208, b+2496, 245536, 3281928)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto bN
bO:
	F = base.I32_trunc_sat_f64_u(rY)
	goto bP
W:
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lU
	Fn9162(m, b+6208, b+2480, 245536, 3282000)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto bR
bg:
	H = base.I32_trunc_sat_f64_u(r0)
	goto bh
I:
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = md
	Fn9162(m, b+6208, b+2416, 289880, 3282216)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto bj
J:
	hn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hn != 6 {
		goto bT
	}
	mk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ml
	Fn8778(m, b+3784, b+2240)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	if 1 < uint64(d3+-1) {
		goto bU
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+3784))
	fR = float64(0)
	if base.F64_gt(fQ, fR)|base.F64_lt(fQ, fR) == 1 {
		goto X
	}
	goto p
bk:
	if d2 == 0 {
		goto o
	}
	mi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = mj
	hm = Fn10003(m, b+2352)
	a = m.M
	if hm == 0 {
		goto o
	}
	goto J
bT:
	mC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = mF
	Fn10157(m, b+3968, b+2336, 96720, 6203688)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d5
	mG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = mN
	Fn9933(m, b+4112, b+2320, b+2304, b+2288, b+2272, b+2256)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto T
X:
	mo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = mr
	Fn10157(m, b+6208, b+2208, 96720, 3282288)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bc
	ms = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = mz
	Fn9933(m, b+6208, b+2192, b+2176, b+2160, b+2144, b+2128)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mB
	goto U
bU:
	if d3 == 0 {
		goto p
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = mn
	ho = Fn10003(m, b+2224)
	a = m.M
	if ho == 0 {
		goto p
	}
	goto X
bl:
	J = base.I32_trunc_sat_f64_u(r2)
	goto bm
K:
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = m7
	Fn9162(m, b+6208, b+2048, 245536, 3282360)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto bo
b:
	oS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = oT
	c0 = 0
	so = *(*float64)(unsafe.Add(a, uint32(l2)))
	oU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oU == 7 {
		goto bV
	}
	ae = c0
bW:
	if ae == 0 {
		af = c0
		goto bX
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = iu
bX:
	if af == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+af<<2&28)+uint32(_consts[59])))
	if int32(uint32(aS)>>16) != af {
		goto Y
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	c1 = c + iv
	c2 = aS & 65535
	c3 = c2 << 3
	oV = int64(*(*uint8)(unsafe.Add(a, uint32(c1+c2+c3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oV
	sp = *(*float64)(unsafe.Add(a, uint32(c1+c3+aS&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sp
bY:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bm
	oY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = o1
	Fn9870(m, b+3936, b+1776, b+1760, b+1744)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	c4 = 0
	sq = *(*float64)(unsafe.Add(a, uint32(l2)))
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o2 == 7 {
		goto bZ
	}
	ag = c4
b0:
	if ag == 0 {
		ah = c4
		goto b1
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(c+ag)+6)))
	ah = iy
b1:
	if ah == 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+ah<<2&28)+uint32(_consts[60])))
	if int32(uint32(aT)>>16) != ah {
		goto Z
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c+ag)+12))
	c5 = c + iz
	c6 = aT & 65535
	c7 = c6 << 3
	o3 = int64(*(*uint8)(unsafe.Add(a, uint32(c5+c6+c7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o3
	sr = *(*float64)(unsafe.Add(a, uint32(c5+c7+aT&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sr
b2:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eL
	Fn10157(m, b+6208, b+1712, 3152, 3283008)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eN
	iC = *(*int32)(unsafe.Add(a, uint32(b)+3944))
	if iC == 0 {
		goto b3
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = o9
	Fn9166(m, b+6208, b+1696, 131160, b+1680, 3283080, 1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = pb
	eP = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = eP
	eQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = eQ
	pc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = pd
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eQ
	Fn9906(m, b+3736, b+1664, b+1648)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	if 1 < uint64(eR+-1) {
		goto b4
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+3736))
	gb = float64(0)
	if base.F64_gt(ga, gb)|base.F64_lt(ga, gb) == 1 {
		goto aa
	}
ab:
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qJ
	Fn9166(m, b+6208, b+976, 127160, b+960, 3284592, 1)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qL
g:
	qM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qN
	Fn9907(m, b+6208, b+944)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	qO = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = qP
	dg = 0
	sI = *(*float64)(unsafe.Add(a, uint32(l2)))
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qQ == 7 {
		goto b5
	}
	am = dg
b6:
	if am == 0 {
		an = dg
		goto b7
	}
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(c+am)+6)))
	an = jp
b7:
	if an == 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+an<<2&28)+uint32(_consts[61])))
	if int32(uint32(aW)>>16) != an {
		goto ac
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c+am)+12))
	dh = c + jq
	di = aW & 65535
	dj = di << 3
	qR = int64(*(*uint8)(unsafe.Add(a, uint32(dh+di+dj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qR
	sJ = *(*float64)(unsafe.Add(a, uint32(dh+dj+aW&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sJ
b8:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fg
	qU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qV
	Fn9881(m, b+6208, b+912, b+896)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = qX
	jt = *(*int32)(unsafe.Add(a, uint32(b)+4072))
	if jt == 0 {
		goto aU
	}
	qY = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q1
	Fn9166(m, b+4000, b+880, 131176, b+864, 3284736, 1)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if f != 0 {
		goto b9
	}
	dk = 0
	sK = *(*float64)(unsafe.Add(a, uint32(l2)))
	q2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q2 == 7 {
		goto ca
	}
	ao = dk
cb:
	if ao == 0 {
		ap = dk
		goto cc
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(c+ao)+6)))
	ap = jv
cc:
	if ap == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+ap<<2&28)+uint32(_consts[62])))
	if int32(uint32(aX)>>16) != ap {
		goto ad
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c+ao)+12))
	dl = c + jw
	dm = aX & 65535
	dn = dm << 3
	q3 = int64(*(*uint8)(unsafe.Add(a, uint32(dl+dm+dn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = q3
	sL = *(*float64)(unsafe.Add(a, uint32(dl+dn+aX&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sL
cd:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fi
	Fn10157(m, b+6208, b+832, 214584, 3284880)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fk
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q7
	Fn9881(m, b+6208, b+816, b+800)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
b9:
	q8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = q9
	do = 0
	sM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ra = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ra == 7 {
		goto ce
	}
	aq = do
cf:
	if aq == 0 {
		ar = do
		goto cg
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(c+aq)+6)))
	ar = jA
cg:
	if ar == 0 {
		goto ae
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+ar<<2&28)+uint32(_consts[63])))
	if int32(uint32(aY)>>16) != ar {
		goto ae
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c+aq)+12))
	dp = c + jB
	dq = aY & 65535
	dr = dq << 3
	rb = int64(*(*uint8)(unsafe.Add(a, uint32(dp+dq+dr&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rb
	sN = *(*float64)(unsafe.Add(a, uint32(dp+dr+aY&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sN
ch:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fm
	re = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = rf
	ds = 0
	sO = *(*float64)(unsafe.Add(a, uint32(l2)))
	rg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if rg == 7 {
		goto ci
	}
	as = ds
cj:
	if as == 0 {
		at = ds
		goto ck
	}
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(c+as)+6)))
	at = jD
ck:
	if at == 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+at<<2&28)+uint32(_consts[64])))
	if int32(uint32(aZ)>>16) != at {
		goto af
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c+as)+12))
	dt = c + jE
	du = aZ & 65535
	dv = du << 3
	rh = int64(*(*uint8)(unsafe.Add(a, uint32(dt+du+dv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rh
	sP = *(*float64)(unsafe.Add(a, uint32(dt+dv+aZ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sP
cl:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = bx
	fo = 4681464874616750080
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fo
	fp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	rk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fp
	Fn9876(m, b+3888, b+752, b+736, b+720, b+704)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rp
	dw = Fn10129(m, b+688, 289912, 3)
	a = m.M
	if dw != 0 {
		a0 = dw
		goto ag
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rr
	dx = Fn10129(m, b+672, 289920, 3)
	a = m.M
	if dx != 0 {
		a0 = dx
		goto ag
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rt
	jH = Fn10129(m, b+656, 289928, 3)
	a = m.M
	a0 = jH
ag:
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = fq
	k = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	fs = fr + -1
	if 3 < uint64(fs) {
		goto q
	}
	switch base.I32_wrap_i64(fs) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cm
	}
	ft = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ft) {
		goto cn
	}
	fu = ft
co:
	by = fu
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = by
	l = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	fw = fv + -1
	if 3 < uint64(fw) {
		goto r
	}
	switch base.I32_wrap_i64(fw) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cp
	}
	fx = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(fx) {
		goto cq
	}
	fy = fx
cr:
	bz = fy
ai:
	au = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = base.I64_extend_i32_u(a0) | -2234207627640832
	rw = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rz = *(*int64)(unsafe.Add(a, uint32(l2)))
	rA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ry
	Fn9895(m, b+6208, b+640, b+624, b+608, 7, b+3552)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rD
	goto h
L:
	eb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = eb
	ec = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ec
	na = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eb
	Fn9906(m, b+3768, b+1984, b+1968)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	if 1 < uint64(ed+-1) {
		goto cs
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+3768))
	fV = float64(0)
	if base.F64_gt(fU, fV)|base.F64_lt(fU, fV) == 1 {
		goto aj
	}
	goto b
bp:
	if ea == 0 {
		goto d
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = m9
	hB = Fn10003(m, b+2000)
	a = m.M
	if hB == 0 {
		goto d
	}
	goto L
aj:
	co = 0
	r4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ne = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ne == 7 {
		goto ct
	}
	L = co
cu:
	if L == 0 {
		N = co
		goto cv
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = hE
cv:
	if N == 0 {
		goto ak
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[65])))
	if int32(uint32(aH)>>16) != N {
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	cp = c + hF
	cq = aH & 65535
	cr = cq << 3
	nf = int64(*(*uint8)(unsafe.Add(a, uint32(cp+cq+cr&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nf
	r5 = *(*float64)(unsafe.Add(a, uint32(cp+cr+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r5
cw:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
	Fn10157(m, b+6208, b+1920, 245768, 3282576)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eg
	Fn10157(m, b+6208, b+1904, 45288, 3282648)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ei
	cs = 0
	r6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ni == 7 {
		goto cx
	}
	O = cs
cy:
	if O == 0 {
		P = cs
		goto cz
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = hJ
cz:
	if P == 0 {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[66])))
	if int32(uint32(aI)>>16) != P {
		goto al
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	ct = c + hK
	cu = aI & 65535
	cv = cu << 3
	nj = int64(*(*uint8)(unsafe.Add(a, uint32(ct+cu+cv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nj
	r7 = *(*float64)(unsafe.Add(a, uint32(ct+cv+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r7
cA:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ek
	Fn10157(m, b+6208, b+1872, 263088, 3282792)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bd
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = nm
	fW = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	fX = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	em = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if em != 1 {
		goto cB
	}
	if bd != 1 {
		goto b
	}
	if base.F64_ne(fW, fX) != 0 {
		goto b
	}
	goto d
cs:
	if ed == 0 {
		goto b
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = nd
	hD = Fn10003(m, b+1952)
	a = m.M
	if hD == 0 {
		goto b
	}
	goto aj
ct:
	L = base.I32_trunc_sat_f64_u(r4)
	goto cu
ak:
	ng = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nh
	Fn9162(m, b+6208, b+1936, 245536, 3282504)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto cw
cx:
	O = base.I32_trunc_sat_f64_u(r6)
	goto cy
al:
	nk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = nl
	Fn9162(m, b+6208, b+1888, 245536, 3282720)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto cA
cB:
	cw = base.I32_wrap_i64(bd)
	aJ = base.I32_wrap_i64(em)
	if aJ&-129 != 67 {
		goto cC
	}
	if cw&-129 == 67 {
		goto cD
	}
cC:
	if aJ != cw {
		goto b
	}
	if aJ != 4 {
		goto cE
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = nq
	hN = Fn10146(m, b+1856, b+1840)
	a = m.M
	if hN != 0 {
		goto b
	}
	goto d
cE:
	if base.I32_trunc_sat_f64_u(fW) != base.I32_trunc_sat_f64_u(fX) {
		goto b
	}
	goto d
cD:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = nu
	hO = Fn10130(m, b+1824, b+1808)
	a = m.M
	if hO != 0 {
		goto d
	}
	goto b
bq:
	Q = base.I32_trunc_sat_f64_u(r8)
	goto br
N:
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nA
	Fn9162(m, b+6208, b+592, 268664, 3285096)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto bt
bu:
	S = base.I32_trunc_sat_f64_u(sa)
	goto bv
O:
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nI
	Fn9162(m, b+6208, b+512, 268152, 3285168)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto bx
P:
	cF = 0
	sc = *(*float64)(unsafe.Add(a, uint32(l2)))
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nN == 7 {
		goto cF
	}
	U = cF
cG:
	if U == 0 {
		V = cF
		goto cH
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = hZ
cH:
	if V == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[67])))
	if int32(uint32(aM)>>16) != V {
		goto am
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cG = c + h0
	cH = aM & 65535
	cI = cH << 3
	nO = int64(*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nO
	sd = *(*float64)(unsafe.Add(a, uint32(cG+cI+aM&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sd
cI:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bg
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = nR
	if bg == 0 {
		goto an
	}
	if bg != 7 {
		goto cJ
	}
	se = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if base.I32_trunc_sat_f64_u(se) == 0 {
		goto an
	}
cJ:
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nT
	Fn10157(m, b+6208, b+416, 97528, 3285384)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eu
	nU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = nV
	cJ = 0
	sf = *(*float64)(unsafe.Add(a, uint32(l2)))
	nW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nW == 7 {
		goto cK
	}
	W = cJ
cL:
	if W == 0 {
		X = cJ
		goto cM
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = h3
cM:
	if X == 0 {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[68])))
	if int32(uint32(aN)>>16) != X {
		goto ao
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cK = c + h4
	cL = aN & 65535
	cM = cL << 3
	nX = int64(*(*uint8)(unsafe.Add(a, uint32(cK+cL+cM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = nX
	sg = *(*float64)(unsafe.Add(a, uint32(cK+cM+aN&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sg
cN:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bh
	ew = 4688724675017048064
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ew
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	n0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n0
	Fn9870(m, b+3520, b+384, b+368, b+352)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if 1 < uint64(ey+-1) {
		goto cO
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	f1 = float64(0)
	if base.F64_gt(f0, f1)|base.F64_lt(f0, f1) == 1 {
		goto ap
	}
aq:
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n9
	Fn5572(m, b+6208, l1, b+304)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bj
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oa
	if 1 < uint64(bj+-1) {
		goto cP
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	f3 = float64(0)
	if base.F64_gt(f2, f3)|base.F64_lt(f2, f3) == 1 {
		goto ar
	}
s:
	oh = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = oi
cQ:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if 1 < uint64(eC+-1) {
		goto cR
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	f7 = float64(0)
	if base.F64_gt(f6, f7)|base.F64_lt(f6, f7) != 1 {
		goto c
	}
cS:
	cN = 0
	sh = *(*float64)(unsafe.Add(a, uint32(l2)))
	ol = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ol == 7 {
		goto cT
	}
	Y = cN
cU:
	if Y == 0 {
		Z = cN
		goto cV
	}
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = ig
cV:
	if Z == 0 {
		goto as
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[69])))
	if int32(uint32(aP)>>16) != Z {
		goto as
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cO = c + ih
	cP = aP & 65535
	cQ = cP << 3
	om = int64(*(*uint8)(unsafe.Add(a, uint32(cO+cP+cQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = om
	si = *(*float64)(unsafe.Add(a, uint32(cO+cQ+aP&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = si
cW:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eD
	op = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oq
	Fn9881(m, b+3456, b+192, b+176)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if 1 < uint64(eF+-1) {
		goto cX
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	f9 = float64(0)
	if base.F64_gt(f8, f9)|base.F64_lt(f8, f9) == 1 {
		goto c
	}
at:
	ot = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ou
	cR = 0
	sj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ov == 7 {
		goto cY
	}
	aa = cR
cZ:
	if aa == 0 {
		ab = cR
		goto c0
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = il
c0:
	if ab == 0 {
		goto au
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[70])))
	if int32(uint32(aQ)>>16) != ab {
		goto au
	}
	im = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cS = c + im
	cT = aQ & 65535
	cU = cT << 3
	ow = int64(*(*uint8)(unsafe.Add(a, uint32(cS+cT+cU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ow
	sk = *(*float64)(unsafe.Add(a, uint32(cS+cU+aQ&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sk
c1:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eH
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(l1)
	cV = c + l1
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(cV)+144)))
	sl = *(*float64)(unsafe.Add(a, uint32(cV)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = sl
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eI
	oz = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oz
	Fn10157(m, b+6208, b+128, 238472, 3285672)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = eK
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oC
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oF
	Fn9876(m, b+6208, b+112, b+96, b+80, b+64)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = oH
	cW = 0
	sm = *(*float64)(unsafe.Add(a, uint32(l2)))
	oI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oI == 7 {
		goto c2
	}
	ac = cW
c3:
	if ac == 0 {
		ad = cW
		goto c4
	}
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = iq
c4:
	if ad == 0 {
		goto av
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+ad<<2&28)+uint32(_consts[71])))
	if int32(uint32(aR)>>16) != ad {
		goto av
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	cX = c + ir
	cY = aR & 65535
	cZ = cY << 3
	oJ = int64(*(*uint8)(unsafe.Add(a, uint32(cX+cY+cZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oJ
	sn = *(*float64)(unsafe.Add(a, uint32(cX+cZ+aR&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sn
c5:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	oM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oP
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto h
by:
	if et == 0 {
		goto c
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nM
	hY = Fn10003(m, b+448)
	a = m.M
	if hY == 0 {
		goto c
	}
	goto P
cF:
	U = base.I32_trunc_sat_f64_u(sc)
	goto cG
am:
	nP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nQ
	Fn9162(m, b+6208, b+432, 245536, 3285312)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto cI
an:
	Fn10017(m, 42, 96968)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	W = base.I32_trunc_sat_f64_u(sf)
	goto cL
ao:
	nY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nZ
	Fn9162(m, b+6208, b+400, 245184, 3285456)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto cN
ap:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n5
	Fn5572(m, b+6208, l1, b+320)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = n7
	goto cQ
cO:
	if ey == 0 {
		goto aq
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n3
	h7 = Fn10003(m, b+336)
	a = m.M
	if h7 == 0 {
		goto aq
	}
	goto ap
ar:
	ez = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ez
	eA = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = eA
	od = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ez
	Fn9906(m, b+3488, b+272, b+256)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if 1 < uint64(eB+-1) {
		goto c6
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	f5 = float64(0)
	aO = base.F64_gt(f4, f5) | base.F64_lt(f4, f5) ^ 1
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(aO)
	goto s
cP:
	if bj == 0 {
		goto s
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oc
	ib = Fn10003(m, b+288)
	a = m.M
	if ib == 0 {
		goto s
	}
	goto ar
c6:
	if base.B2i32(eB == 0) != 0 {
		aO = 1
		goto aw
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = og
	id = Fn10003(m, b+240)
	a = m.M
	aO = base.B2i32(id == 0)
	goto aw
cR:
	if eC == 0 {
		goto c
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ok
	ie = Fn10003(m, b+224)
	a = m.M
	if ie == 0 {
		goto c
	}
	goto cS
cT:
	Y = base.I32_trunc_sat_f64_u(sh)
	goto cU
as:
	on = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oo
	Fn9162(m, b+6208, b+208, 289952, 3285528)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto cW
cX:
	if eF == 0 {
		goto at
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = os
	ik = Fn10003(m, b+160)
	a = m.M
	if ik != 0 {
		goto c
	}
	goto at
cY:
	aa = base.I32_trunc_sat_f64_u(sj)
	goto cZ
au:
	ox = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oy
	Fn9162(m, b+6208, b+144, 266560, 3285600)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto c1
c2:
	ac = base.I32_trunc_sat_f64_u(sm)
	goto c3
av:
	oK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oL
	Fn9162(m, b+6208, b+48, 289864, 3285744)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto c5
bV:
	ae = base.I32_trunc_sat_f64_u(so)
	goto bW
Y:
	oW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = oX
	Fn9162(m, b+6208, b+1792, 269176, 3282864)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto bY
bZ:
	ag = base.I32_trunc_sat_f64_u(sq)
	goto b0
Z:
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = o5
	Fn9162(m, b+6208, b+1728, 245536, 3282936)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto b2
c7:
	Fn10017(m, 42, 96824)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	Fn10017(m, 42, 96824)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn10017(m, 42, 96824)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn10017(m, 42, 96824)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn10017(m, 42, 96824)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	pg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ph
	c8 = 0
	ss = *(*float64)(unsafe.Add(a, uint32(l2)))
	pi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if pi == 7 {
		goto db
	}
	ai = c8
dc:
	if ai == 0 {
		aj = c8
		goto dd
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(c+ai)+6)))
	aj = iG
dd:
	if aj == 0 {
		goto ax
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+aj<<2&28)+uint32(_consts[72])))
	if int32(uint32(aU)>>16) != aj {
		goto ax
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c+ai)+12))
	c9 = c + iH
	da = aU & 65535
	db = da << 3
	pj = int64(*(*uint8)(unsafe.Add(a, uint32(c9+da+db&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = pj
	st = *(*float64)(unsafe.Add(a, uint32(c9+db+aU&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = st
de:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bo
	eS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eS
	eT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bp
	pm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eT
	po = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = pp
	Fn9876(m, b+6208, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pt
	Fn9166(m, b+6208, b+1536, 127160, b+1520, 3283224, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = px
	Fn10157(m, b+6208, b+1504, 45288, 3283296)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eU
	py = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = pz
	Fn10157(m, b+6208, b+1488, 268720, 3283368)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bq
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = pA
	if bq == 0 {
		goto k
	}
	if bq != 7 {
		goto df
	}
	su = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if base.I32_trunc_sat_f64_u(su) == 0 {
		goto k
	}
df:
	pB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pC
	Fn10157(m, b+6208, b+1472, 268720, 3283440)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eW
	Fn10157(m, b+6208, b+1456, 45288, 3283512)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = eY
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pD
	if eY != 1 {
		goto ay
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if pE != 1 {
		goto ay
	}
	sv = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	sw = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_ge(sv, sw) != 0 {
		goto az
	}
k:
	pN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = pO
	Fn10157(m, b+6208, b+1376, 268696, 3283656)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = br
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = pP
	if br == 0 {
		goto l
	}
	if br != 7 {
		goto dg
	}
	sx = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if base.I32_trunc_sat_f64_u(sx) == 0 {
		goto l
	}
dg:
	pQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = pR
	Fn10157(m, b+6208, b+1360, 268696, 3283728)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e1
	Fn10157(m, b+6208, b+1344, 45288, 3283800)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = e3
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pS
	if e3 != 1 {
		goto aA
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if pT != 1 {
		goto aA
	}
	sy = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	sz = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_ge(sy, sz) != 0 {
		goto aB
	}
l:
	p2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = p3
	Fn10157(m, b+6208, b+1264, 268744, 3283944)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bs
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = p4
	if bs == 0 {
		goto m
	}
	if bs != 7 {
		goto dh
	}
	sA = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if base.I32_trunc_sat_f64_u(sA) == 0 {
		goto m
	}
dh:
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p6
	Fn10157(m, b+6208, b+1248, 268744, 3284016)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e6
	Fn10157(m, b+6208, b+1232, 45288, 3284088)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = e8
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = p7
	if e8 != 1 {
		goto aC
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if p8 != 1 {
		goto aC
	}
	sB = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	sC = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_ge(sB, sC) != 0 {
		goto aD
	}
m:
	qr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = qs
	Fn10157(m, b+6208, b+1088, 268800, 3284304)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bv
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qt
	if bv == 0 {
		goto g
	}
	if bv != 7 {
		goto di
	}
	sF = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	if base.I32_trunc_sat_f64_u(sF) == 0 {
		goto g
	}
di:
	qu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qv
	Fn10157(m, b+6208, b+1072, 268800, 3284376)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fb
	Fn10157(m, b+6208, b+1056, 45288, 3284448)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fd
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = qw
	if fd != 1 {
		goto aE
	}
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if qx != 1 {
		goto aE
	}
	sG = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	sH = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.F64_ge(sG, sH) != 0 {
		goto aF
	}
	goto g
b4:
	if eR == 0 {
		goto ab
	}
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = pf
	iF = Fn10003(m, b+1632)
	a = m.M
	if iF == 0 {
		goto ab
	}
	goto aa
db:
	ai = base.I32_trunc_sat_f64_u(ss)
	goto dc
ax:
	pk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = pl
	Fn9162(m, b+6208, b+1616, 245352, 3283152)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto de
az:
	iR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iR == 0 {
		goto da
	}
	eZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = eZ
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = e0
	pJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	pK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pJ
	Fn9166(m, b+6208, b+1408, 268720, b+1392, 3283584, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = pM
	goto k
ay:
	pF = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pI
	iP = Fn10149(m, b+1440, b+1424)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if 1 < uint32(iP) {
		goto k
	}
	goto az
aB:
	iY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iY == 0 {
		goto c9
	}
	e4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = e4
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = e5
	pY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	pZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pY
	Fn9166(m, b+6208, b+1296, 268696, b+1280, 3283872, 1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = p1
	goto l
aA:
	pU = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = pX
	iW = Fn10149(m, b+1328, b+1312)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if 1 < uint32(iW) {
		goto l
	}
	goto aB
aD:
	qd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qe
	dc = 0
	sD = *(*float64)(unsafe.Add(a, uint32(l2)))
	qf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if qf == 7 {
		goto dj
	}
	ak = dc
dk:
	if ak == 0 {
		al = dc
		goto dl
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ak)+6)))
	al = i5
dl:
	if al == 0 {
		goto aG
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+al<<2&28)+uint32(_consts[73])))
	if int32(uint32(aV)>>16) != al {
		goto aG
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c+ak)+12))
	dd = c + i6
	de = aV & 65535
	df = de << 3
	qg = int64(*(*uint8)(unsafe.Add(a, uint32(dd+de+df&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qg
	sE = *(*float64)(unsafe.Add(a, uint32(dd+df+aV&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = sE
dm:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bu
	qj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = qm
	Fn9870(m, b+6208, b+1168, b+1152, b+1136)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i9 == 0 {
		goto c8
	}
	e9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = e9
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = fa
	qn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qn
	Fn9166(m, b+6208, b+1120, 268744, b+1104, 3284232, 1)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qq
	goto m
aC:
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = qc
	i3 = Fn10149(m, b+1216, b+1200)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if 1 < uint32(i3) {
		goto m
	}
	goto aD
dj:
	ak = base.I32_trunc_sat_f64_u(sD)
	goto dk
aG:
	qh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qi
	Fn9162(m, b+6208, b+1184, 268968, 3284160)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto dm
aF:
	jg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jg == 0 {
		goto c7
	}
	fe = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = fe
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ff
	qC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = qC
	Fn9166(m, b+6208, b+1008, 268800, b+992, 3284520, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qF
	goto g
aE:
	qy = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = qB
	je = Fn10149(m, b+1040, b+1024)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if 1 < uint32(je) {
		goto g
	}
	goto aF
b5:
	am = base.I32_trunc_sat_f64_u(sI)
	goto b6
ac:
	qS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qT
	Fn9162(m, b+6208, b+928, 279880, 3284664)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto b8
ca:
	ao = base.I32_trunc_sat_f64_u(sK)
	goto cb
ad:
	q4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q5
	Fn9162(m, b+6208, b+848, 268152, 3284808)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto cd
ce:
	aq = base.I32_trunc_sat_f64_u(sM)
	goto cf
ae:
	rc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = rd
	Fn9162(m, b+6208, b+784, 270008, 3284952)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	goto ch
ci:
	as = base.I32_trunc_sat_f64_u(sO)
	goto cj
af:
	ri = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = rj
	Fn9162(m, b+6208, b+768, 245008, 3285024)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto cl
q:
	by = fr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto ah
cm:
	if base.F64_ge(k, float64(0)) == 0 {
		goto dn
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto q
	}
dn:
	ru = Fn9997(m, k)
	a = m.M
	by = ru
	goto ah
cn:
	fu = 9221120237041090560
	goto co
r:
	bz = fv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto ai
cp:
	if base.F64_ge(l, float64(0)) == 0 {
		goto do
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto r
	}
do:
	rv = Fn9997(m, l)
	a = m.M
	bz = rv
	goto ai
cq:
	fy = 9221120237041090560
	goto cr
}
func Fn6681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var fJ, a, fK, fL, T, d, aJ, l, fM, fN, fO, fP, U, n, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, aK, fY, o, p, aL, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, aM, gf, q, r, aN int32
	var gg, gh, gi, gj, gk, gl, gm, gn, aO, aP, gp, aQ, gq, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, aR, aS, gE, aT, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, aU, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, aV, g2, s, t, aW, g3, g4, aX, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, aY, hg, k, hh, hi, hj, hk int32
	var hl, hm, hn, aZ, ho, a0, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, a1, hD, a2, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, a3, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, a4 int32
	var h1, u, v, a5, h2, h3, a6, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, a7, ig, ih, ii, ij, ik, il, im, in, a8, io, a9, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, ba, iD, bb, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, bc, iR, w, x int32
	var bd, iS, iT, iU, be, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, bf, i7, i8, i9, ja, jb, jc, jd, je, bg, jf, y, z, bh, jg int32
	var jh, ji, jj, jk int32
	var c, bi, bj, bk, bl, bm, bn, jl, jm, jn, jo, bo, jp, jq, jr, js int64
	var jt, bp, bq, br, bs, ju, jv, jw, jx, jy, jz, jA, jB, jC, bt, bu int64
	var bv, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var bw, bx, by, jS, jT, jU, jV, bz, jW, jX, jY, jZ, j0, bA, bB, bC int64
	var bD, j1, j2, j3, j4, bE, bF, j5, j6, j7, j8, j9, ka, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, bG, bH, V, kl, km, kn, ko, kp, kq int64
	var kr, ks, kt, ku, bI, bJ, bK, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var bL, bM, bN, kE, kF, kG, kH, kI, bO, bP, W, kJ, kK, kL, kM, kN int64
	var kO, bQ, kP, kQ, kR, kS, kT, bR, bS, bT, bU, kU, kV, kW, kX, bV int64
	var e, kY, kZ, k0, A, k1, bW, bX, bY, bZ, k2, k3, k4, k5, k6, k7 int64
	var B, k8, k9, la, lb, lc, ld, le, lf, lg, lh, b0, li, lj, b1, b2 int64
	var X, Y, lk, ll, lm, ln, lo, lp, b3, b4, b5, b6, lq, lr, ls, lt int64
	var lu, lv, lw, lx, b7, f, ly, lz, lA, C, lB, b8, b9, Z, aa, lC int64
	var lD, lE, lF, lG, lH, D, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int64
	var ca, lS, lT, cb, cc, ab, ac, lU, lV, lW, lX, lY, lZ, cd, ce, cf int64
	var cg, l3, l4, l5, l6, l7, l8, E, l9, ma, mb, mc, md, me, mf, mg int64
	var ch, ci, ad, ae, cj, ck, mh, mi, mj, mk, cl, cm, ml, mm, mn, mo int64
	var mp, mq, mr, ms, cn, mt, mu, co, cp, af, ag, cq, cr, mv, mw, mx int64
	var my, cs, ct, cu, cv, cw, cx, mz, mA, mB, mC, cy, cz, mD, mE, mF int64
	var mG, mH, mI, mJ, mK, mL, mM, mN, cA, cB, cC, mO, mP, mQ, mR, cD int64
	var mS, mT, mU, mV, mW, F, mX, mY, mZ, m0, m1, m2, m3, m4, cE, cF int64
	var cG, cH, cI, cJ, m5, m6, cK, cL, m7, m8, m9, na, nb, nc, nd, ne int64
	var cM, nf, ng, cN, cO, ah, ai, cP, cQ, nh, ni, nj, nk, cR, cS, cT int64
	var cU, nl, nm, nn, no, np, nq, cV, cW, nr, ns, nt, nu, nv, nw, nx int64
	var ny, nz, nA, nB, cX, cY, cZ, c0, c1, nC, nD, nE, nF, nG, nH, nI int64
	var nJ, c2, c3, c4, c5, nK, nL, nM, nN, c6, g, nO, nP, nQ, G, nR int64
	var c7, c8, aj, ak, nS, nT, nU, nV, nW, nX, H, nY, nZ, n0, n1, n2 int64
	var n3, n4, n5, n6, n7, c9, n8, n9, da, db, al, am, oa, ob, oc, od int64
	var oe, of, dc, dd, de, df, og, oh, oi, oj, ok, ol, om, on, oo, op int64
	var dg, h, oq, or, os, I, ot, dh, di, an, ao, ou, ov, ow, ox, oy int64
	var oz, J, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, dj, oK, oL, dk int64
	var dl, ap, aq, oM, oN, oO, oP, oQ, oR, dm, dn, do, dp, oS, oT, oU int64
	var oV, oW, oX, K, oY, oZ, o0, o1, o2, o3, o4, o5, dq, dr, ar, as int64
	var ds, dt, o6, o7, o8, o9, du, dv, pa, pb, pc, pd, pe, pf, pg, ph int64
	var dw, pi, pj, dx, dy, at, au, dz, dA, pk, pl, pm, pn, dB, dC, dD int64
	var dE, dF, dG, po, pp, pq, pr, dH, dI, ps, pt, pu, pv, pw, px, py int64
	var pz, pA, pB, pC, dJ, dK, dL, pD, pE, pF, pG, dM, pH, pI, pJ, pK int64
	var pL, L, pM, pN, pO, pP, pQ, pR, pS, pT, dN, dO, av, aw, dP, dQ int64
	var pU, pV, pW, pX, dR, dS, pY, pZ, p0, p1, p2, p3, p4, p5, dT, p6 int64
	var p7, dU, dV, ax, ay, dW, dX, p8, p9, qa, qb, dY, dZ, d0, d1, d2 int64
	var d3, qc, qd, qe, qf, d4, d5, qg, qh, qi, qj, qk, ql, qm, qn, qo int64
	var qp, qq, d6, d7, d8, d9, ea, qr, qs, qt, qu, qv, qw, qx, qy, eb int64
	var ec, ed, ee, qz, qA, qB, qC, ef, i, qD, qE, qF, N, qG, eg, eh int64
	var az, aA, qH, qI, qJ, qK, qL, qM, O, qN, qO, qP, qQ, qR, qS, qT int64
	var qU, qV, qW, ei, qX, qY, ej, ek, aB, aC, qZ, q0, q1, q2, q3, q4 int64
	var el, em, en, eo, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, ep, j int64
	var rf, rg, rh, P, ri, eq, er, aD, aE, rj, rk, rl, rm, rn, ro, Q int64
	var rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, es, rz, rA, et, eu, aF int64
	var aG, rB, rC, rD, rE, rF, rG, ev, ew, ex, ey, rH, rI, rJ, rK, rL int64
	var rM, R, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, ez int64
	var eA, eB, r0, r1, r2, r3, eC, r4, r5, r6, r7, r8, S, r9, sa, sb int64
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, eD, eE, eF, eG, eH, sm int64
	var sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, eI, eJ, eK, eL, sy int64
	var sz, eM, eN, eO, eP, eQ, sA, sB, sC, sD, sE, sF, sG, sH, sI, eR int64
	var eS, eT, sJ, sK, sL, sM, sN, eU, eV, aH, sO, sP, eW, eX, sQ, sR int64
	var sS, sT, sU, sV, sW, sX, eY, eZ, e0, e1, e2, sY, sZ, s0, s1, s2 int64
	var s3, s4, s5, s6, e3, e4, e5, s7, s8, s9, ta, tb, e6, e7, aI, tc int64
	var td, te, tf, tg, th, e8, ti, tj, tk, tl, tm, e9, fa, fb, fc, fd int64
	var fe, ff, fg, tn, to, tp, tq, fh, fi, tr, ts, tt, tu int64
	var tv, fj, tw, fk, fl, fm, tx, fn, fo, ty, fp, fq, tz, fr, fs, tA float64
	var ft, tB, fu, fv, fw, tC, fx, fy, tD, fz, fA, tE, fB, fC, tF, fD float64
	var tG, fE, fF, fG, tH, fH, fI, tI, tJ, tK float64
	fJ = m.G0
	a = fJ - 9264
	m.G0 = a
	if 33030144 <= uint32(a+7216) {
		goto o
	}
	fK = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(fK-(a+7216)) < 131073 {
		goto o
	}
	Fn8678(m, a+7216)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	T = 0
	d = *(*int32)(unsafe.Add(b, _consts[11]))
	aJ = Fn10106(m, T, 2)
	b = m.M
	l = d + aJ
	*(*int32)(unsafe.Add(b, uint32(l))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = base.F64_convert_i32_u(aJ)
	fM = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if fM == T {
		goto X
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bj
	bk = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = bk
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = bl
	Fn9303(m, a+7168, a+5056, a+5040, -378767545)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = bm
	bn = 4688349878990929920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = bm
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = jo
	Fn9870(m, l0, a+5024, a+5008, a+4992)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
Y:
	fR = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if fR == 0 {
		goto Z
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bq
	br = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = br
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = bs
	Fn9303(m, a+6928, a+4944, a+4928, -378767545)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = jx
	Fn10157(m, a+7152, a+4912, 111736, 4682472)
	b = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if jy&4294967167 != 67 {
		goto aa
	}
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = jA
ab:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = bu
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = 4687723844557864960
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = 0
	Fn10143(m, a+7120, 3, a+6848)
	b = m.M
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = jI
	Fn9870(m, a+6928, a+4880, a+4864, a+4848)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = jK
ac:
	f0 = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if f0 == 0 {
		goto ad
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bB
	bC = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150]))) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = bD
	Fn9303(m, a+6928, a+4752, a+4736, -378767545)
	b = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156]))) = j4
	Fn10157(m, a+6928, a+4720, 244576, 4682616)
	b = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157]))) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = bE
	Fn10157(m, a+7136, a+4704, 128016, 4682688)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	if j5&4294967167 != 67 {
		goto ae
	}
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = j7
af:
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = kd
	Fn10157(m, a+7104, a+4672, 244576, 4682760)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = kf
	Fn10157(m, a+7088, a+4656, 128040, 4682832)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	if kg&4294967167 != 67 {
		goto ag
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = ki
ah:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = bH
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = 4672772685443366912
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = km
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[167]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))) = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))) = 4672774884466622464
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))) = V
	Fn10143(m, a+7056, 5, a+6688)
	b = m.M
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[174]))) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[175]))) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[176]))) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[177]))) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[178]))) = ks
	Fn9870(m, a+6928, a+4624, a+4608, a+4592)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
ai:
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kT
	tv = *(*float64)(unsafe.Add(b, uint32(l0)))
	gh = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tv))+12))
	if gh == 0 {
		goto aj
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[179]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[180]))) = bR
	Fn10157(m, a+6928, a+4432, 111680, 4683192)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = bT
	kU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[181]))) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[182]))) = kV
	Fn10157(m, a+6928, a+4416, 319032, 4683264)
	b = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = kX
	gk = *(*int32)(unsafe.Add(b, _consts[183]))
	if gk != 0 {
		fj = float64(87744)
		goto ak
	}
	gl = Fn9340(m)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	fj = base.F64_convert_i32_u(gl)
ak:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[184]))) = fj
	bV = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[185]))) = bV
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[186]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[187]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[188]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[189]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[190]))) = bV
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[191]))) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[192]))) = kZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[193]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[194]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[195]))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[196]))) = e
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[197]))) = k0
	Fn9128(m, a+6928, a+4400, a+4384, a+4368, a+4352)
	b = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = A
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = k1
	if A == 0 {
		goto p
	}
	tw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	aO = base.I32_trunc_sat_f64_u(tw)
	if A != 7 {
		goto al
	}
	if aO == 0 {
		goto p
	}
al:
	aP = *(*int32)(unsafe.Add(b, _consts[16]))
	gp = Fn10113(m, aP+7265, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = base.F64_convert_i32_u(gp)
	aQ = base.I32_wrap_i64(A)
	if aQ == 81 {
		goto am
	}
	if aQ != 72 {
		goto an
	}
	gq = *(*int32)(unsafe.Add(b, uint32(d+aO)+12))
	if gq == 0 {
		goto ao
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[198]))) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[199]))) = bW
	Fn10157(m, a+7024, a+4192, 97256, 4684056)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[200]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[201]))) = bY
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[202]))) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[203]))) = k3
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[204]))) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[205]))) = k5
	Fn9870(m, a+6928, a+4176, a+4160, a+4144)
	b = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = k7
ap:
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = lf
q:
	aX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	if aX == 81 {
		goto aq
	}
	if aX != 72 {
		goto ar
	}
	tz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	g5 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tz))+12))
	if g5 == 0 {
		goto as
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = cE
	Fn10157(m, a+7008, a+3888, 97264, 4684200)
	b = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	cG = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[206]))) = cG
	cH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[207]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = cI
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = m6
	Fn9870(m, a+7040, a+3872, a+3856, a+3840)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
at:
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = nc
r:
	nx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	if nx&4294967167 != 67 {
		goto au
	}
	ny = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = nz
av:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = cY
	cZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[208]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[209]))) = 4693618876150185984
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[210]))) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[211]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[212]))) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[213]))) = 4672774884466622464
	aY = a + 6928
	Fn10143(m, aY, 3, a+6352)
	b = m.M
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c1
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = nC
	nD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = nF
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c0
	Fn9870(m, aY, a+3712, a+3696, a+3680)
	b = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = nG
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = nH
	k = aP
aw:
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = nI
	nJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = nJ
	tA = *(*float64)(unsafe.Add(b, uint32(l0)))
	hh = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tA))+12))
	if hh == 0 {
		goto ax
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c2
	Fn10157(m, a+6928, a+2912, 111680, 4684704)
	b = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c4
	nK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = nK
	nL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = nL
	Fn10157(m, a+6928, a+2896, 143416, 4684776)
	b = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = nN
	hk = *(*int32)(unsafe.Add(b, _consts[183]))
	if hk != 0 {
		ft = float64(87744)
		goto ay
	}
	hl = Fn9340(m)
	b = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ft = base.F64_convert_i32_u(hl)
ay:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[214]))) = ft
	c6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[215]))) = c6
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[216]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[217]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[218]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[219]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c6
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = nP
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = g
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = nQ
	Fn9128(m, a+6928, a+2880, a+2864, a+2848, a+2832)
	b = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = G
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = nR
	if G == 0 {
		goto s
	}
	tB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	aZ = base.I32_trunc_sat_f64_u(tB)
	if G != 7 {
		goto az
	}
	if aZ == 0 {
		goto s
	}
az:
	ho = Fn10113(m, k+7267, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = base.F64_convert_i32_u(ho)
	a0 = base.I32_wrap_i64(G)
	if a0 == 81 {
		goto aA
	}
	if a0 != 72 {
		goto aB
	}
	hp = *(*int32)(unsafe.Add(b, uint32(d+aZ)+12))
	if hp == 0 {
		goto aC
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c7
	Fn10157(m, a+6928, a+2672, 97256, 4684992)
	b = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aj
	nS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = nS
	nT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = nT
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = nV
	Fn9870(m, a+6928, a+2656, a+2640, a+2624)
	b = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = nX
aD:
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = n5
t:
	a6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	if a6 == 81 {
		goto aE
	}
	if a6 != 72 {
		goto aF
	}
	tE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	h4 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tE))+12))
	if h4 == 0 {
		goto aG
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = dN
	Fn10157(m, a+6928, a+2368, 97264, 4685136)
	b = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = av
	dP = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[220]))) = dP
	dQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[221]))) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = av
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = pV
	Fn9870(m, a+6928, a+2352, a+2336, a+2320)
	b = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = pW
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = pX
aH:
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = p2
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = p3
u:
	qm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	if qm&4294967167 != 67 {
		goto aI
	}
	qn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = qo
aJ:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = d7
	d8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[222]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[223]))) = 4693619082308616192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[224]))) = d7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[225]))) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = d8
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[226]))) = 4672774884466622464
	a7 = a + 6928
	Fn10143(m, a7, 3, a+5856)
	b = m.M
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = ea
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = qr
	qs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = qt
	qu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = qu
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = d9
	Fn9870(m, a7, a+2192, a+2176, a+2160)
	b = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = qv
	qw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = qw
aK:
	qx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = qx
	qy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = qy
	tF = *(*float64)(unsafe.Add(b, uint32(l0)))
	ih = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tF))+12))
	if ih == 0 {
		goto aL
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = eb
	Fn10157(m, a+6928, a+1392, 111680, 4685784)
	b = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = ee
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = ed
	qz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = qz
	qA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = qA
	Fn10157(m, a+6928, a+1376, 625464, 4685856)
	b = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	qB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = qB
	qC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = qC
	ik = *(*int32)(unsafe.Add(b, _consts[183]))
	if ik != 0 {
		fD = float64(87744)
		goto aM
	}
	il = Fn9340(m)
	b = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	fD = base.F64_convert_i32_u(il)
aM:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[227]))) = fD
	ef = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[228]))) = ef
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[229]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[231]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[232]))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ef
	qD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = qD
	qE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = qE
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = i
	qF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = qF
	Fn9128(m, a+6928, a+1360, a+1344, a+1328, a+1312)
	b = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = N
	qG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = qG
	if N == 0 {
		goto v
	}
	tG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	a8 = base.I32_trunc_sat_f64_u(tG)
	if N != 7 {
		goto aN
	}
	if a8 == 0 {
		goto v
	}
aN:
	io = Fn10113(m, k+7269, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = base.F64_convert_i32_u(io)
	a9 = base.I32_wrap_i64(N)
	if a9 == 81 {
		goto aO
	}
	if a9 != 72 {
		goto aP
	}
	ip = *(*int32)(unsafe.Add(b, uint32(d+a8)+12))
	if ip == 0 {
		goto aQ
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eg
	Fn10157(m, a+6928, a+1152, 97256, 4685928)
	b = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = az
	qH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = qH
	qI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = qI
	qJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = qJ
	qK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = qK
	Fn9870(m, a+6928, a+1136, a+1120, a+1104)
	b = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	qL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = qL
	qM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = qM
aR:
	qT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = qT
	qU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = qU
w:
	sh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	if sh&4294967167 != 67 {
		goto aS
	}
	si = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = si
	sj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = sj
aT:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = eE
	eF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[233]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[234]))) = 4693619700783906816
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[235]))) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[236]))) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[237]))) = eF
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[238]))) = 4672774884466622464
	be = a + 6928
	Fn10143(m, be, 3, a+5456)
	b = m.M
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = eH
	sm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = sm
	sn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = sn
	so = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = so
	sp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = sp
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eH
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eG
	Fn9870(m, be, a+960, a+944, a+928)
	b = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = sq
	sr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = sr
aU:
	ss = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ss
	st = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = st
	Fn10157(m, a+6928, a+448, 625488, 4686288)
	b = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = su
	sv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = sv
	iX = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if iX != 7 {
		goto aV
	}
	tI = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(tI) == 0 {
		goto x
	}
aV:
	sw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = sw
	sx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = sx
	tJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	iY = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tJ))+12))
	if iY == 0 {
		goto aW
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eI
	Fn10157(m, a+6928, a+432, 111680, 4686360)
	b = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = eK
	sy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = sy
	sz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = sz
	Fn10157(m, a+6928, a+416, 625488, 4686432)
	b = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eM
	Fn10157(m, a+6928, a+400, 3152, 4686504)
	b = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eO
	Fn5507(m, a+6928, l1, a+384)
	b = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = eQ
	sA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = sA
	if eQ&4294967167 != 67 {
		goto aX
	}
	sB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = sB
	sC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = sC
aY:
	sF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = sF
	sG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = sG
	sH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = sH
	sI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = sI
	Fn10157(m, a+6928, a+352, 625488, 4686576)
	b = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eR
	Fn10157(m, a+6928, a+336, 132312, 4686648)
	b = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = eT
	sJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = sJ
	if eT&4294967167 != 67 {
		goto aZ
	}
	sK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = sK
	sL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = sL
a0:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = eV
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[239]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[240]))) = 4693620319259197440
	sO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[241]))) = sO
	sP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[242]))) = sP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[243]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[244]))) = 4693620525417627648
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[245]))) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[246]))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[247]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[248]))) = 4693620662856581120
	bf = a + 6928
	Fn10143(m, bf, 5, a+5216)
	b = m.M
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = eX
	sQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = sQ
	sR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = sR
	sS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = sS
	sT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = sT
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eX
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eW
	Fn9870(m, bf, a+304, a+288, a+272)
	b = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = sU
	sV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = sV
x:
	tK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	jh = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tK))+12))
	if jh == 0 {
		goto a1
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = fa
	fb = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[249]))) = fb
	fc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[250]))) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fc
	Fn9303(m, a+6928, a+96, a+80, -2121884290)
	b = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = fe
	ff = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[251]))) = ff
	fg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[252]))) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fd
	tn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = tn
	to = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = to
	Fn9870(m, a+6928, a+64, a+48, a+32)
	b = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	tp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = tp
	tq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = tq
a2:
	m.G0 = a + 9264
	return
a:
	return
X:
	fP = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	U = Fn10049(m, fP, 72)
	b = m.M
	n = d + U
	*(*int64)(unsafe.Add(b, uint32(n)+16)) = -536561674086568
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = U + 16
	*(*int32)(unsafe.Add(b, uint32(n))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = base.F64_convert_i32_u(U)
	bo = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = bo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = jr
	Fn9301(m, a+6928, a+4976, a+4960)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = jt
	goto Y
Z:
	jL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = jM
	Fn10157(m, a+7184, a+4832, 111736, 4682544)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if jN&4294967167 != 67 {
		goto a3
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = jP
a4:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[253]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[254]))) = 4687723844557864960
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[255]))) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[256]))) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[257]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[258]))) = 0
	aK = a + 6928
	Fn10143(m, aK, 3, a+6800)
	b = m.M
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = jT
	fY = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	o = Fn10049(m, fY, 72)
	b = m.M
	p = d + o
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = o + 16
	aL = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = aL
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[259]))) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[260]))) = jV
	Fn10109(m, o, aL, a+4800)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[261]))) = base.F64_convert_i32_u(o)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[262]))) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[263]))) = bz
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[264]))) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[265]))) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[266]))) = jY
	Fn9301(m, aK, a+4784, a+4768)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = j0
	goto ac
aa:
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[267]))) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[268]))) = jC
	Fn9072(m, a+6928, a+4896)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto ab
a3:
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[269]))) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[270]))) = jR
	Fn9072(m, a+6928, a+4816)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto a4
ad:
	kt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[271]))) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[272]))) = ku
	Fn10157(m, a+6928, a+4576, 244576, 4682904)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[273]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[274]))) = bI
	Fn10157(m, a+6928, a+4560, 128016, 4682976)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bK
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = kv
	if bK&4294967167 != 67 {
		goto a5
	}
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = kx
a6:
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[275]))) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[276]))) = kD
	Fn10157(m, a+6928, a+4528, 244576, 4683048)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[277]))) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[278]))) = bL
	Fn10157(m, a+6928, a+4512, 128040, 4683120)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = bN
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = kE
	if bN&4294967167 != 67 {
		goto a7
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = kG
a8:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = bP
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[279]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[280]))) = 4672772685443366912
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[281]))) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[282]))) = kK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[283]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[284]))) = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[285]))) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[286]))) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[287]))) = W
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[288]))) = 4672774884466622464
	aM = a + 6928
	Fn10143(m, aM, 5, a+6608)
	b = m.M
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = kM
	gf = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	q = Fn10049(m, gf, 72)
	b = m.M
	r = d + q
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = q + 16
	aN = 0
	*(*int32)(unsafe.Add(b, uint32(r))) = aN
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[289]))) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[290]))) = kO
	Fn10109(m, q, aN, a+4480)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(r))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[291]))) = base.F64_convert_i32_u(q)
	bQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[292]))) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[293]))) = bQ
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[294]))) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[295]))) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[296]))) = kR
	Fn9301(m, aM, a+4464, a+4448)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto ai
ae:
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[297]))) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[298]))) = j9
	Fn9072(m, a+6928, a+4688)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto af
ag:
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[299]))) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[300]))) = kk
	Fn9072(m, a+6928, a+4640)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto ah
a5:
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[301]))) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[302]))) = kz
	Fn9072(m, a+6928, a+4544)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto a6
a7:
	kH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[303]))) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[304]))) = kI
	Fn9072(m, a+6928, a+4496)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto a8
y:
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = m4
	goto q
b:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[305]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[306]))) = F
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[307]))) = mX
	mY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[308]))) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[309]))) = mZ
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[310]))) = m0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[311]))) = F
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[312]))) = F
	Fn9106(m, a+6928, a+4240, a+4224, a+4208)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = m2
	goto y
c:
	aU = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	if aU == 81 {
		goto a9
	}
	if aU != 72 {
		goto ba
	}
	ty = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	gR = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ty))+12))
	if gR == 0 {
		goto bb
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = ch
	Fn10157(m, a+6928, a+3136, 97264, 4684560)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ad
	cj = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[313]))) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[314]))) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = ad
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = mh
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = mi
	Fn9870(m, a+6928, a+3120, a+3104, a+3088)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mk
bc:
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = mq
z:
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if mJ&4294967167 != 67 {
		goto bd
	}
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = mL
be:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = cB
	cC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[315]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[316]))) = 4693618876150185984
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[317]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[318]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[319]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[320]))) = 4672774884466622464
	aV = a + 6928
	Fn10143(m, aV, 3, a+6112)
	b = m.M
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = mO
	mP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = mP
	g2 = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	s = Fn10049(m, g2, 72)
	b = m.M
	t = d + s
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = s + 16
	aW = 0
	*(*int32)(unsafe.Add(b, uint32(t))) = aW
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = mR
	Fn10109(m, s, aW, a+2960)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(t))) = 1
	cD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[321]))) = cD
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[322]))) = base.F64_convert_i32_u(s)
	mS = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	mT = *(*int64)(unsafe.Add(b, uint32(l0)))
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = mU
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = mT
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = mS
	Fn9301(m, aV, a+2944, a+2928)
	b = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = mW
	k = aS
	goto aw
A:
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = mg
	goto c
d:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[323]))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[324]))) = E
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = mb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = mc
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = E
	Fn9106(m, a+6928, a+3488, a+3472, a+3456)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = me
	goto A
B:
	Fn10017(m, 42, 97192)
	b = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 97192)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	lu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = lv
	Fn10157(m, a+6928, a+3664, 319032, 4684344)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = lw
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = lx
	gA = *(*int32)(unsafe.Add(b, _consts[183]))
	if gA != 0 {
		fm = float64(87744)
		goto bf
	}
	gB = Fn9340(m)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	fm = base.F64_convert_i32_u(gB)
bf:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[325]))) = fm
	b7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[326]))) = b7
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[327]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[328]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[329]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[330]))) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = b7
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = ly
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = lz
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = f
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = lA
	Fn9128(m, a+6928, a+3648, a+3632, a+3616, a+3600)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = C
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = lB
	if C == 0 {
		goto B
	}
	tx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	aR = base.I32_trunc_sat_f64_u(tx)
	if C != 7 {
		goto bg
	}
	if aR == 0 {
		goto B
	}
bg:
	aS = *(*int32)(unsafe.Add(b, _consts[16]))
	gE = Fn10113(m, aS+7266, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(gE)
	aT = base.I32_wrap_i64(C)
	if aT == 81 {
		goto bh
	}
	if aT != 72 {
		goto bi
	}
	gF = *(*int32)(unsafe.Add(b, uint32(d+aR)+12))
	if gF == 0 {
		goto bj
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = b8
	Fn10157(m, a+6928, a+3440, 97256, 4684416)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = Z
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = lF
	Fn9870(m, a+6928, a+3424, a+3408, a+3392)
	b = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lH
bk:
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = lP
	goto c
an:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = b3
	Fn10157(m, a+6992, a+4080, 97256, 6269712)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = b5
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = lt
	Fn9870(m, a+7072, a+4064, a+4048, a+4032)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto q
am:
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[331]))) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[332]))) = lh
	Fn8778(m, a+6512, a+4336)
	b = m.M
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	if 1 < uint64(b0+-1) {
		goto bl
	}
	fk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	fl = float64(0)
	if base.F64_gt(fk, fl)|base.F64_lt(fk, fl) == 1 {
		goto C
	}
	goto b
ao:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[335]))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[336]))) = B
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = lb
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = B
	Fn8733(m, a+6928, a+4128, a+4112, a+4096)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ld
	goto ap
C:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[337]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[338]))) = b1
	Fn10157(m, a+6928, a+4304, 97256, 4684128)
	b = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[339]))) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[340]))) = X
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[341]))) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[342]))) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[343]))) = lm
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[344]))) = ln
	Fn9870(m, a+6928, a+4288, a+4272, a+4256)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = lo
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = lp
	goto y
bl:
	if b0 == 0 {
		goto b
	}
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[345]))) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[346]))) = lj
	gu = Fn10003(m, a+4320)
	b = m.M
	if gu == 0 {
		goto b
	}
	goto C
bi:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = cd
	Fn10157(m, a+6928, a+3328, 97256, 6269856)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = cf
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = l3
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = l4
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = l6
	Fn9870(m, a+6928, a+3312, a+3296, a+3280)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = l8
	goto c
bh:
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = lR
	Fn8778(m, a+6272, a+3584)
	b = m.M
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347])))
	if 1 < uint64(ca+-1) {
		goto bm
	}
	fn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[348])))
	fo = float64(0)
	if base.F64_gt(fn, fo)|base.F64_lt(fn, fo) == 1 {
		goto D
	}
	goto d
bj:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[349]))) = D
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[350]))) = D
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = lL
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = D
	Fn8733(m, a+6928, a+3376, a+3360, a+3344)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lN
	goto bk
D:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = cb
	Fn10157(m, a+6928, a+3552, 97256, 4684488)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = ab
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = lU
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = lX
	Fn9870(m, a+6928, a+3536, a+3520, a+3504)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lZ
	goto A
bm:
	if ca == 0 {
		goto d
	}
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = lT
	gJ = Fn10003(m, a+3568)
	b = m.M
	if gJ == 0 {
		goto d
	}
	goto D
E:
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = mH
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = mI
	goto z
e:
	cy = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[351]))) = cy
	cz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[352]))) = cz
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = mE
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cz
	Fn9179(m, a+6928, a+3168, a+3152)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mF
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mG
	goto E
ba:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cs
	Fn10157(m, a+6928, a+3040, 97264, 6269928)
	b = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = cv
	cw = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[353]))) = cw
	cx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[354]))) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = cu
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = mA
	Fn9870(m, a+6928, a+3024, a+3008, a+2992)
	b = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = mB
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = mC
	goto z
a9:
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = ms
	Fn8778(m, a+6208, a+3264)
	b = m.M
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	if 1 < uint64(cn+-1) {
		goto bn
	}
	fp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	fq = float64(0)
	if base.F64_gt(fp, fq)|base.F64_lt(fp, fq) == 1 {
		goto F
	}
	goto e
bb:
	cl = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[355]))) = cl
	cm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[356]))) = cm
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = ml
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = mm
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = cm
	Fn9192(m, a+6928, a+3072, a+3056)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mn
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mo
	goto bc
F:
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = co
	Fn10157(m, a+6928, a+3232, 97264, 4684632)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = af
	cq = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = cq
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = af
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = mw
	Fn9870(m, a+6928, a+3216, a+3200, a+3184)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = my
	goto E
bn:
	if cn == 0 {
		goto e
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = mu
	gV = Fn10003(m, a+3248)
	b = m.M
	if gV == 0 {
		goto e
	}
	goto F
bd:
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = mN
	Fn9072(m, a+6928, a+2976)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto be
G:
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = nv
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = nw
	goto r
f:
	cV = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[357]))) = cV
	cW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[358]))) = cW
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ns
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cW
	Fn9179(m, a+6928, a+3920, a+3904)
	b = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = nu
	goto G
ar:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = cR
	Fn10157(m, a+6976, a+3792, 97264, 6269784)
	b = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	cT = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[359]))) = cT
	cU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[360]))) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cU
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = nm
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = no
	Fn9870(m, a+6928, a+3776, a+3760, a+3744)
	b = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = np
	nq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = nq
	goto r
aq:
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = ne
	Fn8778(m, a+6448, a+4016)
	b = m.M
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361])))
	if 1 < uint64(cM+-1) {
		goto bo
	}
	fr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	fs = float64(0)
	if base.F64_gt(fr, fs)|base.F64_lt(fr, fs) == 1 {
		goto H
	}
	goto f
as:
	cK = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[363]))) = cK
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[364]))) = cL
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = m8
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = cL
	Fn9192(m, a+6928, a+3824, a+3808)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = na
	goto at
H:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cN
	Fn10157(m, a+6928, a+3984, 97264, 4684272)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = ah
	cP = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[365]))) = cP
	cQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[366]))) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = ah
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = ni
	Fn9870(m, a+6928, a+3968, a+3952, a+3936)
	b = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = nk
	goto G
bo:
	if cM == 0 {
		goto f
	}
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ng
	g9 = Fn10003(m, a+4000)
	b = m.M
	if g9 == 0 {
		goto f
	}
	goto H
au:
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = nA
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = nB
	Fn9072(m, a+6928, a+3728)
	b = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto av
I:
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = pS
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = pT
	goto t
g:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[367]))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[368]))) = L
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = pM
	pN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = pO
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = pP
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = L
	Fn9106(m, a+6928, a+2720, a+2704, a+2688)
	b = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = pQ
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = pR
	goto I
h:
	a3 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	if a3 == 81 {
		goto bp
	}
	if a3 != 72 {
		goto bq
	}
	tD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	hQ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(tD))+12))
	if hQ == 0 {
		goto br
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dq
	Fn10157(m, a+6928, a+1616, 97264, 4685640)
	b = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ar
	ds = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[369]))) = ds
	dt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[370]))) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ar
	o6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = o6
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = o7
	Fn9870(m, a+6928, a+1600, a+1584, a+1568)
	b = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = o8
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = o9
bs:
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = pf
J:
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if py&4294967167 != 67 {
		goto bt
	}
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = pA
bu:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = dK
	dL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[371]))) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[372]))) = 4693619082308616192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[373]))) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[374]))) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[375]))) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[376]))) = 4672774884466622464
	a4 = a + 6928
	Fn10143(m, a4, 3, a+5616)
	b = m.M
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = pD
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = pE
	h1 = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	u = Fn10049(m, h1, 72)
	b = m.M
	v = d + u
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = u + 16
	a5 = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = a5
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = pG
	Fn10109(m, u, a5, a+1440)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(v))) = 1
	dM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[377]))) = dM
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[378]))) = base.F64_convert_i32_u(u)
	pH = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	pI = *(*int64)(unsafe.Add(b, uint32(l0)))
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = pJ
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = pI
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = pH
	Fn9301(m, a4, a+1424, a+1408)
	b = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = pK
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = pL
	goto aK
K:
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = o4
	o5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = o5
	goto h
i:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[379]))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[380]))) = K
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = oY
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = oZ
	o0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = o0
	o1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = o1
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = K
	Fn9106(m, a+6928, a+1968, a+1952, a+1936)
	b = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = o2
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = o3
	goto K
L:
	Fn10017(m, 42, 97192)
	b = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 97192)
	b = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	om = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = om
	on = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = on
	Fn10157(m, a+6928, a+2144, 143416, 4685280)
	b = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = op
	hz = *(*int32)(unsafe.Add(b, _consts[183]))
	if hz != 0 {
		fw = float64(87744)
		goto bv
	}
	hA = Fn9340(m)
	b = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	fw = base.F64_convert_i32_u(hA)
bv:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[381]))) = fw
	dg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[382]))) = dg
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[383]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[384]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[385]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[386]))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dg
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = or
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = h
	os = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = os
	Fn9128(m, a+6928, a+2128, a+2112, a+2096, a+2080)
	b = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = I
	ot = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ot
	if I == 0 {
		goto L
	}
	tC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	a1 = base.I32_trunc_sat_f64_u(tC)
	if I != 7 {
		goto bw
	}
	if a1 == 0 {
		goto L
	}
bw:
	hD = Fn10113(m, k+7268, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(hD)
	a2 = base.I32_wrap_i64(I)
	if a2 == 81 {
		goto bx
	}
	if a2 != 72 {
		goto by
	}
	hE = *(*int32)(unsafe.Add(b, uint32(d+a1)+12))
	if hE == 0 {
		goto bz
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = di
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dh
	Fn10157(m, a+6928, a+1920, 97256, 4685496)
	b = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = an
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ov
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ox
	Fn9870(m, a+6928, a+1904, a+1888, a+1872)
	b = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	oy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = oz
bA:
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = oG
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = oH
	goto h
aB:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = dc
	Fn10157(m, a+6928, a+2560, 97256, 6270000)
	b = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = df
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = de
	og = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = og
	oh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = oi
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = oj
	Fn9870(m, a+6928, a+2544, a+2528, a+2512)
	b = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = ol
	goto t
aA:
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = n7
	Fn8778(m, a+6016, a+2816)
	b = m.M
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	if 1 < uint64(c9+-1) {
		goto bB
	}
	fu = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[388])))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		goto M
	}
	goto g
aC:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[389]))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[390]))) = H
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = nY
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = n0
	n1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = n1
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = H
	Fn8733(m, a+6928, a+2608, a+2592, a+2576)
	b = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = n2
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = n3
	goto aD
M:
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = da
	Fn10157(m, a+6928, a+2784, 97256, 4685064)
	b = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = am
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = al
	oa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ob
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = od
	Fn9870(m, a+6928, a+2768, a+2752, a+2736)
	b = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = oe
	of = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = of
	goto I
bB:
	if c9 == 0 {
		goto g
	}
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = n9
	ht = Fn10003(m, a+2800)
	b = m.M
	if ht == 0 {
		goto g
	}
	goto M
by:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dm
	Fn10157(m, a+6928, a+1808, 97256, 6270144)
	b = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = do
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = oT
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = oU
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = oV
	Fn9870(m, a+6928, a+1792, a+1776, a+1760)
	b = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = oW
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = oX
	goto h
bx:
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = oI
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = oJ
	Fn8778(m, a+5776, a+2064)
	b = m.M
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391])))
	if 1 < uint64(dj+-1) {
		goto bC
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	fy = float64(0)
	if base.F64_gt(fx, fy)|base.F64_lt(fx, fy) == 1 {
		goto N
	}
	goto i
bz:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[393]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[394]))) = J
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = oA
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = oC
	oD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = oD
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = J
	Fn8733(m, a+6928, a+1856, a+1840, a+1824)
	b = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	oE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = oE
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = oF
	goto bA
N:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dk
	Fn10157(m, a+6928, a+2032, 97256, 4685568)
	b = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ap
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = oN
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = oP
	Fn9870(m, a+6928, a+2016, a+2000, a+1984)
	b = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	oQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = oR
	goto K
bC:
	if dj == 0 {
		goto i
	}
	oK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = oK
	oL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = oL
	hI = Fn10003(m, a+2048)
	b = m.M
	if hI == 0 {
		goto i
	}
	goto N
O:
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = pw
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = px
	goto J
j:
	dH = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[395]))) = dH
	dI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[396]))) = dI
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = pt
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dI
	Fn9179(m, a+6928, a+1648, a+1632)
	b = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = pv
	goto O
bq:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dB
	Fn10157(m, a+6928, a+1520, 97264, 6270216)
	b = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = dE
	dF = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[397]))) = dF
	dG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[398]))) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dD
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = po
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = pp
	Fn9870(m, a+6928, a+1504, a+1488, a+1472)
	b = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = pq
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = pr
	goto J
bp:
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = pg
	ph = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ph
	Fn8778(m, a+5712, a+1744)
	b = m.M
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	if 1 < uint64(dw+-1) {
		goto bD
	}
	fz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	fA = float64(0)
	if base.F64_gt(fz, fA)|base.F64_lt(fz, fA) == 1 {
		goto P
	}
	goto j
br:
	du = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[401]))) = du
	dv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[402]))) = dv
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = pa
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = pb
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dv
	Fn9192(m, a+6928, a+1552, a+1536)
	b = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = pc
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = pd
	goto bs
P:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dx
	Fn10157(m, a+6928, a+1712, 97264, 4685712)
	b = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = at
	dz = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[403]))) = dz
	dA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[404]))) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = at
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = pk
	pl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = pl
	Fn9870(m, a+6928, a+1696, a+1680, a+1664)
	b = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = pm
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = pn
	goto O
bD:
	if dw == 0 {
		goto j
	}
	pi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = pi
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = pj
	hU = Fn10003(m, a+1728)
	b = m.M
	if hU == 0 {
		goto j
	}
	goto P
bt:
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = pB
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = pC
	Fn9072(m, a+6928, a+1456)
	b = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bu
Q:
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = qk
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ql
	goto u
k:
	d4 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[405]))) = d4
	d5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[406]))) = d5
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = qg
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = qh
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d4
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d5
	Fn9179(m, a+6928, a+2400, a+2384)
	b = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	qi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = qi
	qj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = qj
	goto Q
aF:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = dY
	Fn10157(m, a+6928, a+2272, 97264, 6270072)
	b = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = d1
	d2 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = d2
	d3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[407]))) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d0
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = qc
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = qd
	Fn9870(m, a+6928, a+2256, a+2240, a+2224)
	b = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = qe
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = qf
	goto u
aE:
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = p4
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = p5
	Fn8778(m, a+5952, a+2496)
	b = m.M
	dT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	if 1 < uint64(dT+-1) {
		goto bE
	}
	fB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	fC = float64(0)
	if base.F64_gt(fB, fC)|base.F64_lt(fB, fC) == 1 {
		goto R
	}
	goto k
aG:
	dR = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = dR
	dS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[9]))) = dS
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = pY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = pZ
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dR
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dS
	Fn9192(m, a+6928, a+2304, a+2288)
	b = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = p0
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = p1
	goto aH
R:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = dU
	Fn10157(m, a+6928, a+2464, 97264, 4685208)
	b = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = ax
	dW = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[408]))) = dW
	dX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ax
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = p8
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = p9
	Fn9870(m, a+6928, a+2448, a+2432, a+2416)
	b = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = qa
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = qb
	goto Q
bE:
	if dT == 0 {
		goto k
	}
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = p6
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = p7
	h8 = Fn10003(m, a+2480)
	b = m.M
	if h8 == 0 {
		goto k
	}
	goto R
aI:
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = qp
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = qq
	Fn9072(m, a+6928, a+2208)
	b = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto aJ
S:
	sf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = sf
	sg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = sg
	goto w
l:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[409]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[410]))) = S
	r9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = r9
	sa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = sa
	sb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = sb
	sc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = sc
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = S
	Fn9106(m, a+6928, a+1200, a+1184, a+1168)
	b = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	sd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = sd
	se = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = se
	goto S
m:
	rV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	if rV&4294967167 != 67 {
		goto bF
	}
	rW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = rW
	rX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = rX
bG:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = eA
	eB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[411]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[412]))) = 4693619700783906816
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[413]))) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[414]))) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[415]))) = eB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[416]))) = 4672774884466622464
	bc = a + 6928
	Fn10143(m, bc, 3, a+5312)
	b = m.M
	r0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = r0
	r1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = r1
	iR = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	w = Fn10049(m, iR, 72)
	b = m.M
	x = d + w
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = w + 16
	bd = 0
	*(*int32)(unsafe.Add(b, uint32(x))) = bd
	r2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = r2
	r3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = r3
	Fn10109(m, w, bd, a+496)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(x))) = 1
	eC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[417]))) = eC
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[418]))) = base.F64_convert_i32_u(w)
	r4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	r5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	r6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eC
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r5
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = r4
	Fn9301(m, bc, a+480, a+464)
	b = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	r7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = r7
	r8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = r8
	goto aU
T:
	rT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = rT
	rU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = rU
	goto m
n:
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[419]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[420]))) = R
	rN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = rN
	rO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = rO
	rP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = rP
	rQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = rQ
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = R
	Fn9106(m, a+6928, a+736, a+720, a+704)
	b = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	rR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = rR
	rS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = rS
	goto T
U:
	Fn10017(m, 42, 97192)
	b = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 97192)
	b = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	rb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = rb
	rc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = rc
	Fn10157(m, a+6928, a+912, 625464, 4686072)
	b = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	rd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = rd
	re = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = re
	iz = *(*int32)(unsafe.Add(b, _consts[183]))
	if iz != 0 {
		fG = float64(87744)
		goto bH
	}
	iA = Fn9340(m)
	b = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	fG = base.F64_convert_i32_u(iA)
bH:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[421]))) = fG
	ep = 6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[422]))) = ep
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[423]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[424]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[425]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[426]))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ep
	rf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = rf
	rg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = rg
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = j
	rh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = rh
	Fn9128(m, a+6928, a+896, a+880, a+864, a+848)
	b = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = P
	ri = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ri
	if P == 0 {
		goto U
	}
	tH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	ba = base.I32_trunc_sat_f64_u(tH)
	if P != 7 {
		goto bI
	}
	if ba == 0 {
		goto U
	}
bI:
	iD = Fn10113(m, k+7270, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = base.F64_convert_i32_u(iD)
	bb = base.I32_wrap_i64(P)
	if bb == 81 {
		goto bJ
	}
	if bb != 72 {
		goto bK
	}
	iE = *(*int32)(unsafe.Add(b, uint32(d+ba)+12))
	if iE == 0 {
		goto bL
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = er
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eq
	Fn10157(m, a+6928, a+688, 97256, 4686144)
	b = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aD
	rj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = rj
	rk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = rk
	rl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = rl
	rm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = rm
	Fn9870(m, a+6928, a+672, a+656, a+640)
	b = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	rn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = rn
	ro = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ro
bM:
	rv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = rv
	rw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = rw
	goto m
aP:
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = em
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = el
	Fn10157(m, a+6928, a+1040, 97256, 6270288)
	b = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = en
	q5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = q5
	q6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = q6
	q7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = q7
	q8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = q8
	Fn9870(m, a+6928, a+1024, a+1008, a+992)
	b = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = q9
	ra = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = ra
	goto w
aO:
	qV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = qV
	qW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = qW
	Fn8778(m, a+5520, a+1296)
	b = m.M
	ei = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	if 1 < uint64(ei+-1) {
		goto bN
	}
	fE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	fF = float64(0)
	if base.F64_gt(fE, fF)|base.F64_lt(fE, fF) == 1 {
		goto V
	}
	goto l
aQ:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[429]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[430]))) = O
	qN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = qN
	qO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = qO
	qP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = qP
	qQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = qQ
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = O
	Fn8733(m, a+6928, a+1088, a+1072, a+1056)
	b = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	qR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = qR
	qS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = qS
	goto aR
V:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ej
	Fn10157(m, a+6928, a+1264, 97256, 4686000)
	b = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aB
	qZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = qZ
	q0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = q0
	q1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = q1
	q2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = q2
	Fn9870(m, a+6928, a+1248, a+1232, a+1216)
	b = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = q3
	q4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = q4
	goto S
bN:
	if ei == 0 {
		goto l
	}
	qX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = qX
	qY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = qY
	it = Fn10003(m, a+1280)
	b = m.M
	if it == 0 {
		goto l
	}
	goto V
bK:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ev
	Fn10157(m, a+6928, a+576, 97256, 6270360)
	b = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ey
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ex
	rH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = rH
	rI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = rI
	rJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = rJ
	rK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = rK
	Fn9870(m, a+6928, a+560, a+544, a+528)
	b = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	rL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = rL
	rM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = rM
	goto m
bJ:
	rx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = rx
	ry = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ry
	Fn8778(m, a+5376, a+832)
	b = m.M
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	if 1 < uint64(es+-1) {
		goto bO
	}
	fH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == 1 {
		goto W
	}
	goto n
bL:
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[433]))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[434]))) = Q
	rp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = rp
	rq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = rq
	rr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = rr
	rs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = rs
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Q
	Fn8733(m, a+6928, a+624, a+608, a+592)
	b = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	rt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = rt
	ru = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ru
	goto bM
W:
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eu
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = et
	Fn10157(m, a+6928, a+800, 97256, 4686216)
	b = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aF
	rB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = rB
	rC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = rC
	rD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = rD
	rE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = rE
	Fn9870(m, a+6928, a+784, a+768, a+752)
	b = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = rF
	rG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = rG
	goto T
bO:
	if es == 0 {
		goto n
	}
	rz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = rz
	rA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = rA
	iI = Fn10003(m, a+816)
	b = m.M
	if iI == 0 {
		goto n
	}
	goto W
bF:
	rY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = rY
	rZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = rZ
	Fn9072(m, a+6928, a+512)
	b = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto bG
aS:
	sk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = sk
	sl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = sl
	Fn9072(m, a+6928, a+976)
	b = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto aT
aW:
	sW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = sW
	sX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = sX
	Fn10157(m, a+6928, a+256, 625488, 4686720)
	b = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eY
	Fn10157(m, a+6928, a+240, 3152, 4686792)
	b = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e0
	Fn5507(m, a+6928, l1, a+224)
	b = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = e2
	sY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = sY
	if e2&4294967167 != 67 {
		goto bP
	}
	sZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = sZ
	s0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = s0
bQ:
	s3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = s3
	s4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = s4
	s5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s5
	s6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = s6
	Fn10157(m, a+6928, a+192, 625488, 4686864)
	b = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e3
	Fn10157(m, a+6928, a+176, 132312, 4686936)
	b = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = e5
	s7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = s7
	if e5&4294967167 != 67 {
		goto bR
	}
	s8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = s8
	s9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = s9
bS:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = e7
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[435]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[436]))) = 4693620319259197440
	tc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[437]))) = tc
	td = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[438]))) = td
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[439]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[440]))) = 4693620525417627648
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[441]))) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[442]))) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[443]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[444]))) = 4693620662856581120
	bg = a + 6928
	Fn10143(m, bg, 5, a+5136)
	b = m.M
	te = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = te
	tf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = tf
	jf = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	y = Fn10049(m, jf, 72)
	b = m.M
	z = d + y
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = y + 16
	bh = 0
	*(*int32)(unsafe.Add(b, uint32(z))) = bh
	tg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = tg
	th = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = th
	Fn10109(m, y, bh, a+144)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(z))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[445]))) = base.F64_convert_i32_u(y)
	e8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[446]))) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e8
	ti = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ti
	tj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = tj
	tk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = tk
	Fn9301(m, bg, a+128, a+112)
	b = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	tl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = tl
	tm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = tm
	goto x
aX:
	sD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = sD
	sE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = sE
	Fn9072(m, a+6928, a+368)
	b = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto aY
aZ:
	sM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = sM
	sN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = sN
	Fn9072(m, a+6928, a+320)
	b = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	goto a0
bP:
	s1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s1
	s2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = s2
	Fn9072(m, a+6928, a+208)
	b = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto bQ
bR:
	ta = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ta
	tb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = tb
	Fn9072(m, a+6928, a+160)
	b = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto bS
a1:
	fh = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[447]))) = fh
	fi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[448]))) = fi
	tr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = tr
	ts = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ts
	*(*int64)(unsafe.Add(b, uint32(a))) = fh
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fi
	Fn9192(m, a+6928, a+16, a)
	b = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	tt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = tt
	tu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = tu
	goto a2
}
func Fn10158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, i, j, c, e, k, b, f, l, n, g, o, p int32
	_, _, _, _, _ = h, i, k, n, p
	h = 0
	*(*int32)(unsafe.Add(a, _consts[449])) = l1
	*(*int32)(unsafe.Add(a, _consts[450])) = l0
	d = base.MemoryGrow(m, int32(16384))
	a = m.M
	if d == -1 {
		f = 1
		l = *(*int32)(unsafe.Add(a, _consts[451]))
		n = Fn9970(m, 33554940, 33, f, l)
		a = m.M
		Fn9990(m, f)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = 0
		*(*int64)(unsafe.Add(a, _consts[452])) = 1073741824
		*(*int32)(unsafe.Add(a, _consts[11])) = d << 16
		j = *(*int32)(unsafe.Add(a, _consts[453]))
		c = (j + 8191) & -8192
		*(*int32)(unsafe.Add(a, _consts[454])) = c
		*(*int32)(unsafe.Add(a, _consts[455])) = c
		Fn10022(m, base.I64_extend_i32_u(c+65536))
		a = m.M
		e = base.MemoryGrow(m, int32(1672))
		a = m.M
		if e == -1 {
			g = 1
			o = *(*int32)(unsafe.Add(a, _consts[451]))
			p = Fn9970(m, 33554900, 39, g, o)
			a = m.M
			Fn9990(m, g)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			k = 0
			b = e << 16
			*(*int32)(unsafe.Add(a, _consts[456])) = b
			*(*int32)(unsafe.Add(a, _consts[457])) = b + 67108864
			*(*int32)(unsafe.Add(a, _consts[458])) = b + 100663296
			*(*int32)(unsafe.Add(a, _consts[459])) = b + 102760448
			*(*int32)(unsafe.Add(a, _consts[460])) = b + 103284736
			return
		}
	}
}
