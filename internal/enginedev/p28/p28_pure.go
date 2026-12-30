package p28

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p27"
	"unsafe"
)

func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, v, f, g, h, w, x, y, z, A, B, C int32
	var D, i, E int32
	var j, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var k, l, c, n, V, W, X, Y, o int64
	var d, p, e, q, Z float64
	r = m.G0
	b = r - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+288)) < 131073 {
		goto c
	}
	Fn1427(m, b+288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn3806(m, b+272, b+160, 148856, 1499696)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if H == 1 {
		f = b + 272
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn1523(m, b+240, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = b + 240
d:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if h&9270 == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	Fn3806(m, b+256, b+128, 146088, 1499768)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
h:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 7 {
		goto i
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto b
	}
i:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn604(m, b+240, l1, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn3806(m, b+240, b+80, 149136, 1499840)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		k = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l3))) = l
		goto h
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		g = 0
		goto j
	}
	p = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto k
	}
	q = e
l:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
j:
	h = g
	goto f
k:
	q = base.F64_add(e, p)
	goto l
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2336
	return
g:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn3674(m, A, 6)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	i = C + D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 794
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn599(m, b+176, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var de, b, df, dg, dh, di, dj, dk, dl, aq, dm, dn, Q, L, do, dp int32
	var dq, dr, e, f, ar, ds, dt, du, dv, R, dw, S, dx, h, T, i int32
	var dy, dz, dA, dB, dC, dD, as, q, dE, dF, dG, dH, dI, dJ, dK, at int32
	var r, dL, dM, dN, dO, dP, dQ, dR, au, s, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, av, d2, d3, d4, aw, H, d5, ax, d6, d7, U, d8 int32
	var d9, V, ea, eb, ay, t, ec, az, ed, ee, ef, aA, d, N, eg, eh int32
	var ei, W, ej, ek, el, em, aB, aC, aD, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, aE, eD, aF, eE, eF, eG, eH int32
	var eI, aG, aH, eJ, eK, eL, aI, aJ, aK, eM, O, eN, eO, eP, aL, aM int32
	var aN, eQ, eR, eS, eT, aO, eU, eV, eW, aP, aQ, eX, eY, eZ, e0, e1 int32
	var e2, e3, I, e4, e5, e6, aR, aS, aT, e7, n, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, aU, fp, fq, fr int32
	var fs, ft, fu, aV, fv, fw, fx, fy, fz, fA, fB, fC, X, aW, fD, fE int32
	var aX, fF, fG, fH, fI, fJ, fK, fL, aY, J, fM, aZ, fN, fO, a0, u int32
	var fP, fQ, a1, fR, fS, fT, fU, fV, fW, a2, K, fX, a3, fY, fZ, a4 int32
	var v, f0, f1, a5, f2, f3, f4, f5, f6, f7, f8, j, Y, f9, ga, Z int32
	var gb, gc, o, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt int32
	var c, gu, gv, a6, gw, a7, k, a8, gx, gy, gz, gA, gB, gC, aa, gD int64
	var a9, gE, gF, ba, bb, gG, gH, bc, gI, gJ, gK, gL, bd, be, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, w, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bf int64
	var bg, hi, bh, hj, hk, hl, hm, hn, bi, x, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bj, bk, hG, bl int64
	var hH, hI, hJ, hK, hL, bm, y, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, bn, bo, h4, bp, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ab, bq, ij, ik, br, bs int64
	var bt, bu, il, im, in, io, ip, bv, iq, ir, bw, is, it, bx, by, iu int64
	var iv, bz, iw, ix, bA, iy, iz, bB, bC, iA, iB, iC, bD, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, bE, bF int64
	var iU, iV, bG, iW, iX, iY, bH, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int64
	var i8, i9, ac, ad, ja, jb, jc, jd, bI, bJ, je, jf, jg, jh, ji, jj int64
	var bK, bL, jk, jl, bM, bN, jm, jn, jo, jp, jq, jr, js, jt, bO, bP int64
	var ju, jv, jw, jx, jy, jz, bQ, bR, bS, p, bT, bU, jA, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, bV, bW, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, bX, bY, j0, j1, bZ, j2, j3, j4 int64
	var b0, j5, j6, j7, b1, b2, j8, j9, b3, ka, kb, kc, kd, ke, kf, kg int64
	var kh, ki, kj, kk, b4, kl, km, kn, ko, b5, b6, b7, b8, kp, kq, b9 int64
	var ca, cb, kr, ks, kt, ku, cc, kv, kw, kx, cd, ky, kz, kA, kB, ce int64
	var cf, cg, kC, kD, kE, kF, kG, kH, kI, kJ, kK, ch, ci, kL, kM, kN int64
	var kO, kP, kQ, cj, kR, kS, kT, kU, kV, kW, kX, ck, kY, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, cl, cm, lf int64
	var lg, lh, li, cn, co, cp, cq, l, cr, lj, lk, ll, lm, ln, lo, lp int64
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, cs, lB, lC, lD, lE int64
	var lF, lG, lH, ct, cu, lI, lJ, cv, ae, lK, lL, cw, cx, cy, cz, af int64
	var lM, lN, lO, lP, lQ, cA, lR, cB, cC, lS, lT, lU, lV, lW, lX, lY int64
	var lZ, l4, l5, cD, cE, l6, l7, l8, l9, ma, mb, mc, cF, md, me, mf int64
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, cG, mt, mu int64
	var mv, cH, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ int64
	var mK, cI, cJ, mL, mM, cK int64
	var mN, P, z, ag, cL, ah, cM, cN, ai, g, mO, mP, A, B, mQ, cO float64
	var cP, cQ, mR, mS, mT, mU, mV, C, aj, mW, cR, cS, D, cT, ak, cU float64
	var mX, mY, cV, E, cW, al, cX, F, cY, am, cZ, c0, c1, mZ, c2, c3 float64
	var c4, m0, m1, m2, m3, m4, G, c5, an, c6, m5, m6, c7, c8, c9, da float64
	var db, m7, m8, m9, na, nb, ao, ap, nc, dc, dd float64
	_, _, _ = do, dy, dz
	de = m.G0
	b = de - 8032
	m.G0 = b
	if 33030144 <= uint32(b+3936) {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(df-(b+3936)) < 131073 {
		goto z
	}
	Fn1427(m, b+3936)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
z:
	c = 0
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
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gv
	Fn3806(m, b+3904, b+2912, 147936, 1497464)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = a6
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = gw
	a7 = a6 & 4294967295
	if a7 != 7 {
		goto A
	}
	mN = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	if base.I32_trunc_sat_f64_u(mN) != 0 {
		goto A
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	dk = Fn3674(m, di, 6)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = dk + dl
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dj + 786
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = k
	a8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	Fn590(m, b+5984, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
b:
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	m.G0 = b + 8032
	return
a:
	return
A:
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gC
	Fn3806(m, b+5984, b+2896, 86328, 1499624)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aa
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = gD
	P = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if aa != 1 {
		goto V
	}
	if base.F64_eq(P, float64(3)) != 0 {
		goto B
	}
	if base.F64_eq(P, float64(5)) != 0 {
		goto C
	}
	if base.F64_ne(P, float64(4)) != 0 {
		goto d
	}
W:
	ao = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ao
	f8 = *(*int32)(unsafe.Add(a, _consts[2]))
	j = f8 + l1
	ap = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))))
	f9 = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = uint8(f9)
	mH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mK
	Fn603(m, b+5984, l1, b+1408, b+1392)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ao
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))))
	nc = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = nc
	cI = 255
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = base.I64_extend_i32_u(Z) & cI
	cJ = base.I64_extend_i32_u(Y) & cI
	if 1 < uint32((Z+-1)&255) {
		goto X
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = ao
	if cJ&127 != 67 {
		goto D
	}
	o = base.I32_trunc_sat_f64_u(ap)
	gd = *(*int32)(unsafe.Add(a, _consts[7]))
	if gd != o {
		goto Y
	}
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = ge
Y:
	gf = *(*int32)(unsafe.Add(a, _consts[9]))
	if gf != o {
		goto Z
	}
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = gg
Z:
	gh = *(*int32)(unsafe.Add(a, _consts[11]))
	if gh != o {
		goto aa
	}
	gi = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = gi
aa:
	gj = *(*int32)(unsafe.Add(a, _consts[13]))
	if gj != o {
		goto ab
	}
	gk = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = gk
ab:
	gl = *(*int32)(unsafe.Add(a, _consts[15]))
	if gl != o {
		goto ac
	}
	gm = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = gm
ac:
	gn = *(*int32)(unsafe.Add(a, _consts[17]))
	if gn != o {
		goto ad
	}
	gp = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = gp
ad:
	gq = *(*int32)(unsafe.Add(a, _consts[19]))
	if gq != o {
		goto ae
	}
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = gr
ae:
	gs = *(*int32)(unsafe.Add(a, _consts[21]))
	if gs != o {
		goto D
	}
	gt = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = gt
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = ap
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = ap
	if uint32(Y&255) < 3 {
		goto b
	}
g:
	Fn3723(m, l1)
	a = m.M
	goto b
af:
	Fn3694(m, 42, 85048)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = z
	f6 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = uint8(f6)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = 0
	goto g
h:
	lv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lw
	Fn3806(m, b+3856, b+544, 96992, 1504376)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lA
	Fn3806(m, b+5984, b+528, 96928, 1504448)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cs
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = lB
	if cs != 1 {
		goto E
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.F64_ne(m5, float64(9)) != 0 {
		goto E
	}
	lC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lD
	Fn3806(m, b+5984, b+512, 162056, 1504520)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = lF
	X = b + 3824
ag:
	cv = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cv
	ae = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cv
	if base.I32_wrap_i64(ae) == 7 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 4607182418800017408
ai:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lL
	Fn3806(m, b+5984, b+464, 99032, 1504736)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	Fn3806(m, b+5984, b+448, 177336, 1504808)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	aX = 0
	fF = Fn3786(m, b+432, aX, aX)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_s(fF)
aj:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = af
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = lM
	if 1 < uint64(af+-1) {
		goto ak
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) == 1 {
		goto F
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = z
	f5 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = uint8(f5)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = 4607182418800017408
	goto c
C:
	lr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = lu
	Fn603(m, b+5984, l1, b+1360, b+1344)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto b
al:
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = le
	Fn3806(m, b+3872, b+2848, 149152, 1505168)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cl
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lg
	aU = Fn3804(m, b+2832, b+2816)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_s(aU)
	if aU == 0 {
		goto b
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = li
	Fn3806(m, b+5984, b+2800, 149152, 1505240)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = co
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cp
	cq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cn
	fq = Fn3804(m, b+2784, b+2768)
	a = m.M
	if fq != 0 {
		goto am
	}
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[1]))
	ft = Fn3674(m, fr, 6)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = ft + fu
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fs + 786
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = l
	cr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = l
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = l
	Fn590(m, b+3824, b+2720, l1, b+2704, b+2688, b+2672, b+2656)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto b
an:
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	d = aA + l1
	aj = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))))
	Fn585(m, b+3776, l1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = C
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = uint8(eh)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = 0
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iR
	Fn603(m, b+5984, l1, b+2608, b+2592)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = C
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))))
	mW = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = base.I64_extend_i32_u(W) & 255
	if 1 < uint32((W+-1)&255) {
		goto ao
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto G
	}
j:
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = i5
	Fn3806(m, b+3872, b+2480, 159616, 1505384)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i9
	Fn3806(m, b+5984, b+2464, 147208, 1505456)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ac
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ac
	Fn582(m, l3, l1, b+2448, b+2432)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jd
	Fn3806(m, b+5984, b+2416, 159616, 1505528)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bI
	je = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jf
	Fn582(m, b+5984, l1, b+2400, b+2384)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jj
	Fn3806(m, b+5984, b+2368, 6328, 1505600)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bK
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jl
	Fn3806(m, b+5984, b+2352, 172656, 1505672)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = bN
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bM
	Fn584(m, b+3520, l1, b+2336, b+2320)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jp
	ew = Fn3786(m, b+2304, 172576, 4)
	a = m.M
	if ew == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	O = l3
H:
	j8 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = j9
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if b3 != 9 {
		goto aq
	}
	ka = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kb
	Fn1996(m, b+5984, b+1888)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kd
ar:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if ki == 1 {
		aL = b + 3872
		goto as
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kk
	Fn1523(m, b+5984, b+1872)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aL = b + 5984
as:
	F = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
au:
	if aN&4 == 0 {
		goto k
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(b4+-1) {
		goto av
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) == 1 {
		goto I
	}
k:
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ca
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ca
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ks
	aP = Fn3804(m, b+1776, b+1760)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 2
	if aP != 0 {
		goto aw
	}
	c2 = float64(1)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = c2
	aQ = b + 3840
	if aP != 0 {
		I = aQ
		goto l
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ku
	Fn3806(m, b+5984, b+1744, 88560, 1506248)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cc
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = kv
	if base.I32_wrap_i64(cc) != 6 {
		goto ay
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kx
	Fn1927(m, b+2928, b+1648)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(cd+-1) {
		goto az
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto J
	}
K:
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	m3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cj
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cj
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kV
	Fn1947(m, b+5984, b+1536, b+1520, b+1504)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = kX
L:
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = m4
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = uint8(ck)
	if uint32(base.I32_wrap_i64(ck)) < 3 {
		goto aA
	}
	Fn3723(m, l1)
	a = m.M
aA:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = kZ
	I = aQ
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = C
	k0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = k1
	if b3 != 9 {
		goto aB
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k3
	Fn1996(m, b+5984, b+1472)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = k5
aC:
	la = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if la == 1 {
		aR = b + 3856
		goto aD
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lc
	Fn1523(m, b+5984, b+1456)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aR = b + 5984
aD:
	G = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
aF:
	if aT&32 == 0 {
		goto aG
	}
	e7 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = uint8(e7)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = 4607182418800017408
	goto b
B:
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = z
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	f = e + l1
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = bd
	be = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = be
	ar = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = bd
	if 33030144 <= uint32(b+5984) {
		goto M
	}
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ds-(b+5984)) < 131073 {
		goto M
	}
	Fn1427(m, b+5984)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
M:
	du = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = uint8(du)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = 0
	Fn3723(m, l1)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gP
	Fn603(m, b+5984, l1, b+1328, b+1312)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = z
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))))
	ag = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.I64_extend_i32_u(R) & 255
	if 1 < uint32((R+-1)&255) {
		goto aH
	}
	cL = float64(0)
	if base.F64_gt(ag, cL)|base.F64_lt(ag, cL) != 1 {
		goto m
	}
	goto c
d:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = a9
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gF
	ba = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a9
	dp = Fn3804(m, b+2880, b+2864)
	a = m.M
	if dp != 0 {
		goto al
	}
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bb
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gH
	bc = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bb
	dq = Fn3804(m, b+2640, b+2624)
	a = m.M
	if dq != 0 {
		goto an
	}
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gL
	Fn603(m, b+5984, l1, b+1440, b+1424)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
V:
	Q = base.I32_trunc_sat_f64_u(P)
	L = base.I32_wrap_i64(aa)
	do = base.B2i32(L != 1)
	if L != 1 {
		goto aI
	}
	if Q == 3 {
		goto B
	}
aI:
	if L != 1 {
		goto aJ
	}
	if Q == 5 {
		goto C
	}
aJ:
	if L != 1 {
		goto d
	}
	if Q == 4 {
		goto W
	}
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = z
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
	ah = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.I64_extend_i32_u(S) & 255
	if 1 < uint32((S+-1)&255) {
		goto aK
	}
	cM = float64(0)
	if base.F64_gt(ah, cM)|base.F64_lt(ah, cM) != 1 {
		goto n
	}
	goto c
aH:
	if R&255 == 0 {
		goto m
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gR
	dw = Fn3680(m, b+1296)
	a = m.M
	if dw != 0 {
		goto c
	}
	goto m
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = z
	cN = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(l2))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(h)
	T = base.I32_trunc_sat_f64_u(cN)
	if h != 7 {
		goto aL
	}
	if T == 0 {
		goto h
	}
aL:
	i = e + T
	ai = base.F64_convert_i32_u(T)
	dy = base.B2i32(h != 72)
	dz = base.B2i32(h&127 != 67)
	g = float64(0)
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = g
	if h != 72 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(dA)
aO:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gW != 1 {
		goto N
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if gX != 1 {
		goto N
	}
	mO = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	mP = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	if base.F64_lt(mO, mP) != 0 {
		goto O
	}
	goto h
aK:
	if S&255 == 0 {
		goto n
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gT
	dx = Fn3680(m, b+1280)
	a = m.M
	if dx != 0 {
		goto c
	}
	goto n
aN:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gV
	Fn2465(m, b+3840, b+1264)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aO
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	if h != 72 {
		goto aP
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto P
	}
	q = base.I32_trunc_sat_f64_u(g)
aQ:
	if 2147483646 < uint32(q) {
		goto Q
	}
	if base.F64_ne(g, base.F64_convert_i32_u(q)) != 0 {
		goto Q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dE) <= uint32(q) {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(dF) <= uint32(q) {
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = *(*int64)(unsafe.Add(a, uint32(e+dG+q<<3)))
	if w == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(w) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = w
p:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bg
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hi
	if base.I32_wrap_i64(bg) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = ai
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bh
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hj
	Fn2157(m, b+3792, b+1120, q)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
aS:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = hl
q:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = hn
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	A = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = A
	if h != 72 {
		goto aT
	}
	if base.F64_gt(A, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto R
	}
	r = base.I32_trunc_sat_f64_u(A)
aU:
	if 2147483646 < uint32(r) {
		goto S
	}
	if base.F64_ne(A, base.F64_convert_i32_u(r)) != 0 {
		goto S
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dL) <= uint32(r) {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(dM) <= uint32(r) {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int64)(unsafe.Add(a, uint32(e+dN+r<<3)))
	if x == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(x) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = x
s:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bk
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = hG
	if base.I32_wrap_i64(bk) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = ai
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bl
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hH
	Fn2157(m, b+3760, b+1008, r)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
aW:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hJ
t:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hL
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	B = base.F64_add(g, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = B
	if h != 72 {
		goto aX
	}
	if base.F64_gt(B, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto T
	}
	s = base.I32_trunc_sat_f64_u(B)
aY:
	if 2147483646 < uint32(s) {
		goto U
	}
	if base.F64_ne(B, base.F64_convert_i32_u(s)) != 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(dS) <= uint32(s) {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(dT) <= uint32(s) {
		goto u
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int64)(unsafe.Add(a, uint32(e+dU+s<<3)))
	if y == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(y) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = y
v:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bo
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = h4
	if base.I32_wrap_i64(bo) != 0 {
		goto a0
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ai
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bp
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h5
	Fn2157(m, b+5984, b+896, s)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = h7
a0:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = h9
w:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = id
	Fn588(m, b+5984, l1, b+880, b+864)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ig
	Fn3806(m, b+3824, b+848, 156784, 1504160)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ii
	Fn3806(m, b+5984, b+832, 162056, 1504232)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ab
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bq
	if base.I32_wrap_i64(ab) == 7 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = 4607182418800017408
a2:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ik
	Fn3806(m, b+5984, b+816, 196696, 1504304)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = br
	d3 = Fn3774(m, 209056)
	a = m.M
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bt
	cP = base.F64_convert_i32_u(d3)
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = cP
	d4 = Fn3774(m, 209088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bt
	cQ = base.F64_convert_i32_u(d4)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = cQ
	aw = 2
	Fn1511(m, b+3712, aw)
	a = m.M
	mR = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	H = e + base.I32_trunc_sat_f64_u(mR)
	d5 = 18504
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(d5)
	*(*float64)(unsafe.Add(a, uint32(H)+32)) = cQ
	*(*float64)(unsafe.Add(a, uint32(H)+24)) = cP
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if ax != 0 {
		goto a3
	}
	d6 = Fn3774(m, 209120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(d6)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	il = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = in
	Fn2020(m, b+5984, b+800, 1081160, b+784)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
a4:
	io = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ip
	U = *(*int32)(unsafe.Add(a, uint32(b)+3784))
	if U < 6 {
		goto x
	}
	mS = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mS) == 0) != 0 {
		goto x
	}
	if U|128 == 195 {
		goto x
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bv
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ir
	bw = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	Fn1765(m, b+3680, b+768, b+752)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
a5:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bx
	by = 4686426970592903168
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bx
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iv
	Fn1710(m, b+3664, b+736, b+720)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if V < 6 {
		goto y
	}
	mT = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mT) == 0) != 0 {
		goto y
	}
	if V|128 == 195 {
		goto y
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bz
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ix
	bA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	Fn1765(m, b+3648, b+704, b+688)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
a6:
	bB = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bC
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	Fn1710(m, b+5984, b+672, b+656)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	mU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ay = 3
	Fn1511(m, b+3632, ay)
	a = m.M
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	t = e + base.I32_trunc_sat_f64_u(mV)
	ec = 49921
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(ec)
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(iC)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 4686426420837089280
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = mU
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if az != 0 {
		goto a7
	}
	ed = Fn3774(m, 209200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(ed)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iF
	Fn2020(m, b+5984, b+640, 1081232, b+624)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
a8:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iN
	Fn2469(m, b+5984, b+608, b+592, b+576, b+560)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
a9:
	g = base.F64_add(g, float64(3))
	goto aM
N:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g1
	dC = Fn3800(m, b+1248, b+1232)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != -1 {
		goto h
	}
	goto O
o:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bf
	goto p
aP:
	if h&127 != 67 {
		goto ba
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g9
	Fn1679(m, b+5984, b+1184, b+1168)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = hb
	goto q
P:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bb
	}
	as = 0
bc:
	q = as
	goto aQ
bb:
	as = -1
	goto bc
Q:
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = g5
	Fn2471(m, b+3808, b+1152, b+1136)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto q
aR:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto p
ba:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hf
	Fn2471(m, b+5984, b+1216, b+1200)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = hh
	goto q
r:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bj
	goto s
aT:
	if h&127 != 67 {
		goto bd
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hx
	Fn1679(m, b+5984, b+1072, b+1056)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hz
	goto t
R:
	if base.F64_gt(A, float64(0)) != 0 {
		goto be
	}
	at = 0
bf:
	r = at
	goto aU
be:
	at = -1
	goto bf
S:
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hr
	Fn2471(m, b+5984, b+1040, b+1024)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = ht
	goto t
aV:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto s
bd:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hD
	Fn2471(m, b+5984, b+1104, b+1088)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hF
	goto t
u:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bn
	goto v
aX:
	if h&127 != 67 {
		goto bg
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hV
	Fn1679(m, b+5984, b+960, b+944)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hX
	goto w
T:
	if base.F64_gt(B, float64(0)) != 0 {
		goto bh
	}
	au = 0
bi:
	s = au
	goto aY
bh:
	au = -1
	goto bi
U:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hP
	Fn2471(m, b+5984, b+928, b+912)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = hR
	goto w
aZ:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto v
bg:
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h1
	Fn2471(m, b+5984, b+992, b+976)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = h3
	goto w
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 2
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	av = base.I32_trunc_sat_f64_u(mQ)
	if av != 0 {
		goto bj
	}
	cO = float64(0)
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = cO
	if av == 0 {
		goto a9
	}
	goto a2
bj:
	cO = float64(1)
	goto bk
a3:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(ax)
	goto a4
x:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = it
	goto a5
y:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = iz
	goto a6
a7:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(az)
	goto a8
bl:
	Fn3694(m, 42, 85048)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn3694(m, 42, 85048)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn3694(m, 42, 85048)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ek == 0 {
		goto bn
	}
	bE = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bF
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bF
	Fn1777(m, b+5984, b+2560, b+2544, -1554927784)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bG
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iW
	if bG == 1 {
		aB = b + 3632
		goto bo
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iY
	Fn1523(m, b+3072, b+2528)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	aB = b + 3072
bo:
	D = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
bq:
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_s(aD | 4)
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bH
	Fn1559(m, b+5984, b+2512, 48512, b+2496, 1505312, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = i3
	goto j
ao:
	if W&255 == 0 {
		goto j
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iT
	ej = Fn3680(m, b+2576)
	a = m.M
	if ej == 0 {
		goto j
	}
	goto G
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		aC = 0
		goto br
	}
	cT = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), cT)), D)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bs
	}
	cU = ak
bt:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
br:
	aD = aC
	goto bq
bs:
	cU = base.F64_add(ak, cT)
	goto bt
ap:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jr
	Fn3806(m, b+3856, b+2288, 149152, 1505744)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = jt
	if a7 == 0 {
		goto bm
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bO
	bP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bP
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bP
	Fn1559(m, b+5984, b+2272, 149152, b+2256, 1505816, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jz
	Fn3806(m, b+5984, b+2240, 146088, 1505888)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = C
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = uint8(eA)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bQ
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = Fn3674(m, eB, 6)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = aE + eD
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eC + 793
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(aE)
	bS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bS
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = p
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bT
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = p
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bU
	Fn631(m, b+5984, b+2224, l1, b+2208, b+2192, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = C
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bV
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bW
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jP
	mX = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bW
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jR
	eF = Fn3804(m, b+2064, b+2048)
	a = m.M
	if eF == 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 0
bv:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jZ
	aG = Fn3804(m, b+2016, b+2000)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 2
	if aG != 0 {
		goto bw
	}
	cV = float64(1)
bx:
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = cV
	aH = b + 3728
	if aG != 0 {
		O = aH
		goto H
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 0 {
		goto bl
	}
	bX = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bY
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bY
	Fn1777(m, b+5984, b+1984, b+1968, -1554927784)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bZ
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = j2
	if bZ == 1 {
		aI = b + 3632
		goto by
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = j4
	Fn1523(m, b+3072, b+1952)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aI = b + 3072
by:
	E = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bA:
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(aK | 32)
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b0
	Fn1559(m, b+5984, b+1936, 48512, b+1920, 1505960, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = b1
	O = aH
	goto H
bu:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if eG != 72 {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	mY = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	eH = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(mY))))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(eH)
bC:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = jV
	goto bv
bB:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jT
	Fn2465(m, b+3728, b+2032)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto bC
bw:
	cV = float64(0)
	goto bx
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		aJ = 0
		goto bD
	}
	cW = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), cW)), E)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bE
	}
	cX = al
bF:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
bD:
	aK = aJ
	goto bA
bE:
	cX = base.F64_add(al, cW)
	goto bF
aq:
	ke = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = kf
	Fn3806(m, b+5984, b+1904, 48512, 1506032)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kh
	goto ar
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		aM = 0
		goto bG
	}
	cY = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), cY)), F)
	if base.F64_lt(am, float64(0)) != 0 {
		goto bH
	}
	cZ = am
bI:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cZ))
bG:
	aN = aM
	goto au
bH:
	cZ = base.F64_add(am, cY)
	goto bI
I:
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ko
	Fn3806(m, b+5984, b+1840, 159616, 1506104)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = b5
	Fn3806(m, b+5984, b+1824, 209040, 1506176)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = b8
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b7
	Fn591(m, b+5984, l1, b+1808, b+1792)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = mZ
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))) = uint8(b9)
	aO = b + 3776
	if uint32(base.I32_wrap_i64(b9)) < 3 {
		I = aO
		goto l
	}
	Fn3723(m, l1)
	a = m.M
	I = aO
	goto l
av:
	if b4 == 0 {
		goto k
	}
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = km
	eQ = Fn3680(m, b+1856)
	a = m.M
	if eQ == 0 {
		goto k
	}
	goto I
aw:
	c2 = float64(0)
	goto ax
ay:
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kK
	Fn3806(m, b+5984, b+1728, 26592, 1694888)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = m1
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	m2 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ch
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ci
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ch
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ci
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kQ
	Fn2469(m, b+5984, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto L
J:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = kB
	Fn3806(m, b+3744, b+1616, 26592, 1506320)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cf
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	m0 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cg
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cg
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = kG
	Fn2469(m, b+5984, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = kI
	goto L
az:
	if cd == 0 {
		goto K
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kz
	eY = Fn3680(m, b+1632)
	a = m.M
	if eY == 0 {
		goto K
	}
	goto J
aB:
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k7
	Fn3806(m, b+5984, b+1488, 48512, 1506392)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = k9
	goto aC
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		aS = 0
		goto bJ
	}
	c5 = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), c5)), G)
	if base.F64_lt(an, float64(0)) != 0 {
		goto bK
	}
	c6 = an
bL:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c6))
bJ:
	aT = aS
	goto aF
bK:
	c6 = base.F64_add(an, c5)
	goto bL
aG:
	if N&127 != 67 {
		goto bM
	}
	n = base.I32_trunc_sat_f64_u(aj)
	e8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if e8 != n {
		goto bN
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = e9
bN:
	fa = *(*int32)(unsafe.Add(a, _consts[9]))
	if fa != n {
		goto bO
	}
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = fb
bO:
	fc = *(*int32)(unsafe.Add(a, _consts[11]))
	if fc != n {
		goto bP
	}
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fd
bP:
	fe = *(*int32)(unsafe.Add(a, _consts[13]))
	if fe != n {
		goto bQ
	}
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = ff
bQ:
	fg = *(*int32)(unsafe.Add(a, _consts[15]))
	if fg != n {
		goto bR
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fh
bR:
	fi = *(*int32)(unsafe.Add(a, _consts[17]))
	if fi != n {
		goto bS
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fj
bS:
	fk = *(*int32)(unsafe.Add(a, _consts[19]))
	if fk != n {
		goto bT
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fl
bT:
	fm = *(*int32)(unsafe.Add(a, _consts[21]))
	if fm != n {
		goto bU
	}
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fn
bU:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = aj
	goto g
bM:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = aj
	if uint32(N&255) < 3 {
		goto b
	}
	goto g
am:
	ln = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lq
	Fn603(m, b+3824, l1, b+2752, b+2736)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
E:
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lH
	Fn3806(m, b+5984, b+496, 156784, 1504592)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ct
	Fn3806(m, b+5984, b+480, 162056, 1504664)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lJ
	X = b + 3808
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	m6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = base.I32_trunc_sat_f64_u(m6)
	if aW != 0 {
		goto bV
	}
	c7 = float64(0)
bW:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = c7
	if aW == 0 {
		goto aj
	}
	goto ai
bV:
	c7 = float64(1)
	goto bW
F:
	lP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lQ
	Fn3806(m, b+5984, b+400, 99032, 1504880)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cA
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = lR
	if base.I32_wrap_i64(cA) == 0 {
		goto af
	}
	cB = 4685169679046541312
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cC
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	Fn1559(m, b+5984, b+384, 177336, b+368, 1504952, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lZ
	Fn3806(m, b+5984, b+352, 196696, 1505024)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = l5
	fK = Fn3774(m, 209240)
	a = m.M
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cD
	da = base.F64_convert_i32_u(fK)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = da
	fL = Fn3774(m, 209272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cD
	db = base.F64_convert_i32_u(fL)
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = db
	aY = 2
	Fn1511(m, b+3696, aY)
	a = m.M
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	J = e + base.I32_trunc_sat_f64_u(m7)
	fM = 18504
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(fM)
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = db
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = da
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if aZ != 0 {
		goto bX
	}
	fN = Fn3774(m, 209304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(fN)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cE
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l8
	Fn2020(m, b+5984, b+336, 1081304, b+320)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
bY:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = ma
	a0 = 3
	Fn1511(m, b+5984, a0)
	a = m.M
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = mc
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	u = e + base.I32_trunc_sat_f64_u(m8)
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(fP)
	fQ = 50115
	*(*uint16)(unsafe.Add(a, uint32(u)+17)) = uint16(fQ)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 4686426420837089280
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = 4686432743028948992
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if a1 != 0 {
		goto bZ
	}
	fR = Fn3774(m, 209376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(fR)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	md = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mf
	Fn2020(m, b+5984, b+304, 1081376, b+288)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
b0:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mj = *(*int64)(unsafe.Add(a, uint32(l2)))
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mi
	Fn2469(m, b+5984, b+272, b+256, b+240, b+224)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	mo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mr
	Fn3806(m, b+5984, b+208, 196696, 1505096)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ms
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = m9
	fV = Fn3774(m, 209416)
	a = m.M
	fW = Fn3774(m, 209448)
	a = m.M
	a2 = 2
	Fn1511(m, b+3600, a2)
	a = m.M
	na = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	K = e + base.I32_trunc_sat_f64_u(na)
	fX = 18504
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(fX)
	*(*float64)(unsafe.Add(a, uint32(K)+32)) = base.F64_convert_i32_u(fW)
	*(*float64)(unsafe.Add(a, uint32(K)+24)) = base.F64_convert_i32_u(fV)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if a3 != 0 {
		goto b1
	}
	fY = Fn3774(m, 209480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(fY)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mv
	Fn2020(m, b+5984, b+192, 1081448, b+176)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
b2:
	a4 = 3
	Fn1511(m, b+3568, a4)
	a = m.M
	nb = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	v = e + base.I32_trunc_sat_f64_u(nb)
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(f0)
	f1 = 50115
	*(*uint16)(unsafe.Add(a, uint32(v)+17)) = uint16(f1)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = 4686426420837089280
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = 4686388212808024064
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if a5 != 0 {
		goto b3
	}
	f2 = Fn3774(m, 209512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(f2)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cH
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = my
	Fn2020(m, b+5984, b+160, 1081520, b+144)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
b4:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mC = *(*int64)(unsafe.Add(a, uint32(l2)))
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mB
	Fn2469(m, b+5984, b+128, b+112, b+96, b+80)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto i
ak:
	if af == 0 {
		goto i
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lO
	fG = Fn3680(m, b+416)
	a = m.M
	if fG == 0 {
		goto i
	}
	goto F
bX:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(aZ)
	goto bY
bZ:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(a1)
	goto b0
b1:
	*(*uint16)(unsafe.Add(a, uint32(K)+6)) = uint16(a3)
	goto b2
b3:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(a5)
	goto b4
e:
	gc = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = uint8(gc)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = 4607182418800017408
	goto f
X:
	if Z&255 == 0 {
		goto f
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mM
	gb = Fn3680(m, b+1376)
	a = m.M
	if gb == 0 {
		goto f
	}
	goto e
	goto e
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) {
	a := m.M
	var j2, b, j3, j4, j5, af, d, j6, j7, j8, cf, cg, ch, ay, j9, ci int32
	var cj, ka, ck, cl, cm, cn, co, az, al, kb, kc, kd, ke, ah, kf, cp int32
	var am, cq, kg, cr, g, kh, ki, cs, kj, kk, kl, km, kn, ko, kp, aA int32
	var kq, ct, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, cu, cv int32
	var cw, aB, an, kD, kE, kF, ao, aC, kG, kH, kI, kJ, kK, cx, cy, kL int32
	var kM, kN, cz, kO, cA, cB, kP, kQ, kR, cC, kS, kT, kU, kV, kW, kX int32
	var kY, kZ, k0, k1, k2, cD, k3, k4, k5, k6, k7, k8, k9, la, lb, cE int32
	var lc, cF, ld, aD, cG, cH, le, cI, lf, aE, cJ, cK, lg, cL, lh, aF int32
	var cM, cN, li, cO, lj, aG, cP, cQ, lk, cR, ll, aH, cS, cT, lm, cU int32
	var ln, aI, cV, cW, lo, cX, lp, aJ, cY, cZ, lq, c0, lr, aK, c1, c2 int32
	var ls, c3, lt, aL, c4, c5, lu, c6, lv, aM, c7, c8, lw, c9, lx, aN int32
	var da, db, ly, dc, lz, aO, dd, de, lA, df, lB, aP, dg, dh, lC, di int32
	var lD, aQ, dj, dk, lE, dl, lF, aR, dm, dn, lG, lH, lI, lJ, lK, lL int32
	var lM, do, lN, dp, lO, aS, dq, dr, lP, ds, lQ, aT, dt, du, lR, dv int32
	var lS, aU, dw, dx, lT, dy, lU, aV, dz, dA, lV, dB, lW, aW, dC, dD int32
	var lX, dE, lY, aX, dF, dG, lZ, dH, ma, aY, dI, dJ, mb, dK, mc, aZ int32
	var dL, dM, md, dN, me, a0, dO, dP, mf, dQ, mg, a1, dR, dS, mh, dT int32
	var mi, a2, dU, dV, mj, dW, mk, a3, dX, dY, ml, dZ, mm, a4, d0, d1 int32
	var mn, d2, mo, a5, d3, d4, mp, mq, mr, ms, mt, mu, d5, mv, d6, mw int32
	var a6, d7, d8, mx, d9, my, a7, ea, eb, mz, ec, mA, a8, ed, ee, mB int32
	var ef, mC, a9, eg, eh, mD, ei, mE, ba, ej, ek, mF, el, mG, bb, em int32
	var en, mH, eo, mI, bc, ep, eq, mJ, er, mK, bd, es, et, mL, eu, mM int32
	var be, ev, ew, mN, ex, mO, bf, ey, ez, mP, eA, mQ, bg, eB, eC, mR int32
	var eD, mS, bh, eE, eF, mT, eG, mU, bi, eH, eI, mV, eJ, mW, bj, eK int32
	var eL, mX, mY, mZ, m0, m1, m2, m3, m4, m5, eM, m6, m7, m8, m9, na int32
	var bk, eN, eO, eP, bl, ap, nb, nc, nd, e, aq, eQ, ne, nf, ng, eR int32
	var nh, ni, bm, nj, nk, nl int32
	var c, nm, bn, nn, no, np, nq, nr, ns, bo, h, nt, nu, nv, nw, nx int64
	var ny, ai, eS, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL int64
	var nM, nN, eT, nO, nP, nQ, nR, eU, eV, ar, eW, nS, nT, nU, nV, nW int64
	var nX, eX, eY, eZ, nY, e0, e1, nZ, n0, e2, n1, n2, e3, n3, n4, e4 int64
	var e5, e6, e7, n5, n6, n7, n8, e8, e9, fa, fb, n9, oa, ob, oc, od int64
	var oe, fc, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, fd int64
	var os, ot, ou, fe, ff, fg, fh, bp, bq, ov, ow, fi, fj, ox, oy, oz int64
	var oA, fk, fl, fm, as, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, fn int64
	var fo, fp, at, oL, oM, oN, oO, oP, oQ, fq, oR, oS, oT, fr, oU, oV int64
	var oW, oX, oY, fs, oZ, o0, ft, o1, o2, fu, fv, fw, fx, o3, o4, o5 int64
	var o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, fy int64
	var fz, pl, pm, fA, pn, po, pp, pq, fB, pr, ps, pt, pu, pv, pw, px int64
	var fC, py, pz, pA, pB, pC, fD, fE, fF, fG, fH, pD, pE, pF, pG, pH int64
	var pI, pJ, pK, fI, fJ, fK, fL, fM, fN, fO, pL, pM, fP, pN, pO, pP int64
	var pQ, fQ, pR, pS, pT, pU, pV, pW, pX, fR, pY, pZ, p0, p1, p2, fS int64
	var au, p3, fT, fU, fV, fW, br, fX, fY, fZ, f0, f1, bs, f2, f3, f4 int64
	var f5, bt, f6, f7, f8, f9, ga, bu, gb, gc, gd, ge, gf, bv, gg, gh int64
	var gi, gj, gk, bw, gl, gm, gn, gp, gq, bx, gr, gs, gt, gu, gv, by int64
	var gw, gx, gy, gz, gA, bz, gB, gC, gD, gE, gF, bA, gG, gH, gI, gJ int64
	var gK, bB, gL, gM, gN, gO, gP, bC, gQ, gR, gS, gT, gU, bD, gV, gW int64
	var gX, gY, gZ, bE, g0, g1, g2, g3, g4, bF, p4, p5, p6, p7, p8, p9 int64
	var qa, qb, g5, qc, qd, g6, g7, g8, g9, qe, qf, ha, qg, qh, qi, qj int64
	var qk, hb, aj, hc, hd, he, hf, hg, hh, bG, hi, hj, hk, hl, hm, bH int64
	var hn, ho, hp, hq, hr, bI, hs, ht, hu, hv, hw, bJ, hx, hy, hz, hA int64
	var bK, hB, hC, hD, hE, bL, hF, hG, hH, hI, bM, hJ, hK, hL, hM, bN int64
	var hN, hO, hP, hQ, bO, hR, hS, hT, hU, bP, hV, hW, hX, hY, bQ, hZ int64
	var h0, h1, h2, h3, bR, h4, h5, h6, h7, h8, bS, h9, ia, ib, ic, id int64
	var bT, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz int64
	var qA, ie, qB, qC, qD, qE, qF, ig, ak, ih, ii, ij, ik, il, im, bU int64
	var in, io, ip, iq, ir, bV, is, it, iu, iv, iw, bW, ix, iy, iz, iA int64
	var iB, bX, iC, iD, iE, iF, iG, bY, iH, iI, iJ, iK, iL, bZ, iM, iN int64
	var iO, iP, iQ, b0, iR, iS, iT, iU, iV, b1, iW, iX, iY, iZ, i0, b2 int64
	var i1, i2, i3, i4, b3, i5, i6, i7, i8, b4, i9, ja, jb, jc, jd, b5 int64
	var je, jf, jg, jh, ji, b6, jj, jk, jl, jm, jn, b7, qG, qH, qI, qJ int64
	var qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ int64
	var q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, jo, rc, rd, re int64
	var rf, jp, rg, rh, ri, rj, rk, rl, rm, jq, rn, ro, rp, rq, rr, rs int64
	var rt, ru, rv, rw, rx, ry, rz, jr, rA, rB, rC, rD, rE, js, av, rF int64
	var rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV int64
	var rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, jt, ju, jv int64
	var r9, sa, sb, sc, sd, se, sf, aw, sg, sh, si, sj, sk, sl, sm, sn int64
	var so, sp, sq, sr, ss, st, jw, su, sv, jx, sw, sx, sy, sz, sA, sB int64
	var sC, sD, sE, jy int64
	var sF, b8, ag, jz, b9, jA, f, sG, ac, jB, ca, jC, sH, ad, jD, cb float64
	var jE, ab, sI, sJ, sK, sL, sM, sN, sO, jF, jG, sP, i, jH, cc, jI float64
	var jJ, sQ, sR, jK, sS, sT, ae, jL, cd, jM, jN, sU, sV, jO, sW, jP float64
	var ce, sX, sY, jQ, jR, j, k, jS, jT, sZ, s0, l, n, o, p, q float64
	var r, s, jU, jV, s1, s2, s3, t, u, v, w, x, y, z, A, B float64
	var C, D, E, F, G, s4, H, I, J, K, L, N, O, s5, P, Q float64
	var R, S, T, U, V, W, X, Y, Z, aa, jW, jX, s6, s7, jY, s8 float64
	var jZ, ax, j0, j1 float64
	j2 = m.G0
	b = j2 - 5536
	m.G0 = b
	if 33030144 <= uint32(b+3472) {
		goto ab
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j3-(b+3472)) < 131073 {
		goto ab
	}
	Fn1427(m, b+3472)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
ab:
	c = 0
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
	j5 = 0
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	d = af + l1
	sF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	nm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = nm
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = sF
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(bn) == j5 {
		goto bR
	}
	nn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = nq
	Fn1559(m, b+5520, b+2200, 148488, b+2184, 1506608, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ns
	Fn3806(m, b+5520, b+2168, 148856, 1506680)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bo
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = b8
	h = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if h == 1 {
		cf = l9
		goto bS
	}
	nt = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nu
	Fn1523(m, b+5520, b+2152)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	cf = b + 5520
bS:
	ag = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto bT
	}
	ch = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 2
	f = *(*float64)(unsafe.Add(a, uint32(l9)))
	ay = base.B2i32(h == 1) & base.F64_eq(f, base.F64_convert_i32_u(ch&335544064))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 0
	if ay != 0 {
		goto ac
	}
	if bo == 1 {
		ac = b8
		goto bV
	}
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = nw
	Fn1523(m, b+5520, b+2136)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	sG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ac = sG
bV:
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) == 0 {
		goto bW
	}
	cj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
bX:
	if cj&8192 != 0 {
		goto ac
	}
	if bo == 1 {
		ad = b8
		goto bY
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ny
	Fn1523(m, b+5520, b+2120)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	sH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ad = sH
bY:
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto bZ
	}
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
b0:
	cm = 16785408
	if cl&cm != cm {
		goto ad
	}
ac:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[42]))))
	az = cn * 12
	al = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[43])))
	kb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	if uint32(kb) <= uint32(al) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[43]))) = al + co
	kc = *(*int32)(unsafe.Add(a, _consts[45]))
	kd = 72
	*(*uint8)(unsafe.Add(a, uint32(kc+int32(uint32(al)>>4)))) = uint8(kd)
	ah = al
b2:
	kf = 0
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	am = cp + ah
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = kf
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 4
	cq = ah + 16
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	base.MemoryFill(m, cp+cq, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(af+ah))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	ab = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = ab
	sI = *(*float64)(unsafe.Add(a, uint32(d)+3688))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3696)))
	cr = 8
	Fn1511(m, b+3392, cr)
	a = m.M
	sJ = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	g = af + base.I32_trunc_sat_f64_u(sJ)
	kh = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(kh)
	ki = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(ki)
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = 33703937
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(kg)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ai
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(ah)
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = ai
	*(*float64)(unsafe.Add(a, uint32(g)+80)) = sI
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	if cs != 0 {
		goto b3
	}
	kj = Fn3774(m, 209672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(kj)
	eS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eS
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nB
	Fn2020(m, b+5520, b+2104, 1081592, b+2088)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
b4:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	kl = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = uint8(kl)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = nC
	Fn3723(m, l1)
	a = m.M
	nE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = nJ
	Fn333(m, b+5520, l1, b+2072, b+2056, b+2040)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if ay == 0 {
		goto b5
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nN
	Fn3806(m, b+5520, b+2008, 96992, 1514384)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	sK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = sK
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eT
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = nO
	Fn3806(m, b+3376, b+1992, 96928, 1514456)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if nP != 1 {
		goto b6
	}
	sL = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	if base.F64_eq(sL, float64(9)) != 0 {
		aA = b + 3424
		goto b7
	}
b6:
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = nR
	Fn3806(m, b+3344, b+1976, 156784, 1514528)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	aA = b + 3344
b7:
	eU = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eU
	Fn3806(m, b+5520, b+1960, 207984, 1514600)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ar
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = eW
	if ar != 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = 0
	i = f
d:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto b9
	}
	cy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ca:
	if h != 1 {
		goto ae
	}
	if base.F64_ne(f, base.F64_convert_i32_u(cy&62914560)) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ab
	fk = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fk
	jJ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fk
	sQ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fl
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = jJ
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fm
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fm
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = as
	Fn2475(m, b+5520, b+1496, b+1480)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = oD
	if fl == 1 {
		jK = jJ
		goto cb
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oF
	Fn1523(m, b+5520, b+1464)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	sR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	jK = sR
cb:
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if oG == 1 {
		cz = b + 3312
		goto cc
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oI
	Fn1523(m, b+2944, b+1448)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	cz = b + 2944
cc:
	sS = *(*float64)(unsafe.Add(a, uint32(cz)))
	ce = base.F64_sub(jK, sS)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = ce
	fq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fq
	oR = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fq
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = oT
	Fn662(m, b+5520, l1, b+1352, b+1336)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fr
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = oU
	if base.I32_wrap_i64(fr) != 7 {
		goto cd
	}
	sX = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	if base.I32_trunc_sat_f64_u(sX) == 0 {
		goto ad
	}
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ab
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = f
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto ce
	}
	Fn3723(m, l1)
	a = m.M
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = ab
	oV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = oY
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fs
	sY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = sY
	if fs != 6 {
		goto cf
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o0
	Fn1927(m, b+2912, b+1032)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(ft+-1) {
		goto cg
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	jR = float64(0)
	if base.F64_gt(jQ, jR)|base.F64_lt(jQ, jR) == 1 {
		goto ag
	}
ah:
	qO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rb
	Fn3806(m, b+2656, b+712, 209624, 1082240)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(jo+-1) {
		goto ch
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	jX = float64(0)
	if base.F64_gt(jW, jX)|base.F64_lt(jW, jX) != 1 {
		goto e
	}
ci:
	ax = float64(209984)
	av = 195
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ax
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	eO = 72
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(eN<<1)+uint32(_consts[42]))))
	bl = eN * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[43])))
	nb = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	if uint32(nb) <= uint32(ap) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[43]))) = ap + eP
	nc = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*uint8)(unsafe.Add(a, uint32(nc+int32(uint32(ap)>>4)))) = uint8(eO)
	e = ap
ck:
	aq = af + e
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 15
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = e + 16
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = eQ
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rG
	Fn3768(m, e, eQ, b+488)
	a = m.M
	rH = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = rI
	Fn3768(m, e, 1, b+472)
	a = m.M
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rK
	Fn3768(m, e, 2, b+456)
	a = m.M
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rM
	Fn3768(m, e, 3, b+440)
	a = m.M
	rN = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rO
	Fn3768(m, e, 4, b+424)
	a = m.M
	rP = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rQ
	Fn3768(m, e, 5, b+408)
	a = m.M
	rR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = rS
	Fn3768(m, e, 6, b+392)
	a = m.M
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rU
	Fn3768(m, e, 7, b+376)
	a = m.M
	rV = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rW
	Fn3768(m, e, 8, b+360)
	a = m.M
	rX = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = rY
	Fn3768(m, e, 9, b+344)
	a = m.M
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r0
	Fn3768(m, e, 10, b+328)
	a = m.M
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r2
	Fn3768(m, e, 11, b+312)
	a = m.M
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r4
	Fn3768(m, e, 12, b+296)
	a = m.M
	r5 = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r6
	Fn3768(m, e, 13, b+280)
	a = m.M
	r7 = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r8
	Fn3768(m, e, 14, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = 15
	jt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jt
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(e)
	ju = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ju
	jv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jv
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jt
	sb = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sb
	Fn1776(m, b+5520, b+248, b+232, b+216)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = sd
cl:
	se = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = sf
cm:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aw
	sg = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	si = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sj
	Fn2464(m, b+5520, b+200, b+184, b+168)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = sl
	ng = *(*int32)(unsafe.Add(a, uint32(b)+3384))
	if ng == 0 {
		goto cn
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sp
	eR = 1
	Fn1559(m, b+3280, b+152, 148464, b+136, 1517984, eR)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = st
	jw = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if 1 < uint64(jw+-1) {
		goto co
	}
	j0 = *(*float64)(unsafe.Add(a, uint32(l13)))
	j1 = float64(0)
	bm = base.F64_gt(j0, j1) | base.F64_lt(j0, j1) ^ 1
ai:
	jx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jx
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(bm)
	sw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	sB = *(*int64)(unsafe.Add(a, uint32(l10)))
	sC = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sA
	Fn663(m, b+5520, l1, b+104, b+88, b+72, b+56)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nk == 0 {
		goto cp
	}
	sD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sE
g:
	m.G0 = b + 5536
	return
a:
	return
cn:
	Fn3694(m, 42, 85048)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ih = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = -2190227162529792
	P = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	ij = ii + -1
	if 3 < uint64(ij) {
		goto h
	}
	switch base.I32_wrap_i64(ij) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto cq
	}
	ik = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(ik) {
		goto cr
	}
	il = ik
cs:
	bU = il
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bU
	Q = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	in = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	io = in + -1
	if 3 < uint64(io) {
		goto i
	}
	switch base.I32_wrap_i64(io) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ct
	}
	ip = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(ip) {
		goto cu
	}
	iq = ip
cv:
	bV = iq
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bV
	R = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	is = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	it = is + -1
	if 3 < uint64(it) {
		goto j
	}
	switch base.I32_wrap_i64(it) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto cw
	}
	iu = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(iu) {
		goto cx
	}
	iv = iu
cy:
	bW = iv
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bW
	S = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	iy = ix + -1
	if 3 < uint64(iy) {
		goto k
	}
	switch base.I32_wrap_i64(iy) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto cz
	}
	iz = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(iz) {
		goto cA
	}
	iA = iz
cB:
	bX = iA
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bX
	T = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	iD = iC + -1
	if 3 < uint64(iD) {
		goto l
	}
	switch base.I32_wrap_i64(iD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto cC
	}
	iE = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(iE) {
		goto cD
	}
	iF = iE
cE:
	bY = iF
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bY
	U = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	iI = iH + -1
	if 3 < uint64(iI) {
		goto m
	}
	switch base.I32_wrap_i64(iI) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto cF
	}
	iJ = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(iJ) {
		goto cG
	}
	iK = iJ
cH:
	bZ = iK
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bZ
	V = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	iN = iM + -1
	if 3 < uint64(iN) {
		goto n
	}
	switch base.I32_wrap_i64(iN) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto cI
	}
	iO = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(iO) {
		goto cJ
	}
	iP = iO
cK:
	b0 = iP
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b0
	W = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	iS = iR + -1
	if 3 < uint64(iS) {
		goto o
	}
	switch base.I32_wrap_i64(iS) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cL
	}
	iT = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(iT) {
		goto cM
	}
	iU = iT
cN:
	b1 = iU
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b1
	X = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	iX = iW + -1
	if 3 < uint64(iX) {
		goto p
	}
	switch base.I32_wrap_i64(iX) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto cO
	}
	iY = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(iY) {
		goto cP
	}
	iZ = iY
cQ:
	b2 = iZ
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b2
	i1 = fz + -1
	if 3 < uint64(i1) {
		goto q
	}
	switch base.I32_wrap_i64(i1) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cR
	}
	i2 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(i2) {
		goto cS
	}
	i3 = i2
cT:
	b3 = i3
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = b3
	i5 = fy + -1
	if 3 < uint64(i5) {
		goto r
	}
	switch base.I32_wrap_i64(i5) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cU
	}
	i6 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(i6) {
		goto cV
	}
	i7 = i6
cW:
	b4 = i7
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b4
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	ja = i9 + -1
	if 3 < uint64(ja) {
		goto s
	}
	switch base.I32_wrap_i64(ja) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto cX
	}
	jb = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(jb) {
		goto cY
	}
	jc = jb
cZ:
	b5 = jc
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b5
	Z = *(*float64)(unsafe.Add(a, uint32(l16)))
	je = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	jf = je + -1
	if 3 < uint64(jf) {
		goto t
	}
	switch base.I32_wrap_i64(jf) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto c0
	}
	jg = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(jg) {
		goto c1
	}
	jh = jg
c2:
	b6 = jh
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b6
	aa = *(*float64)(unsafe.Add(a, uint32(l17)))
	jj = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	jk = jj + -1
	if 3 < uint64(jk) {
		goto u
	}
	switch base.I32_wrap_i64(jk) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto c3
	}
	jl = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(jl) {
		goto c4
	}
	jm = jl
c5:
	b7 = jm
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b7
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qL
	Fn2513(m, b+5520, b+760, b+744, b+728, 16, b+2672)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = qN
	goto cl
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 4607182418800017408
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qu
	Fn3806(m, b+2832, b+904, 209568, 1082096)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qy
	mr = Fn3804(m, b+888, b+872)
	a = m.M
	if mr == 0 {
		goto c6
	}
	ak = -536561674144608
	goto b
c:
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = -2190227162529792
	H = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	he = hd + -1
	if 3 < uint64(he) {
		goto v
	}
	switch base.I32_wrap_i64(he) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto c7
	}
	hf = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(hf) {
		goto c8
	}
	hg = hf
c9:
	bG = hg
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bG
	I = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	hj = hi + -1
	if 3 < uint64(hj) {
		goto w
	}
	switch base.I32_wrap_i64(hj) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto da
	}
	hk = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(hk) {
		goto db
	}
	hl = hk
dc:
	bH = hl
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bH
	J = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	ho = hn + -1
	if 3 < uint64(ho) {
		goto x
	}
	switch base.I32_wrap_i64(ho) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto dd
	}
	hp = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(hp) {
		goto de
	}
	hq = hp
df:
	bI = hq
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bI
	K = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	ht = hs + -1
	if 3 < uint64(ht) {
		goto y
	}
	switch base.I32_wrap_i64(ht) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto dg
	}
	hu = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(hu) {
		goto dh
	}
	hv = hu
di:
	bJ = hv
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bJ
	hx = fO + -1
	if 3 < uint64(hx) {
		goto z
	}
	switch base.I32_wrap_i64(hx) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto dj
	}
	hy = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(hy) {
		goto dk
	}
	hz = hy
dl:
	bK = hz
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bK
	hB = fN + -1
	if 3 < uint64(hB) {
		goto A
	}
	switch base.I32_wrap_i64(hB) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto dm
	}
	hC = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(hC) {
		goto dn
	}
	hD = hC
do:
	bL = hD
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bL
	hF = fM + -1
	if 3 < uint64(hF) {
		goto B
	}
	switch base.I32_wrap_i64(hF) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto dp
	}
	hG = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(hG) {
		goto dq
	}
	hH = hG
dr:
	bM = hH
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bM
	hJ = fL + -1
	if 3 < uint64(hJ) {
		goto C
	}
	switch base.I32_wrap_i64(hJ) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto ds
	}
	hK = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(hK) {
		goto dt
	}
	hL = hK
du:
	bN = hL
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bN
	hN = fK + -1
	if 3 < uint64(hN) {
		goto D
	}
	switch base.I32_wrap_i64(hN) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto dv
	}
	hO = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(hO) {
		goto dw
	}
	hP = hO
dx:
	bO = hP
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bO
	hR = fJ + -1
	if 3 < uint64(hR) {
		goto E
	}
	switch base.I32_wrap_i64(hR) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto dy
	}
	hS = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(hS) {
		goto dz
	}
	hT = hS
dA:
	bP = hT
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bP
	hV = fI + -1
	if 3 < uint64(hV) {
		goto F
	}
	switch base.I32_wrap_i64(hV) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto dB
	}
	hW = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(hW) {
		goto dC
	}
	hX = hW
dD:
	bQ = hX
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bQ
	L = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	h0 = hZ + -1
	if 3 < uint64(h0) {
		goto G
	}
	switch base.I32_wrap_i64(h0) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto dE
	}
	h1 = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(h1) {
		goto dF
	}
	h2 = h1
dG:
	bR = h2
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bR
	N = *(*float64)(unsafe.Add(a, uint32(l16)))
	h4 = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	h5 = h4 + -1
	if 3 < uint64(h5) {
		goto H
	}
	switch base.I32_wrap_i64(h5) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto dH
	}
	h6 = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(h6) {
		goto dI
	}
	h7 = h6
dJ:
	bS = h7
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bS
	O = *(*float64)(unsafe.Add(a, uint32(l17)))
	h9 = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	ia = h9 + -1
	if 3 < uint64(ia) {
		goto I
	}
	switch base.I32_wrap_i64(ia) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto dK
	}
	ib = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(ib) {
		goto dL
	}
	ic = ib
dM:
	bT = ic
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bT
	ql = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qq
	Fn2513(m, b+5520, b+1080, b+1064, b+1048, 16, b+2384)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = qs
	goto cm
aM:
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qd
	Fn3806(m, b+5520, b+1224, 209568, 1696040)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = g7
	g8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g8
	g9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g6
	lJ = Fn3804(m, b+1208, b+1192)
	a = m.M
	if lJ == 0 {
		goto dN
	}
	aj = -536561674144608
	goto c
ad:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = au
	p3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = p3
	s3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = s3
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	fT = bn + -1
	if 3 < uint64(fT) {
		goto J
	}
	switch base.I32_wrap_i64(fT) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto dO
	}
	fU = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(fU) {
		goto dP
	}
	fV = fU
dQ:
	br = fV
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = br
	u = *(*float64)(unsafe.Add(a, uint32(l5)))
	fX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fY = fX + -1
	if 3 < uint64(fY) {
		goto K
	}
	switch base.I32_wrap_i64(fY) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto dR
	}
	fZ = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(fZ) {
		goto dS
	}
	f0 = fZ
dT:
	bs = f0
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bs
	f2 = h + -1
	if 3 < uint64(f2) {
		goto L
	}
	switch base.I32_wrap_i64(f2) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto dU
	}
	f3 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(f3) {
		goto dV
	}
	f4 = f3
dW:
	bt = f4
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bt
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	f7 = f6 + -1
	if 3 < uint64(f7) {
		goto M
	}
	switch base.I32_wrap_i64(f7) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto dX
	}
	f8 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(f8) {
		goto dY
	}
	f9 = f8
dZ:
	bu = f9
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bu
	w = *(*float64)(unsafe.Add(a, uint32(l7)))
	gb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	gc = gb + -1
	if 3 < uint64(gc) {
		goto N
	}
	switch base.I32_wrap_i64(gc) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto d0
	}
	gd = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(gd) {
		goto d1
	}
	ge = gd
d2:
	bv = ge
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bv
	x = *(*float64)(unsafe.Add(a, uint32(l8)))
	gg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	gh = gg + -1
	if 3 < uint64(gh) {
		goto O
	}
	switch base.I32_wrap_i64(gh) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto d3
	}
	gi = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(gi) {
		goto d4
	}
	gj = gi
d5:
	bw = gj
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bw
	y = *(*float64)(unsafe.Add(a, uint32(l10)))
	gl = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	gm = gl + -1
	if 3 < uint64(gm) {
		goto P
	}
	switch base.I32_wrap_i64(gm) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto d6
	}
	gn = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(gn) {
		goto d7
	}
	gp = gn
d8:
	bx = gp
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bx
	z = *(*float64)(unsafe.Add(a, uint32(l11)))
	gr = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	gs = gr + -1
	if 3 < uint64(gs) {
		goto Q
	}
	switch base.I32_wrap_i64(gs) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto d9
	}
	gt = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(gt) {
		goto ea
	}
	gu = gt
eb:
	by = gu
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = by
	A = *(*float64)(unsafe.Add(a, uint32(l12)))
	gw = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	gx = gw + -1
	if 3 < uint64(gx) {
		goto R
	}
	switch base.I32_wrap_i64(gx) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto ec
	}
	gy = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(gy) {
		goto ed
	}
	gz = gy
ee:
	bz = gz
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bz
	B = *(*float64)(unsafe.Add(a, uint32(l13)))
	gB = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	gC = gB + -1
	if 3 < uint64(gC) {
		goto S
	}
	switch base.I32_wrap_i64(gC) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto ef
	}
	gD = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(gD) {
		goto eg
	}
	gE = gD
eh:
	bA = gE
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bA
	C = *(*float64)(unsafe.Add(a, uint32(l14)))
	gG = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	gH = gG + -1
	if 3 < uint64(gH) {
		goto T
	}
	switch base.I32_wrap_i64(gH) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto ei
	}
	gI = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(gI) {
		goto ej
	}
	gJ = gI
ek:
	bB = gJ
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bB
	D = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	gM = gL + -1
	if 3 < uint64(gM) {
		goto U
	}
	switch base.I32_wrap_i64(gM) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto el
	}
	gN = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(gN) {
		goto em
	}
	gO = gN
en:
	bC = gO
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bC
	E = *(*float64)(unsafe.Add(a, uint32(l15)))
	gQ = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	gR = gQ + -1
	if 3 < uint64(gR) {
		goto V
	}
	switch base.I32_wrap_i64(gR) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto eo
	}
	gS = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(gS) {
		goto ep
	}
	gT = gS
eq:
	bD = gT
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bD
	F = *(*float64)(unsafe.Add(a, uint32(l16)))
	gV = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	gW = gV + -1
	if 3 < uint64(gW) {
		goto W
	}
	switch base.I32_wrap_i64(gW) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto er
	}
	gX = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(gX) {
		goto es
	}
	gY = gX
et:
	bE = gY
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bE
	G = *(*float64)(unsafe.Add(a, uint32(l17)))
	g0 = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	g1 = g0 + -1
	if 3 < uint64(g1) {
		goto X
	}
	switch base.I32_wrap_i64(g1) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto eu
	}
	g2 = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(g2) {
		goto ev
	}
	g3 = g2
ew:
	bF = g3
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bF
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p9
	Fn2513(m, b+5520, b+40, b+24, b+8, 15, b+2216)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lH == 0 {
		goto ex
	}
	qa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qb
	goto g
a2:
	i = f
	goto d
a3:
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = or
	Fn3806(m, b+5520, b+1640, 177168, 1514744)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fd
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = os
	if base.I32_wrap_i64(fd) != 32 {
		goto ey
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ou
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ff
	Fn1899(m, b+3232, b+1544, b+1528, b+1512)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
ez:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = oA
	goto a2
a4:
	om = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = on
	goto a3
Y:
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	cv = 72
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[42]))))
	aB = cu * 12
	an = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[43])))
	kD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	if uint32(kD) <= uint32(an) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[43]))) = an + cw
	kE = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*uint8)(unsafe.Add(a, uint32(kE+int32(uint32(an)>>4)))) = uint8(cv)
	ao = an
eB:
	aC = af + ao
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ao + 16
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(ao)
	fc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fc
	of = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oj
	Fn1776(m, b+5520, b+1688, b+1672, b+1656)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ol
	goto a4
bR:
	Fn3694(m, 42, 85048)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		cg = 0
		goto eC
	}
	jz = float64(4.294967296e+09)
	b9 = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), jz)), ag)
	if base.F64_lt(b9, float64(0)) != 0 {
		goto eD
	}
	jA = b9
eE:
	cg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jA))
eC:
	ch = cg
	goto bU
eD:
	jA = base.F64_add(b9, jz)
	goto eE
bW:
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		ci = 0
		goto eF
	}
	jB = float64(4.294967296e+09)
	ca = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), jB)), ac)
	if base.F64_lt(ca, float64(0)) != 0 {
		goto eG
	}
	jC = ca
eH:
	ci = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jC))
eF:
	cj = ci
	goto bX
eG:
	jC = base.F64_add(ca, jB)
	goto eH
bZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		ck = 0
		goto eI
	}
	jD = float64(4.294967296e+09)
	cb = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), jD)), ad)
	if base.F64_lt(cb, float64(0)) != 0 {
		goto eJ
	}
	jE = cb
eK:
	ck = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jE))
eI:
	cl = ck
	goto b0
eJ:
	jE = base.F64_add(cb, jD)
	goto eK
b1:
	ke = Fn3696(m, co, 72)
	a = m.M
	ah = ke
	goto b2
b3:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(cs)
	goto b4
b5:
	if h == 1 {
		i = f
		goto d
	}
	od = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oe
	Fn1523(m, b+5520, b+2024)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	sP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	i = sP
	goto d
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	sM = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	ct = base.B2i32(ar != 7) | base.B2i32(base.I32_trunc_sat_f64_u(sM) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(ct)
	if ct != 1 {
		goto a2
	}
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = nT
	Fn3806(m, b+3312, b+1944, 89080, 1081664)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if ks != 1 {
		goto eL
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = nV
eM:
	sN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_add(sN, float64(1))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eY
	eZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eZ
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = nY
	Fn1559(m, b+5520, b+1912, 89080, b+1896, 1081736, 1)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	e0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e0
	e1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e1
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = n0
	Fn1559(m, b+5520, b+1880, 209624, b+1864, 1081808, 1)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = ab
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e2
	sO = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = sO
	if e2 != 6 {
		goto eN
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n2
	Fn1927(m, b+2992, b+1784)
	a = m.M
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(e3+-1) {
		goto eO
	}
	jF = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	jG = float64(0)
	if base.F64_gt(jF, jG)|base.F64_lt(jF, jG) == 1 {
		goto a5
	}
	goto Y
eL:
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = nX
	Fn1514(m, b+5520, b+1928)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto eM
eN:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e8
	Fn3806(m, b+3184, b+1848, 86128, 1695608)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fa
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = oc
	Fn2464(m, b+3264, b+1832, b+1816, b+1800)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto a3
a5:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e4
	Fn3806(m, b+3216, b+1752, 86128, 1514672)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e6
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = n8
	Fn2464(m, b+3248, b+1736, b+1720, b+1704)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto a4
eO:
	if e3 == 0 {
		goto Y
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = n4
	kw = Fn3680(m, b+1768)
	a = m.M
	if kw == 0 {
		goto Y
	}
	goto a5
eA:
	kF = Fn3696(m, cw, cv)
	a = m.M
	ao = kF
	goto eB
ey:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fg
	Fn3806(m, b+5520, b+1624, 47120, 1695680)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bp
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ow
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fj
	Fn2469(m, b+5520, b+1608, b+1592, b+1576, b+1560)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = oy
	goto ez
b9:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		cx = 0
		goto eP
	}
	jH = float64(4.294967296e+09)
	cc = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), jH)), i)
	if base.F64_lt(cc, float64(0)) != 0 {
		goto eQ
	}
	jI = cc
eR:
	cx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jI))
eP:
	cy = cx
	goto ca
eQ:
	jI = base.F64_add(cc, jH)
	goto eR
ae:
	if h == 1 {
		ae = f
		goto eS
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = oK
	Fn1523(m, b+5520, b+1432)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	sT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ae = sT
eS:
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto eT
	}
	cB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
eU:
	if h != 1 {
		goto a6
	}
	if base.F64_ne(f, base.F64_convert_i32_u(cB&4194048)) != 0 {
		goto a6
	}
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fn
	jN = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = jN
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	sU = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = sU
	fp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fp
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fp
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = ab
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fo
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = at
	Fn2475(m, b+3296, b+1416, b+1400)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if fn == 1 {
		jO = jN
		goto eV
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = oN
	Fn1523(m, b+5520, b+1384)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	sV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	jO = sV
eV:
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if oO == 1 {
		cC = b + 3296
		goto eW
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = oQ
	Fn1523(m, b+2944, b+1368)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	cC = b + 2944
eW:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	sW = *(*float64)(unsafe.Add(a, uint32(cC)))
	jP = base.F64_sub(jO, sW)
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = jP
	ce = jP
	goto af
eT:
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		cA = 0
		goto eX
	}
	jL = float64(4.294967296e+09)
	cd = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), jL)), ae)
	if base.F64_lt(cd, float64(0)) != 0 {
		goto eY
	}
	jM = cd
eZ:
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jM))
eX:
	cB = cA
	goto eU
eY:
	jM = base.F64_add(cd, jL)
	goto eZ
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = 0
	ce = float64(0)
	goto af
cf:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fE
	Fn3806(m, b+5520, b+1320, 86128, 1695752)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fG
	pD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = pK
	fI = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l14)))
	fJ = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l13)))
	fK = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l12)))
	fL = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l11)))
	fM = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l10)))
	fN = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	r = *(*float64)(unsafe.Add(a, uint32(l8)))
	fO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l7)))
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = pM
	Fn3806(m, b+3088, b+1304, 209624, 1695824)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(fP+-1) {
		goto e0
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	jV = float64(0)
	if base.F64_gt(jU, jV)|base.F64_lt(jU, jV) != 1 {
		goto Z
	}
	aj = -536561674144704
	goto c
ag:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fu
	Fn3806(m, b+5520, b+1000, 86128, 1517912)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fw
	o3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = pk
	fy = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l14)))
	fz = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l13)))
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = pm
	Fn3806(m, b+2896, b+984, 209624, 1081880)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(fA+-1) {
		goto e1
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	jT = float64(0)
	if base.F64_gt(jS, jT)|base.F64_lt(jS, jT) != 1 {
		goto aa
	}
	ak = -536561674144704
	goto b
cg:
	if ft == 0 {
		goto ah
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o2
	kT = Fn3680(m, b+1016)
	a = m.M
	if kT == 0 {
		goto ah
	}
	goto ag
aa:
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = pq
	Fn3806(m, b+2880, b+952, 89080, 1081952)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	fB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fB
	pr = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if pr != fB {
		goto e2
	}
	sZ = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.F64_gt(sZ, float64(0)) != 0 {
		goto a7
	}
	goto ax
e1:
	if fA == 0 {
		goto aa
	}
	pn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = po
	kW = Fn3680(m, b+968)
	a = m.M
	if kW == 0 {
		goto aa
	}
	ak = -536561674144704
	goto b
a7:
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = px
	Fn3806(m, b+2864, b+808, 209568, 1082024)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	fC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fC
	py = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if py != fC {
		goto e3
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	cD = base.F64_gt(s0, float64(0))
e4:
	if cD != 0 {
		goto e5
	}
	fD = -536561674144632
e6:
	ak = fD
	goto b
e2:
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pv
	kY = Fn3800(m, b+936, b+920)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if kY != -1 {
		goto ax
	}
	goto a7
e3:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = pC
	k1 = Fn3800(m, b+792, b+776)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	cD = base.B2i32(k1 == -1)
	goto e4
e5:
	fD = -536561674144664
	goto e6
Z:
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pQ
	Fn3806(m, b+3072, b+1272, 89080, 1695896)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	fQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if pR != fQ {
		goto e7
	}
	s1 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.F64_gt(s1, float64(0)) != 0 {
		goto a8
	}
	goto aM
e0:
	if fP == 0 {
		goto Z
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pO
	k5 = Fn3680(m, b+1288)
	a = m.M
	if k5 == 0 {
		goto Z
	}
	aj = -536561674144704
	goto c
a8:
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pX
	Fn3806(m, b+3056, b+1128, 209568, 1695968)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	fR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fR
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if pY != fR {
		goto e8
	}
	s2 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	cE = base.F64_gt(s2, float64(0))
e9:
	if cE != 0 {
		goto fa
	}
	fS = -536561674144632
fb:
	aj = fS
	goto c
e7:
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pV
	k7 = Fn3800(m, b+1256, b+1240)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if k7 != -1 {
		goto aM
	}
	goto a8
e8:
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p2
	la = Fn3800(m, b+1112, b+1096)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	cE = base.B2i32(la == -1)
	goto e9
fa:
	fS = -536561674144664
	goto fb
J:
	br = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aN
dO:
	if base.F64_ge(t, float64(0)) == 0 {
		goto fc
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto J
	}
fc:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto a9
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto a9
	}
	cH = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
fd:
	br = base.I64_extend_i32_u(cH) | -2212217395085312
	goto aN
dP:
	fV = 9221120237041090560
	goto dQ
a9:
	lc = 0
	cF = Fn3674(m, lc, 4)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = cF + ld
	fW = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(t, float64(0))
	if uint64(fW) < 4294967296 {
		goto fe
	}
	cG = 2
ff:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cG
	cH = cF
	goto fd
fe:
	cG = 1
	goto ff
K:
	bs = fX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aO
dR:
	if base.F64_ge(u, float64(0)) == 0 {
		goto fg
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto K
	}
fg:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto ba
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto ba
	}
	cK = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
fh:
	bs = base.I64_extend_i32_u(cK) | -2212217395085312
	goto aO
dS:
	f0 = 9221120237041090560
	goto dT
ba:
	le = 0
	cI = Fn3674(m, le, 4)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = cI + lf
	f1 = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(u, float64(0))
	if uint64(f1) < 4294967296 {
		goto fi
	}
	cJ = 2
fj:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cJ
	cK = cI
	goto fh
fi:
	cJ = 1
	goto fj
L:
	bt = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto aP
dU:
	if base.F64_ge(f, float64(0)) == 0 {
		goto fk
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto L
	}
fk:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto bb
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto bb
	}
	cN = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
fl:
	bt = base.I64_extend_i32_u(cN) | -2212217395085312
	goto aP
dV:
	f4 = 9221120237041090560
	goto dW
bb:
	lg = 0
	cL = Fn3674(m, lg, 4)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = cL + lh
	f5 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(f, float64(0))
	if uint64(f5) < 4294967296 {
		goto fm
	}
	cM = 2
fn:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cM
	cN = cL
	goto fl
fm:
	cM = 1
	goto fn
M:
	bu = f6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto aQ
dX:
	if base.F64_ge(v, float64(0)) == 0 {
		goto fo
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto M
	}
fo:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto bc
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto bc
	}
	cQ = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
fp:
	bu = base.I64_extend_i32_u(cQ) | -2212217395085312
	goto aQ
dY:
	f9 = 9221120237041090560
	goto dZ
bc:
	li = 0
	cO = Fn3674(m, li, 4)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = cO + lj
	ga = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(v, float64(0))
	if uint64(ga) < 4294967296 {
		goto fq
	}
	cP = 2
fr:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cP
	cQ = cO
	goto fp
fq:
	cP = 1
	goto fr
N:
	bv = gb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto aR
d0:
	if base.F64_ge(w, float64(0)) == 0 {
		goto fs
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto N
	}
fs:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto bd
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto bd
	}
	cT = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
ft:
	bv = base.I64_extend_i32_u(cT) | -2212217395085312
	goto aR
d1:
	ge = 9221120237041090560
	goto d2
bd:
	lk = 0
	cR = Fn3674(m, lk, 4)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = cR + ll
	gf = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(w, float64(0))
	if uint64(gf) < 4294967296 {
		goto fu
	}
	cS = 2
fv:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cS
	cT = cR
	goto ft
fu:
	cS = 1
	goto fv
O:
	bw = gg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto aS
d3:
	if base.F64_ge(x, float64(0)) == 0 {
		goto fw
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto O
	}
fw:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto be
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto be
	}
	cW = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
fx:
	bw = base.I64_extend_i32_u(cW) | -2212217395085312
	goto aS
d4:
	gj = 9221120237041090560
	goto d5
be:
	lm = 0
	cU = Fn3674(m, lm, 4)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = cU + ln
	gk = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(x, float64(0))
	if uint64(gk) < 4294967296 {
		goto fy
	}
	cV = 2
fz:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cV
	cW = cU
	goto fx
fy:
	cV = 1
	goto fz
P:
	bx = gl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto aT
d6:
	if base.F64_ge(y, float64(0)) == 0 {
		goto fA
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto P
	}
fA:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bf
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bf
	}
	cZ = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
fB:
	bx = base.I64_extend_i32_u(cZ) | -2212217395085312
	goto aT
d7:
	gp = 9221120237041090560
	goto d8
bf:
	lo = 0
	cX = Fn3674(m, lo, 4)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = cX + lp
	gq = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(y, float64(0))
	if uint64(gq) < 4294967296 {
		goto fC
	}
	cY = 2
fD:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cY
	cZ = cX
	goto fB
fC:
	cY = 1
	goto fD
Q:
	by = gr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto aU
d9:
	if base.F64_ge(z, float64(0)) == 0 {
		goto fE
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto Q
	}
fE:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto bg
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto bg
	}
	c2 = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
fF:
	by = base.I64_extend_i32_u(c2) | -2212217395085312
	goto aU
ea:
	gu = 9221120237041090560
	goto eb
bg:
	lq = 0
	c0 = Fn3674(m, lq, 4)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = c0 + lr
	gv = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(z, float64(0))
	if uint64(gv) < 4294967296 {
		goto fG
	}
	c1 = 2
fH:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c1
	c2 = c0
	goto fF
fG:
	c1 = 1
	goto fH
R:
	bz = gw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto aV
ec:
	if base.F64_ge(A, float64(0)) == 0 {
		goto fI
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto R
	}
fI:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto bh
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto bh
	}
	c5 = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
fJ:
	bz = base.I64_extend_i32_u(c5) | -2212217395085312
	goto aV
ed:
	gz = 9221120237041090560
	goto ee
bh:
	ls = 0
	c3 = Fn3674(m, ls, 4)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = c3 + lt
	gA = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(A, float64(0))
	if uint64(gA) < 4294967296 {
		goto fK
	}
	c4 = 2
fL:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = c4
	c5 = c3
	goto fJ
fK:
	c4 = 1
	goto fL
S:
	bA = gB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aW
ef:
	if base.F64_ge(B, float64(0)) == 0 {
		goto fM
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto S
	}
fM:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto bi
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto bi
	}
	c8 = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
fN:
	bA = base.I64_extend_i32_u(c8) | -2212217395085312
	goto aW
eg:
	gE = 9221120237041090560
	goto eh
bi:
	lu = 0
	c6 = Fn3674(m, lu, 4)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = c6 + lv
	gF = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(B, float64(0))
	if uint64(gF) < 4294967296 {
		goto fO
	}
	c7 = 2
fP:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c7
	c8 = c6
	goto fN
fO:
	c7 = 1
	goto fP
T:
	bB = gG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto aX
ei:
	if base.F64_ge(C, float64(0)) == 0 {
		goto fQ
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto T
	}
fQ:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto bj
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto bj
	}
	db = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
fR:
	bB = base.I64_extend_i32_u(db) | -2212217395085312
	goto aX
ej:
	gJ = 9221120237041090560
	goto ek
bj:
	lw = 0
	c9 = Fn3674(m, lw, 4)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = c9 + lx
	gK = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(C, float64(0))
	if uint64(gK) < 4294967296 {
		goto fS
	}
	da = 2
fT:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = da
	db = c9
	goto fR
fS:
	da = 1
	goto fT
U:
	bC = gL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto aY
el:
	if base.F64_ge(D, float64(0)) == 0 {
		goto fU
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto U
	}
fU:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto bk
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto bk
	}
	de = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
fV:
	bC = base.I64_extend_i32_u(de) | -2212217395085312
	goto aY
em:
	gO = 9221120237041090560
	goto en
bk:
	ly = 0
	dc = Fn3674(m, ly, 4)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = dc + lz
	gP = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(D, float64(0))
	if uint64(gP) < 4294967296 {
		goto fW
	}
	dd = 2
fX:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = dd
	de = dc
	goto fV
fW:
	dd = 1
	goto fX
V:
	bD = gQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto aZ
eo:
	if base.F64_ge(E, float64(0)) == 0 {
		goto fY
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto V
	}
fY:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto bl
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto bl
	}
	dh = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
fZ:
	bD = base.I64_extend_i32_u(dh) | -2212217395085312
	goto aZ
ep:
	gT = 9221120237041090560
	goto eq
bl:
	lA = 0
	df = Fn3674(m, lA, 4)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = df + lB
	gU = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(E, float64(0))
	if uint64(gU) < 4294967296 {
		goto f0
	}
	dg = 2
f1:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dg
	dh = df
	goto fZ
f0:
	dg = 1
	goto f1
W:
	bE = gV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto a0
er:
	if base.F64_ge(F, float64(0)) == 0 {
		goto f2
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto W
	}
f2:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto bm
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto bm
	}
	dk = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
f3:
	bE = base.I64_extend_i32_u(dk) | -2212217395085312
	goto a0
es:
	gY = 9221120237041090560
	goto et
bm:
	lC = 0
	di = Fn3674(m, lC, 4)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = di + lD
	gZ = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(F, float64(0))
	if uint64(gZ) < 4294967296 {
		goto f4
	}
	dj = 2
f5:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dj
	dk = di
	goto f3
f4:
	dj = 1
	goto f5
X:
	bF = g0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto a1
eu:
	if base.F64_ge(G, float64(0)) == 0 {
		goto f6
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto X
	}
f6:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto bn
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto bn
	}
	dn = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
f7:
	bF = base.I64_extend_i32_u(dn) | -2212217395085312
	goto a1
ev:
	g3 = 9221120237041090560
	goto ew
bn:
	lE = 0
	dl = Fn3674(m, lE, 4)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = dl + lF
	g4 = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = g4
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(G, float64(0))
	if uint64(g4) < 4294967296 {
		goto f8
	}
	dm = 2
f9:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = dm
	dn = dl
	goto f7
f8:
	dm = 1
	goto f9
ex:
	g5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	*(*int64)(unsafe.Add(a, uint32(l0))) = g5
	goto g
dN:
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = qf
	Fn3806(m, b+3040, b+1176, 209568, 1696112)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	ha = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ha
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if qg != ha {
		goto ga
	}
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	do = base.F64_gt(s4, float64(0))
gb:
	if do != 0 {
		goto gc
	}
	hb = -2190227162529792
gd:
	aj = hb
	goto c
ga:
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qk
	lL = Fn3800(m, b+1160, b+1144)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	do = base.B2i32(lL == -1)
	goto gb
gc:
	hb = -536561674144576
	goto gd
v:
	bG = hd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto ay
c7:
	if base.F64_ge(H, float64(0)) == 0 {
		goto ge
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto v
	}
ge:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto bo
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto bo
	}
	dr = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
gf:
	bG = base.I64_extend_i32_u(dr) | -2212217395085312
	goto ay
c8:
	hg = 9221120237041090560
	goto c9
bo:
	lN = 0
	dp = Fn3674(m, lN, 4)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = dp + lO
	hh = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(H, float64(0))
	if uint64(hh) < 4294967296 {
		goto gg
	}
	dq = 2
gh:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = dq
	dr = dp
	goto gf
gg:
	dq = 1
	goto gh
w:
	bH = hi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto az
da:
	if base.F64_ge(I, float64(0)) == 0 {
		goto gi
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto w
	}
gi:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto bp
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto bp
	}
	du = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
gj:
	bH = base.I64_extend_i32_u(du) | -2212217395085312
	goto az
db:
	hl = 9221120237041090560
	goto dc
bp:
	lP = 0
	ds = Fn3674(m, lP, 4)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = ds + lQ
	hm = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = hm
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(I, float64(0))
	if uint64(hm) < 4294967296 {
		goto gk
	}
	dt = 2
gl:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dt
	du = ds
	goto gj
gk:
	dt = 1
	goto gl
x:
	bI = hn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto aA
dd:
	if base.F64_ge(J, float64(0)) == 0 {
		goto gm
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto x
	}
gm:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto bq
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto bq
	}
	dx = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
gn:
	bI = base.I64_extend_i32_u(dx) | -2212217395085312
	goto aA
de:
	hq = 9221120237041090560
	goto df
bq:
	lR = 0
	dv = Fn3674(m, lR, 4)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = dv + lS
	hr = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(J, float64(0))
	if uint64(hr) < 4294967296 {
		goto gp
	}
	dw = 2
gq:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dw
	dx = dv
	goto gn
gp:
	dw = 1
	goto gq
y:
	bJ = hs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto aB
dg:
	if base.F64_ge(K, float64(0)) == 0 {
		goto gr
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto y
	}
gr:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto br
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto br
	}
	dA = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
gs:
	bJ = base.I64_extend_i32_u(dA) | -2212217395085312
	goto aB
dh:
	hv = 9221120237041090560
	goto di
br:
	lT = 0
	dy = Fn3674(m, lT, 4)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = dy + lU
	hw = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(K, float64(0))
	if uint64(hw) < 4294967296 {
		goto gt
	}
	dz = 2
gu:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = dz
	dA = dy
	goto gs
gt:
	dz = 1
	goto gu
z:
	bK = fO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto aC
dj:
	if base.F64_ge(s, float64(0)) == 0 {
		goto gv
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto z
	}
gv:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto bs
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto bs
	}
	dD = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
gw:
	bK = base.I64_extend_i32_u(dD) | -2212217395085312
	goto aC
dk:
	hz = 9221120237041090560
	goto dl
bs:
	lV = 0
	dB = Fn3674(m, lV, 4)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = dB + lW
	hA = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(s, float64(0))
	if uint64(hA) < 4294967296 {
		goto gx
	}
	dC = 2
gy:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = dC
	dD = dB
	goto gw
gx:
	dC = 1
	goto gy
A:
	bL = fN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto aD
dm:
	if base.F64_ge(r, float64(0)) == 0 {
		goto gz
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto A
	}
gz:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto bt
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto bt
	}
	dG = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
gA:
	bL = base.I64_extend_i32_u(dG) | -2212217395085312
	goto aD
dn:
	hD = 9221120237041090560
	goto do
bt:
	lX = 0
	dE = Fn3674(m, lX, 4)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = dE + lY
	hE = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = hE
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(r, float64(0))
	if uint64(hE) < 4294967296 {
		goto gB
	}
	dF = 2
gC:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dF
	dG = dE
	goto gA
gB:
	dF = 1
	goto gC
B:
	bM = fM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto aE
dp:
	if base.F64_ge(q, float64(0)) == 0 {
		goto gD
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto B
	}
gD:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto bu
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto bu
	}
	dJ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
gE:
	bM = base.I64_extend_i32_u(dJ) | -2212217395085312
	goto aE
dq:
	hH = 9221120237041090560
	goto dr
bu:
	lZ = 0
	dH = Fn3674(m, lZ, 4)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = dH + ma
	hI = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.F64_lt(q, float64(0))
	if uint64(hI) < 4294967296 {
		goto gF
	}
	dI = 2
gG:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dI
	dJ = dH
	goto gE
gF:
	dI = 1
	goto gG
C:
	bN = fL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto aF
ds:
	if base.F64_ge(p, float64(0)) == 0 {
		goto gH
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto C
	}
gH:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto bv
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto bv
	}
	dM = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
gI:
	bN = base.I64_extend_i32_u(dM) | -2212217395085312
	goto aF
dt:
	hL = 9221120237041090560
	goto du
bv:
	mb = 0
	dK = Fn3674(m, mb, 4)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = dK + mc
	hM = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = hM
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(p, float64(0))
	if uint64(hM) < 4294967296 {
		goto gJ
	}
	dL = 2
gK:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dL
	dM = dK
	goto gI
gJ:
	dL = 1
	goto gK
D:
	bO = fK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto aG
dv:
	if base.F64_ge(o, float64(0)) == 0 {
		goto gL
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto D
	}
gL:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto bw
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto bw
	}
	dP = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
gM:
	bO = base.I64_extend_i32_u(dP) | -2212217395085312
	goto aG
dw:
	hP = 9221120237041090560
	goto dx
bw:
	md = 0
	dN = Fn3674(m, md, 4)
	a = m.M
	me = *(*int32)(unsafe.Add(a, _consts[2]))
	a0 = dN + me
	hQ = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = hQ
	*(*int32)(unsafe.Add(a, uint32(a0))) = base.F64_lt(o, float64(0))
	if uint64(hQ) < 4294967296 {
		goto gN
	}
	dO = 2
gO:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dO
	dP = dN
	goto gM
gN:
	dO = 1
	goto gO
E:
	bP = fJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto aH
dy:
	if base.F64_ge(n, float64(0)) == 0 {
		goto gP
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto E
	}
gP:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto bx
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto bx
	}
	dS = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
gQ:
	bP = base.I64_extend_i32_u(dS) | -2212217395085312
	goto aH
dz:
	hT = 9221120237041090560
	goto dA
bx:
	mf = 0
	dQ = Fn3674(m, mf, 4)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = dQ + mg
	hU = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = hU
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(n, float64(0))
	if uint64(hU) < 4294967296 {
		goto gR
	}
	dR = 2
gS:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dR
	dS = dQ
	goto gQ
gR:
	dR = 1
	goto gS
F:
	bQ = fI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto aI
dB:
	if base.F64_ge(l, float64(0)) == 0 {
		goto gT
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto F
	}
gT:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto by
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto by
	}
	dV = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
gU:
	bQ = base.I64_extend_i32_u(dV) | -2212217395085312
	goto aI
dC:
	hX = 9221120237041090560
	goto dD
by:
	mh = 0
	dT = Fn3674(m, mh, 4)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = dT + mi
	hY = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(a2))) = base.F64_lt(l, float64(0))
	if uint64(hY) < 4294967296 {
		goto gV
	}
	dU = 2
gW:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dU
	dV = dT
	goto gU
gV:
	dU = 1
	goto gW
G:
	bR = hZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto aJ
dE:
	if base.F64_ge(L, float64(0)) == 0 {
		goto gX
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto G
	}
gX:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto bz
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto bz
	}
	dY = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
gY:
	bR = base.I64_extend_i32_u(dY) | -2212217395085312
	goto aJ
dF:
	h2 = 9221120237041090560
	goto dG
bz:
	mj = 0
	dW = Fn3674(m, mj, 4)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = dW + mk
	h3 = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = h3
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(L, float64(0))
	if uint64(h3) < 4294967296 {
		goto gZ
	}
	dX = 2
g0:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = dX
	dY = dW
	goto gY
gZ:
	dX = 1
	goto g0
H:
	bS = h4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto aK
dH:
	if base.F64_ge(N, float64(0)) == 0 {
		goto g1
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto H
	}
g1:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto bA
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto bA
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
g2:
	bS = base.I64_extend_i32_u(d1) | -2212217395085312
	goto aK
dI:
	h7 = 9221120237041090560
	goto dJ
bA:
	ml = 0
	dZ = Fn3674(m, ml, 4)
	a = m.M
	mm = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = dZ + mm
	h8 = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = h8
	*(*int32)(unsafe.Add(a, uint32(a4))) = base.F64_lt(N, float64(0))
	if uint64(h8) < 4294967296 {
		goto g3
	}
	d0 = 2
g4:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = d0
	d1 = dZ
	goto g2
g3:
	d0 = 1
	goto g4
I:
	bT = h9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto aL
dK:
	if base.F64_ge(O, float64(0)) == 0 {
		goto g5
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto I
	}
g5:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto bB
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto bB
	}
	d4 = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
g6:
	bT = base.I64_extend_i32_u(d4) | -2212217395085312
	goto aL
dL:
	ic = 9221120237041090560
	goto dM
bB:
	mn = 0
	d2 = Fn3674(m, mn, 4)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = d2 + mo
	id = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(a5))) = base.F64_lt(O, float64(0))
	if uint64(id) < 4294967296 {
		goto g7
	}
	d3 = 2
g8:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = d3
	d4 = d2
	goto g6
g7:
	d3 = 1
	goto g8
c6:
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qA
	Fn3806(m, b+2816, b+856, 209568, 1082168)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	ie = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ie
	qB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if qB != ie {
		goto g9
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	d5 = base.F64_gt(s5, float64(0))
ha:
	if d5 != 0 {
		goto hb
	}
	ig = -2190227162529792
hc:
	ak = ig
	goto b
g9:
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = qF
	mt = Fn3800(m, b+840, b+824)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	d5 = base.B2i32(mt == -1)
	goto ha
hb:
	ig = -536561674144576
	goto hc
h:
	bU = ii<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto aj
cq:
	if base.F64_ge(P, float64(0)) == 0 {
		goto hd
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto h
	}
hd:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto bC
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto bC
	}
	d8 = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
he:
	bU = base.I64_extend_i32_u(d8) | -2212217395085312
	goto aj
cr:
	il = 9221120237041090560
	goto cs
bC:
	mv = 0
	d6 = Fn3674(m, mv, 4)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = d6 + mw
	im = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = im
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.F64_lt(P, float64(0))
	if uint64(im) < 4294967296 {
		goto hf
	}
	d7 = 2
hg:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = d7
	d8 = d6
	goto he
hf:
	d7 = 1
	goto hg
i:
	bV = in<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto ak
ct:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto hh
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto i
	}
hh:
	if base.F64_ge(Q, float64(2.251799813685248e+15)) == 0 {
		goto bD
	}
	if base.F64_lt(Q, float64(2.251804108652544e+15)) == 0 {
		goto bD
	}
	eb = base.I32_trunc_sat_f64_u(base.F64_add(Q, float64(-2.251799813685248e+15)))
hi:
	bV = base.I64_extend_i32_u(eb) | -2212217395085312
	goto ak
cu:
	iq = 9221120237041090560
	goto cv
bD:
	mx = 0
	d9 = Fn3674(m, mx, 4)
	a = m.M
	my = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = d9 + my
	ir = base.I64_trunc_sat_f64_u(base.F64_abs(Q))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = ir
	*(*int32)(unsafe.Add(a, uint32(a7))) = base.F64_lt(Q, float64(0))
	if uint64(ir) < 4294967296 {
		goto hj
	}
	ea = 2
hk:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ea
	eb = d9
	goto hi
hj:
	ea = 1
	goto hk
j:
	bW = is<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto al
cw:
	if base.F64_ge(R, float64(0)) == 0 {
		goto hl
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto j
	}
hl:
	if base.F64_ge(R, float64(2.251799813685248e+15)) == 0 {
		goto bE
	}
	if base.F64_lt(R, float64(2.251804108652544e+15)) == 0 {
		goto bE
	}
	ee = base.I32_trunc_sat_f64_u(base.F64_add(R, float64(-2.251799813685248e+15)))
hm:
	bW = base.I64_extend_i32_u(ee) | -2212217395085312
	goto al
cx:
	iv = 9221120237041090560
	goto cy
bE:
	mz = 0
	ec = Fn3674(m, mz, 4)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = ec + mA
	iw = base.I64_trunc_sat_f64_u(base.F64_abs(R))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(a8))) = base.F64_lt(R, float64(0))
	if uint64(iw) < 4294967296 {
		goto hn
	}
	ed = 2
ho:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ed
	ee = ec
	goto hm
hn:
	ed = 1
	goto ho
k:
	bX = ix<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto am
cz:
	if base.F64_ge(S, float64(0)) == 0 {
		goto hp
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto k
	}
hp:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto bF
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto bF
	}
	eh = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
hq:
	bX = base.I64_extend_i32_u(eh) | -2212217395085312
	goto am
cA:
	iA = 9221120237041090560
	goto cB
bF:
	mB = 0
	ef = Fn3674(m, mB, 4)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = ef + mC
	iB = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = iB
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(S, float64(0))
	if uint64(iB) < 4294967296 {
		goto hr
	}
	eg = 2
hs:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = eg
	eh = ef
	goto hq
hr:
	eg = 1
	goto hs
l:
	bY = iC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto an
cC:
	if base.F64_ge(T, float64(0)) == 0 {
		goto ht
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto l
	}
ht:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	ek = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
hu:
	bY = base.I64_extend_i32_u(ek) | -2212217395085312
	goto an
cD:
	iF = 9221120237041090560
	goto cE
bG:
	mD = 0
	ei = Fn3674(m, mD, 4)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = ei + mE
	iG = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = iG
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(T, float64(0))
	if uint64(iG) < 4294967296 {
		goto hv
	}
	ej = 2
hw:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ej
	ek = ei
	goto hu
hv:
	ej = 1
	goto hw
m:
	bZ = iH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto ao
cF:
	if base.F64_ge(U, float64(0)) == 0 {
		goto hx
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto m
	}
hx:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto bH
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto bH
	}
	en = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
hy:
	bZ = base.I64_extend_i32_u(en) | -2212217395085312
	goto ao
cG:
	iK = 9221120237041090560
	goto cH
bH:
	mF = 0
	el = Fn3674(m, mF, 4)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = el + mG
	iL = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = iL
	*(*int32)(unsafe.Add(a, uint32(bb))) = base.F64_lt(U, float64(0))
	if uint64(iL) < 4294967296 {
		goto hz
	}
	em = 2
hA:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = em
	en = el
	goto hy
hz:
	em = 1
	goto hA
n:
	b0 = iM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto ap
cI:
	if base.F64_ge(V, float64(0)) == 0 {
		goto hB
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto n
	}
hB:
	if base.F64_ge(V, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(V, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	eq = base.I32_trunc_sat_f64_u(base.F64_add(V, float64(-2.251799813685248e+15)))
hC:
	b0 = base.I64_extend_i32_u(eq) | -2212217395085312
	goto ap
cJ:
	iP = 9221120237041090560
	goto cK
bI:
	mH = 0
	eo = Fn3674(m, mH, 4)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = eo + mI
	iQ = base.I64_trunc_sat_f64_u(base.F64_abs(V))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(V, float64(0))
	if uint64(iQ) < 4294967296 {
		goto hD
	}
	ep = 2
hE:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ep
	eq = eo
	goto hC
hD:
	ep = 1
	goto hE
o:
	b1 = iR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto aq
cL:
	if base.F64_ge(W, float64(0)) == 0 {
		goto hF
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto o
	}
hF:
	if base.F64_ge(W, float64(2.251799813685248e+15)) == 0 {
		goto bJ
	}
	if base.F64_lt(W, float64(2.251804108652544e+15)) == 0 {
		goto bJ
	}
	et = base.I32_trunc_sat_f64_u(base.F64_add(W, float64(-2.251799813685248e+15)))
hG:
	b1 = base.I64_extend_i32_u(et) | -2212217395085312
	goto aq
cM:
	iU = 9221120237041090560
	goto cN
bJ:
	mJ = 0
	er = Fn3674(m, mJ, 4)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = er + mK
	iV = base.I64_trunc_sat_f64_u(base.F64_abs(W))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = iV
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(W, float64(0))
	if uint64(iV) < 4294967296 {
		goto hH
	}
	es = 2
hI:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = es
	et = er
	goto hG
hH:
	es = 1
	goto hI
p:
	b2 = iW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto ar
cO:
	if base.F64_ge(X, float64(0)) == 0 {
		goto hJ
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto p
	}
hJ:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto bK
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto bK
	}
	ew = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
hK:
	b2 = base.I64_extend_i32_u(ew) | -2212217395085312
	goto ar
cP:
	iZ = 9221120237041090560
	goto cQ
bK:
	mL = 0
	eu = Fn3674(m, mL, 4)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, _consts[2]))
	be = eu + mM
	i0 = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = i0
	*(*int32)(unsafe.Add(a, uint32(be))) = base.F64_lt(X, float64(0))
	if uint64(i0) < 4294967296 {
		goto hL
	}
	ev = 2
hM:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ev
	ew = eu
	goto hK
hL:
	ev = 1
	goto hM
q:
	b3 = fz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto as
cR:
	if base.F64_ge(k, float64(0)) == 0 {
		goto hN
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto q
	}
hN:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto bL
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto bL
	}
	ez = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
hO:
	b3 = base.I64_extend_i32_u(ez) | -2212217395085312
	goto as
cS:
	i3 = 9221120237041090560
	goto cT
bL:
	mN = 0
	ex = Fn3674(m, mN, 4)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = ex + mO
	i4 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(k, float64(0))
	if uint64(i4) < 4294967296 {
		goto hP
	}
	ey = 2
hQ:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ey
	ez = ex
	goto hO
hP:
	ey = 1
	goto hQ
r:
	b4 = fy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto at
cU:
	if base.F64_ge(j, float64(0)) == 0 {
		goto hR
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto r
	}
hR:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	eC = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
hS:
	b4 = base.I64_extend_i32_u(eC) | -2212217395085312
	goto at
cV:
	i7 = 9221120237041090560
	goto cW
bM:
	mP = 0
	eA = Fn3674(m, mP, 4)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = eA + mQ
	i8 = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = i8
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(j, float64(0))
	if uint64(i8) < 4294967296 {
		goto hT
	}
	eB = 2
hU:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = eB
	eC = eA
	goto hS
hT:
	eB = 1
	goto hU
s:
	b5 = i9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto au
cX:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto hV
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto s
	}
hV:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto bN
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto bN
	}
	eF = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
hW:
	b5 = base.I64_extend_i32_u(eF) | -2212217395085312
	goto au
cY:
	jc = 9221120237041090560
	goto cZ
bN:
	mR = 0
	eD = Fn3674(m, mR, 4)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = eD + mS
	jd = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = jd
	*(*int32)(unsafe.Add(a, uint32(bh))) = base.F64_lt(Y, float64(0))
	if uint64(jd) < 4294967296 {
		goto hX
	}
	eE = 2
hY:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = eE
	eF = eD
	goto hW
hX:
	eE = 1
	goto hY
t:
	b6 = je<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto av
c0:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto hZ
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto t
	}
hZ:
	if base.F64_ge(Z, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(Z, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	eI = base.I32_trunc_sat_f64_u(base.F64_add(Z, float64(-2.251799813685248e+15)))
h0:
	b6 = base.I64_extend_i32_u(eI) | -2212217395085312
	goto av
c1:
	jh = 9221120237041090560
	goto c2
bO:
	mT = 0
	eG = Fn3674(m, mT, 4)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = eG + mU
	ji = base.I64_trunc_sat_f64_u(base.F64_abs(Z))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = ji
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(Z, float64(0))
	if uint64(ji) < 4294967296 {
		goto h1
	}
	eH = 2
h2:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = eH
	eI = eG
	goto h0
h1:
	eH = 1
	goto h2
u:
	b7 = jj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto aw
c3:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto h3
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto u
	}
h3:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	eL = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
h4:
	b7 = base.I64_extend_i32_u(eL) | -2212217395085312
	goto aw
c4:
	jm = 9221120237041090560
	goto c5
bP:
	mV = 0
	eJ = Fn3674(m, mV, 4)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = eJ + mW
	jn = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = jn
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(aa, float64(0))
	if uint64(jn) < 4294967296 {
		goto h5
	}
	eK = 2
h6:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = eK
	eL = eJ
	goto h4
h5:
	eK = 1
	goto h6
e:
	re = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rf
	Fn3806(m, b+2640, b+680, 89080, 1082312)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	jp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jp
	rg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if rg != jp {
		goto h7
	}
	s6 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.F64_gt(s6, float64(0)) != 0 {
		goto bQ
	}
h8:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	rs = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rt
	Fn3806(m, b+2592, b+632, 209568, 1082456)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	ru = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rx
	m7 = Fn3804(m, b+616, b+600)
	a = m.M
	if m7 == 0 {
		goto h9
	}
	ax = float64(210080)
	av = 195
	goto f
ch:
	if jo == 0 {
		goto e
	}
	rc = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = rd
	mZ = Fn3680(m, b+696)
	a = m.M
	if mZ != 0 {
		goto ci
	}
	goto e
bQ:
	rl = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rm
	Fn3806(m, b+2624, b+536, 209568, 1082384)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	jq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jq
	rn = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if rn != jq {
		goto ia
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	eM = base.F64_gt(s7, float64(0))
ib:
	if eM != 0 {
		goto ic
	}
	jY = float64(210056)
id:
	ax = jY
	av = 195
	goto f
h7:
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rk
	m1 = Fn3800(m, b+664, b+648)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if m1 != -1 {
		goto h8
	}
	goto bQ
ia:
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = rr
	m4 = Fn3800(m, b+520, b+504)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	eM = base.B2i32(m4 == -1)
	goto ib
ic:
	jY = float64(210024)
	goto id
h9:
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rz
	Fn3806(m, b+2576, b+584, 209568, 1082528)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 0
	jr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = jr
	rA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if rA != jr {
		goto ie
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bk = base.F64_gt(s8, float64(0))
ig:
	if bk != 0 {
		goto ih
	}
	jZ = float64(0)
ii:
	if bk != 0 {
		goto ij
	}
	js = 7
ik:
	ax = jZ
	av = js
	goto f
ie:
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rE
	m9 = Fn3800(m, b+568, b+552)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	bk = base.B2i32(m9 == -1)
	goto ig
ih:
	jZ = float64(210112)
	goto ii
ij:
	js = 195
	goto ik
cj:
	nd = Fn3696(m, eP, eO)
	a = m.M
	e = nd
	goto ck
co:
	if jw == 0 {
		bm = eR
		goto ai
	}
	su = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sv
	ni = Fn3680(m, b+120)
	a = m.M
	bm = base.B2i32(ni == 0)
	goto ai
cp:
	jy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jy
	*(*int64)(unsafe.Add(a, uint32(l0))) = jy
	goto g
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var N, cN, b, aZ, R, S, ac, ad, ae, af, ag, ah, Z, ai, aC, cO int32
	var a0, cP, cQ, cR, E, x, a1, J, U, H, F, G, I, cS, a2, a3 int32
	var cT, cU, cV, cW, K, L, cX, Q, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var a4, a5, c6, c7, a6, aD, aE, aa, a7, c8, c9, a8, da, a9, db, ba int32
	var bb, aj, ak, al, am, an, ao, ap, aq, ar, aF, dc, aG, aH, dd, bc int32
	var de, df, dg, bd, aI, aJ, ab, be, dh, di, bf, dj, bg, dk, bh, bi int32
	var t, u, h, y, z, i, v, d, as, at, bj, bk, C, D, dl, dm int32
	var bl, dn, aK, do, dp, bm, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, bn, dE, bo, V, W, dF, bp, dG, bq, br, T, dH int32
	var bs, dI, dJ, dK, dL, dM, bt, dN, j, k, l, n, o, q, r, p int32
	var aL, aM, bu, dO, dP, dQ, aN, w, s, dR, bv, dS, dT, dU, dV, dW int32
	var bw, dX, dY, bx, by, dZ, au, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, bz, ea, eb, ec, ed, ee, ef, eg, eh, bA, bB, ei, ej, ek, el int32
	var em, en, bC, bD, aO, bE, bF, eo, aP, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA int32
	var bG, O, av, B, eB, eC, eD, bH, eE, eF, eG, P, eH, eI, aw, ax float64
	var A, e, eJ, bI, bJ, eK, aQ, bK, aR, eL, eM, bL, bM, bN, eN, eO float64
	var f, g, eP, bO, eQ, bP, bQ, eR, bR, bS, bT, bU, bV, eS, bW, bX float64
	var bY, eT, bZ, b0, eU, aS, eV, eW float64
	var c, b1, eX, eY, b2, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, b3, fb, b4, b5, fc, fd, b6, b7, fe, ff, b8, b9, fg, fh, fi int64
	var fj, ca, cb, cc, X, fk, fl, fm, fn, cd, fo, fp, fq, fr, fs, ft int64
	var Y, ce, cf, fu, fv, fw, fx, fy, fz, fA, ay, fB, fC, fD, fE, fF int64
	var aT, fG, az, fH, fI, fJ, fK, fL, fM, aU, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, cg, fZ, ch, f0, f1, f2, f3, f4, f5, ci int64
	var f6, f7, f8, f9, cj, aA, ga, gb, gc, gd, ge, gf, ck, cl, cm, cn int64
	var co, aB, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, cp, cq, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, cr, cs, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, ct, g2, g3, g4, g5, g6, g7, g8, cu, cv, g9 int64
	var ha, hb, hc, hd, he, hf, hg, cw, hh, hi, hj, hk, hl, hm, hn, ho int64
	var aV, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, cx, cy, hA, hB int64
	var hC, hD, aW, hE, hF, hG, hH, hI, cz, cA, cB, cC, cD, cE, hJ, hK int64
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, cF, cG, cH, hV, hW, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, aX, h5, h6, h7, h8, h9, cI, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, cJ, im, in, io, ip, iq, ir int64
	var is, it, iu, cK, cL, iv, iw, ix, iy, iz, aY, iA, iB, iC, iD, iE int64
	var cM int64
	_, _, _, _, _, _, _ = c5, c7, c8, dd, dg, dh, dN
	N = 0
	bG = float64(0)
	cN = m.G0
	b = cN - 4832
	m.G0 = b
	aZ = -1
	O = bG
	R = N
	S = N
	ac = N
	ad = N
	ae = N
	af = N
	ag = N
	ah = N
	av = bG
	Z = N
	ai = N
	aC = N
A:
	switch aZ + -1 {
	case 0:
		aw = O
		aj = R
		ak = S
		al = ac
		am = ad
		an = ae
		ao = af
		ap = ag
		aq = ah
		ax = av
		ar = Z
		aF = aC
		goto h
	case 1:
		A = O
		t = R
		u = S
		h = ac
		y = ad
		z = ae
		i = af
		v = ag
		d = ah
		e = av
		as = Z
		at = ai
		bj = aC
		goto i
	default:
	}
	if 33030144 <= uint32(b+2688) {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cO-(b+2688)) < 131073 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = av
	a0 = 1
	cP = Z & a0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(cP)
	cQ = ai & a0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(cQ)
	Fn1427(m, b+2688)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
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
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	x = E + l1
	eB = *(*float64)(unsafe.Add(a, uint32(x)+1192))
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = eB
	a1 = 1
	J = ai & a1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	U = Z & a1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = S
	H = b + 2648
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	F = x + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	G = x + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	I = b + 2664
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b1
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eX
	Fn3806(m, b+2624, b+1608, 96528, 1210976)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = B
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eY
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	eC = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = base.I64_extend_i32_u(a2) & 255
	if b2 != 1 {
		goto B
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_eq(eD, float64(0)) != 0 {
		goto k
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = B
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1152)))
	bH = *(*float64)(unsafe.Add(a, uint32(x)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = base.I64_extend_i32_u(a3) & 255
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if eZ != 1 {
		goto l
	}
	if a3&255 != 1 {
		goto l
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_lt(eE, bH) != 0 {
		goto m
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = B
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e6
	eF = *(*float64)(unsafe.Add(a, uint32(x)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = eF
C:
	if a2&255 != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	Fn3694(m, 42, 85048)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eA == 0 {
		goto F
	}
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iE
G:
	m.G0 = b + 4832
	return
a:
	en = int32(m.ExcTag)
	iC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if en == 0 {
		goto H
	}
	m.ExcPending = 1
I:
	return
n:
	*(*int64)(unsafe.Add(a, uint32(p))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(l))) = cw
	eP = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = eP
	if cw != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	bu = 1
	dO = aL & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(dO)
	dP = aM & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(dP)
	Fn3694(m, 42, 85048)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
K:
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = aG + -1
	hf = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hf
	hg = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hg
	f = aw
	j = aj
	k = ak
	l = al
	n = am
	o = an
	q = ao
	r = ap
	p = aq
	g = ax
	aL = ar
	aM = aH
	goto n
i:
	if bj != 0 {
		goto L
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	bk = 1
	C = at & bk
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	D = as & bk
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	fB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ay
	Fn2475(m, b+2544, b+1144, b+1128)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = e
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int64)(unsafe.Add(a, uint32(h))) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	eJ = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = eJ
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fF
	Fn3806(m, b+2112, b+1112, 85760, 1211336)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aT
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fG
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_wrap_i64(aT) == 7 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4607182418800017408
N:
	*(*int64)(unsafe.Add(a, uint32(h))) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = bI
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = az
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fM
	Fn2469(m, b+2080, b+1096, b+1080, b+1064, b+1048)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
O:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2552)))
	if aU != 7 {
		goto P
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.I32_trunc_sat_f64_u(eK) == 0 {
		goto c
	}
P:
	aK = base.I32_wrap_i64(aU)
	if aK != 33 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fO
	Fn1896(m, b+2064, b+1032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fQ
	do = Fn3786(m, b+1016, 26712, 6)
	a = m.M
	aQ = base.F64_convert_i32_s(do)
R:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = aQ
	if base.F64_eq(aQ, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fS
	Fn3806(m, b+2048, b+1000, 47120, 1211408)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fU
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm != 33 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fW
	Fn1896(m, b+2032, b+984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fY
	dq = Fn3786(m, b+968, 26696, 8)
	a = m.M
	aR = base.F64_convert_i32_s(dq)
T:
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = aR
	if base.F64_eq(aR, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = e
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	eL = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = eL
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cg
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fZ
	Fn3806(m, b+2016, b+952, 85784, 1211480)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ch
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = f0
	if base.I32_wrap_i64(ch) != 1 {
		goto U
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f2
V:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = f5
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	eM = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_add(eM, float64(1))
	if base.I32_wrap_i64(ci) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	Fn3694(m, 42, 85048)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
h:
	dc = 0
	aG = *(*int32)(unsafe.Add(a, _consts[77]))
	aH = base.B2i32(aF == dc)
	if aF != 0 {
		goto K
	}
	dd = 0
	bc = aG + 1
	*(*int32)(unsafe.Add(a, _consts[77])) = bc
	de = *(*int32)(unsafe.Add(a, _consts[80]))
	if aG < de {
		bg = bc
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ax
	df = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(df)
	dg = 0
	bd = *(*int32)(unsafe.Add(a, _consts[77]))
	aI = *(*int32)(unsafe.Add(a, _consts[80]))
	if bd <= aI {
		be = aI
		goto X
	}
	aJ = aI
Y:
	if aJ != 0 {
		goto Z
	}
	ab = 8
aa:
	if ab < bd {
		aJ = ab
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = ab
	be = ab
X:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[81]))
	bf = Fn1423(m, di, be*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[81])) = bf
	if bf != 0 {
		goto ab
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = e5
	goto C
l:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e3
	cT = Fn3800(m, b+1592, b+1576)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != -1 {
		goto k
	}
	goto m
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fa
	Fn1559(m, b+2608, b+1560, 96528, b+1544, 1211048, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b3
	eG = *(*float64)(unsafe.Add(a, uint32(x)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = eG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(U)
	K = x + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	L = x + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b3
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fb
	Fn3806(m, b+2304, b+1528, 85752, 1211120)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	Fn1511(m, b+2656, 2)
	a = m.M
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fd
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2600)))
	b7 = 7
	Q = base.B2i32(b6 == b7)
	P = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if b6 != b7 {
		goto ac
	}
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto ad
	}
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ff
	Fn3806(m, b+2288, b+1512, 89968, 1211192)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b8
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fj
	Fn1559(m, b+2272, b+1496, 89968, b+1480, 1066904, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ca = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ca
	cb = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cb
	cc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cc
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = X
	Fn2095(m, b+2640, b+1464, b+1448, b+1432)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fn
	Fn1559(m, b+2208, b+1416, 90120, b+1400, 1066976, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = B
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cd
	eH = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = eH
	if cd != 0 {
		goto af
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	Fn3694(m, 42, 85048)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
	goto ae
af:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fr
	Fn1559(m, b+2192, b+1384, 85752, b+1368, 1211264, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = B
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Y
	ce = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = Y
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cf
	eI = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = eI
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cf
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)))
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fv
	fx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fA
	Fn2507(m, b+2144, b+1352, b+1336, b+1320, b+1304, b+1288, b+1272)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[77]))
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, _consts[77])) = a5
	c6 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a4 < c6 {
		a9 = a5
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(J)
	c7 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[77]))
	aD = *(*int32)(unsafe.Add(a, _consts[80]))
	if a6 <= aD {
		a7 = aD
		goto ag
	}
	aE = aD
ah:
	if aE != 0 {
		goto ai
	}
	aa = 8
aj:
	if aa < a6 {
		aE = aa
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = aa
	a7 = aa
ag:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[81]))
	a8 = Fn1423(m, c9, a7*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[81])) = a8
	if a8 != 0 {
		goto ak
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	db = *(*int32)(unsafe.Add(a, _consts[81]))
	ba = db + a9*164 + -164
	bb = b + 1628
	if bb == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	aw = P
	aj = K
	ak = L
	al = H
	am = F
	an = G
	ao = x
	ap = E
	aq = I
	ax = B
	ar = Q
	aF = 0
	goto h
ak:
	da = *(*int32)(unsafe.Add(a, _consts[77]))
	a9 = da
	goto p
ai:
	aa = aE << 1
	goto aj
al:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dk = *(*int32)(unsafe.Add(a, _consts[81]))
	bh = dk + bg*164 + -164
	bi = b + 1628
	if bi == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	A = aw
	t = aj
	u = ak
	h = al
	y = am
	z = an
	i = ao
	v = ap
	d = aq
	e = ax
	as = ar
	at = aH
	bj = 0
	goto i
ab:
	dj = *(*int32)(unsafe.Add(a, _consts[77]))
	bg = dj
	goto o
Z:
	ab = aJ << 1
	goto aa
am:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[77])) = bt + -1
	f = A
	j = t
	k = u
	l = h
	n = y
	o = z
	q = i
	r = v
	p = d
	g = e
	aL = as
	aM = at
	goto n
L:
	bn = 0
	dE = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = dE + -1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	gR = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gR
	gS = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gW
	bo = 1
	V = at & bo
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(V)
	W = as & bo
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = Fn3674(m, bn, 6)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = bp + dG
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq))) = dF + 668
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 6
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gY
	bN = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	br = 3
	Fn1511(m, b+1888, br)
	a = m.M
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g0
	eN = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	T = v + base.I32_trunc_sat_f64_u(eN)
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = 4680833754942406656
	*(*float64)(unsafe.Add(a, uint32(T)+24)) = bN
	dH = 49926
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(dH)
	eO = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*float64)(unsafe.Add(a, uint32(T)+40)) = eO
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*uint8)(unsafe.Add(a, uint32(T)+18)) = uint8(g1)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(br)
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	if bs != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(V)
	dI = Fn3774(m, 158440)
	a = m.M
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(dI)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(W)
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ct
	Fn2020(m, b+1856, b+1256, 1067048, b+1240)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
ao:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(W)
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g8
	Fn299(m, b+1840, l1, b+1224)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(W)
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hb
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cv
	Fn307(m, b+1824, l1, b+1208, b+1192, b+1176, b+1160)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, _consts[77]))
	bt = dM
	goto q
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	bl = base.I32_trunc_sat_f64_u(bI)
	if bl != 0 {
		goto ap
	}
	bJ = float64(0)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = bJ
	if bl == 0 {
		goto O
	}
	goto N
ap:
	bJ = float64(1)
	goto aq
r:
	dD = *(*int32)(unsafe.Add(a, _consts[77]))
	bt = dD + -1
	goto q
c:
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gK
	Fn299(m, b+1920, l1, b+648)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gQ
	Fn307(m, b+1904, l1, b+632, b+616, b+600, b+584)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto r
Q:
	aQ = base.F64_convert_i32_u(base.B2i32(2 < uint32(aK&-5)) & base.B2i32(aK&-129 != 67))
	goto R
S:
	if bm == 6 {
		goto ar
	}
	bK = float64(0)
as:
	aR = bK
	goto T
ar:
	bK = float64(1)
	goto as
U:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f4
	Fn1514(m, b+2000, b+936)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto V
W:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f9
	Fn1559(m, b+2512, b+920, 85784, b+904, 1211552, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if aU != 32 {
		goto at
	}
	cj = 37
	*(*int64)(unsafe.Add(a, uint32(h))) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cj
	bL = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = bL
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aA
	Fn1899(m, b+1984, b+808, b+792, b+776)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gf
au:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gq
	Fn911(m, b+2496, b+760, b+744)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	gv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gw
	Fn299(m, b+1952, l1, b+728)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	gx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gz
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cq
	Fn307(m, b+1936, l1, b+712, b+696, b+680, b+664)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto r
at:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cl
	Fn3806(m, b+2448, b+888, 47120, 1676816)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cn
	co = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aB
	bM = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = bM
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cn
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	Fn2469(m, b+1968, b+872, b+856, b+840, b+824)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gl
	goto au
an:
	*(*uint16)(unsafe.Add(a, uint32(T)+6)) = uint16(bs)
	goto ao
J:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	aN = 1
	w = aM & aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	s = aL & aN
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hk
	Fn1559(m, b+1808, b+568, 96528, b+552, 1211624, aN)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hm
	if s != 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ho
	Fn3806(m, b+1792, b+536, 89968, 1067120)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	dT = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(base.B2i32(dT != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eQ) != 0))
ax:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aV
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hp
	if 1 < uint64(aV+-1) {
		goto ay
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto s
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = g
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cH
	eS = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = eS
	if cH != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	Fn3694(m, 42, 85048)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	bv = base.I32_trunc_sat_f64_u(f)
	if bv != 0 {
		goto aA
	}
	bO = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bO
	if bv == 0 {
		goto ax
	}
	goto aw
aA:
	bO = float64(1)
	goto aB
s:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ht
	Fn3806(m, b+2464, b+504, 89968, 1211696)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if dW == 7 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 4607182418800017408
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hv
	Fn3806(m, b+2432, b+488, 89968, 1211768)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hz
	Fn3806(m, b+1776, b+472, 89968, 1067192)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if cy != 1 {
		goto aE
	}
	au = base.B2i32(cx != 1) | base.F64_ne(bS, bT)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(au)
aF:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aW
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hE
	if 1 < uint64(aW+-1) {
		goto aG
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto t
	}
f:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hQ
	Fn3806(m, b+2400, b+328, 89968, 1067264)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if d5 != 0 {
		goto aH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	Fn3694(m, 42, 85048)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
ay:
	if aV == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hr
	dU = Fn3680(m, b+520)
	a = m.M
	if dU == 0 {
		goto d
	}
	goto s
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 2
	eR = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	bw = base.I32_trunc_sat_f64_u(eR)
	if bw != 0 {
		goto aI
	}
	bR = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bR
	if bw == 0 {
		goto aF
	}
	goto aD
aI:
	bR = float64(1)
	goto aJ
aE:
	bx = base.I32_wrap_i64(cx)
	by = base.I32_wrap_i64(cy)
	if by&-129 != 67 {
		goto aK
	}
	if bx&-129 == 67 {
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
		hA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = hA
		hB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = hB
		hC = *(*int64)(unsafe.Add(a, uint32(b)+1776))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = hC
		hD = *(*int64)(unsafe.Add(a, uint32(b)+1784))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = hD
		dZ = Fn3787(m, b+456, b+440)
		a = m.M
		au = base.B2i32(dZ == 0)
		goto e
	}
aK:
	if by != bx {
		au = 1
		goto e
	}
	au = base.B2i32(base.I32_trunc_sat_f64_u(bS) != base.I32_trunc_sat_f64_u(bT))
	goto e
t:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	hH = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hH
	hI = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hI
	Fn3806(m, b+2416, b+408, 84560, 1211840)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cA
	Fn3806(m, b+2384, b+392, 84576, 1211912)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cD
	cE = 4680945355372625920
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	Fn2464(m, b+1760, b+376, b+360, b+344)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hM
	goto f
aG:
	if aW == 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hG
	d0 = Fn3680(m, b+424)
	a = m.M
	if d0 == 0 {
		goto f
	}
	goto t
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hU
	Fn1559(m, b+1728, b+312, 89968, b+296, 1211984, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cF
	goto d
az:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hY
	Fn1559(m, b+1712, b+280, 85752, b+264, 1212056, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h0
	if s != 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aX
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h5
	if 1 < uint64(aX+-1) {
		goto aM
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto v
	}
g:
	if w != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iB
	Fn3692(m, b+8)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto b
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	bz = base.I32_trunc_sat_f64_u(f)
	if bz != 0 {
		goto aN
	}
	bW = float64(1)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bW
	if bz != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h2
	Fn3806(m, b+1696, b+248, 90120, 1067336)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = h4
	goto u
aN:
	bW = float64(0)
	goto aO
v:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h9
	Fn3806(m, b+1680, b+216, 90120, 1067408)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cI
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ia
	switch base.I32_wrap_i64(cI) + -11 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ih
	Fn3806(m, b+2368, b+168, 90144, 1212128)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
w:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ij
	Fn3806(m, b+2352, b+152, 90120, 1067480)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = il
	Fn2488(m, b+1664, b+136)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = 4621819117588971520
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = cJ
	im = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if im != cJ {
		goto aR
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	bA = base.F64_gt(eT, float64(10))
	if bA != 0 {
		goto x
	}
	if bA != 0 {
		goto aS
	}
	bZ = float64(0)
aT:
	aS = bZ
	aY = 2
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = aS
	goto g
aM:
	if aX == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h7
	eb = Fn3680(m, b+232)
	a = m.M
	if eb == 0 {
		goto g
	}
	goto v
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	id = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ie
	Fn2205(m, b+2368, b+200)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto w
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ic
	Fn2129(m, b+2368, b+184)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto w
x:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	ir = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ir
	is = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = is
	Fn3806(m, b+2336, b+88, 84560, 1212200)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	it = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iu
	Fn3806(m, b+2320, b+72, 85584, 1212272)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cK
	cL = 4680931611477278720
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	Fn2464(m, b+1648, b+56, b+40, b+24)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aS = eU
	aY = iz
	goto y
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = uint8(w)
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iq
	bB = Fn3800(m, b+120, b+104)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if bB == -1 {
		goto x
	}
	if bB == -1 {
		goto aU
	}
	b0 = float64(0)
aV:
	aS = b0
	aY = 2
	goto y
aS:
	bZ = float64(1)
	goto aT
aU:
	b0 = float64(1)
	goto aV
H:
	bC = int32(iC)
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = b + 1628
	bF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bF == 0 {
		goto z
	}
	if bE == 0 {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eo == bE {
		goto aW
	}
	aP = 0
aX:
	if aP != 0 {
		eV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
		ep = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
		eq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
		er = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
		es = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
		et = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
		eu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
		ev = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
		ew = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
		eW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
		ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))))
		ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))))
		aZ = aP
		O = eW
		R = ew
		S = ev
		ac = eu
		ad = et
		ae = es
		af = er
		ag = eq
		ah = ep
		av = eV
		Z = ex
		ai = ey
		aC = bD
		goto A
	}
	Fn21(m, aO, bD)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	aP = bF
	goto aX
F:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	goto G
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var jx, b, jy, jz, jA, jB, ch, jC, ci, jD, W, ad, ac, d, aE, jE int32
	var jF, jG, cj, jH, jI, ck, cl, jJ, jK, jL, jM, cm, jN, cn, jO, jP int32
	var jQ, co, jR, jS, jT, jU, cp, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, j5, j6, j7, j8, cq, cr, j9, cs, ct, aF, ae, ka, kb, kc, kd int32
	var U, ke, cu, af, cv, cw, kf, kg, kh, cx, ki, cy, kj, kk, kl, aG int32
	var km, kn, ko, cz, cA, cB, kp, cC, cD, cE, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, kz, kA, kB, kC, ag, kD, cF, kE, aH, cG, cH, ah, kF int32
	var cI, kG, aI, cJ, cK, ai, kH, cL, kI, aJ, cM, cN, aj, kJ, cO, kK int32
	var aK, cP, cQ, ak, kL, cR, kM, aL, cS, cT, al, kN, cU, kO, aM, cV int32
	var cW, am, kP, cX, kQ, aN, cY, cZ, kR, kS, kT, an, kU, c0, kV, aO int32
	var c1, c2, ao, kW, c3, kX, aP, c4, c5, ap, kY, c6, kZ, aQ, c7, c8 int32
	var aq, k0, c9, k1, aR, da, db, ar, k2, dc, k3, aS, dd, de, as, k4 int32
	var df, k5, aT, dg, dh, at, k6, di, k7, aU, dj, dk, k8, k9, la, dl int32
	var lb, dm, lc, aV, dn, do, ld, dp, le, aW, dq, dr, lf, ds, lg, aX int32
	var dt, du, lh, dv, li, aY, dw, dx, lj, dy, lk, aZ, dz, dA, ll, lm int32
	var ln, lo, dB, dC, dD, a0, au, lp, lq, lr, g, av, dE, dF, ls, dG int32
	var lt, a1, dH, dI, lu, dJ, lv, lw, lx, ly, a2, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, lV, lW, lX, dK, dL, dM, a3, aw, lY, lZ, l7, X, ax, dN, l8 int32
	var l9, ma, mb, mc, md, me, dO, mf, mg, mh, mi, mj, mk, ml, dP, mm int32
	var dQ, mn, a4, dR, dS, mo, dT, mp, a5, dU, dV, mq, dW, mr, a6, dX int32
	var dY, ms, dZ, mt, a7, d0, d1, mu, d2, mv, a8, d3, d4, mw, d5, mx int32
	var a9, d6, d7, my, mz, mA, d8, mB, d9, mC, ba, ea, eb, mD, ec, mE int32
	var bb, ed, ee, mF, ef, mG, bc, eg, eh, mH, ei, mI, bd, ej, ek, mJ int32
	var el, mK, be, em, en, mL, eo, mM, bf, ep, eq, mN, mO, er, mP, bg int32
	var es, et, mQ, eu, mR, bh, ev, ew, mS, ex, mT, bi, ey, ez, mU, eA int32
	var mV, bj, eB, eC, mW, eD, mX, bk, eE, eF, mY, mZ, eG, eH, eI, bl int32
	var ay, m0, m1, m2, k, Y, eJ, eK, m3, m4 int32
	var c, E, eL, m5, m6, m7, l, m8, m9, na, nb, nc, nd, ne, nf, eM int64
	var eN, eO, ng, nh, az, ni, nj, nk, eP, nl, nm, nn, no, np, nq, bm int64
	var eQ, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, bn, eR, nD int64
	var nE, nF, eS, nG, nH, nI, nJ, nK, eT, eU, nL, nM, eV, nN, nO, nP int64
	var nQ, nR, eW, eX, eY, eZ, nS, nT, nU, nV, nW, e0, nX, nY, e1, nZ int64
	var n0, n1, n2, n3, e2, n4, n5, e3, e4, e5, n6, n7, n8, n9, oa, e6 int64
	var ob, oc, od, bo, e7, V, oe, of, og, e8, e9, oh, oi, fa, fb, oj int64
	var ok, bp, ol, fc, om, on, oo, op, fd, oq, or, os, ot, ou, fe, h int64
	var ff, ov, ow, ox, oy, oz, oA, oB, oC, oD, fg, oE, oF, oG, oH, oI int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, fh, oS, fi, oT, oU, oV, oW int64
	var bq, fj, oX, oY, oZ, fk, fl, o0, o1, fm, fn, fo, o2, o3, o4, o5 int64
	var o6, fp, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, fq, pj int64
	var pk, fr, fs, pl, pm, ft, pn, po, pp, fu, fv, fw, fx, fy, br, pq int64
	var pr, fz, fA, fB, fC, fD, bs, ps, pt, fE, fF, fG, fH, fI, bt, pu int64
	var pv, fJ, fK, fL, fM, fN, bu, pw, px, fO, fP, fQ, fR, fS, bv, aA int64
	var fT, fU, fV, fW, fX, bw, py, pz, fY, fZ, f0, f1, f2, bx, pA, pB int64
	var pC, pD, pE, pF, pG, pH, pI, pJ, f3, pK, pL, pM, f4, f5, f6, f7 int64
	var f8, by, pN, pO, f9, ga, gb, gc, gd, bz, pP, pQ, ge, gf, gg, gh int64
	var gi, bA, pR, pS, gj, gk, gl, gm, gn, bB, pT, pU, gp, gq, gr, gs int64
	var gt, bC, aB, gu, gv, gw, gx, gy, bD, pV, pW, gz, gA, gB, gC, gD int64
	var bE, pX, pY, pZ, p0, p1, p2, p3, p4, gE, gF, p5, p6, p7, p8, p9 int64
	var qa, gG, gH, gI, gJ, gK, gL, bF, gM, gN, gO, gP, gQ, bG, gR, gS int64
	var gT, gU, gV, bH, gW, gX, gY, bI, gZ, g0, g1, g2, g3, bJ, qb, qc int64
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs int64
	var qt, qu, qv, qw, qx, aC, g4, g5, g6, g7, g8, aD, g9, qy, qz, ha int64
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, hb int64
	var qP, qQ, qR, qS, hc, qT, qU, qV, qW, qX, qY, hd, qZ, q0, q1, q2 int64
	var q3, q4, he, q5, q6, q7, q8, q9, ra, hf, rb, rc, rd, re, hg, rf int64
	var rg, hh, rh, ri, hi, hj, rj, rk, hk, rl, rm, rn, ro, rp, rq, rr int64
	var rs, rt, ru, rv, rw, hl, rx, ry, hm, hn, rz, rA, rB, ho, rC, rD int64
	var rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, hp, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, bK, bL, hq, hr, hs, r0, r1, r2, r3 int64
	var r4, r5, r6, r7, r8, r9, sa, sb, ht, sc, sd, se, sf, sg, sh, si int64
	var sj, sk, sl, sm, sn, so, sp, sq, bM, bN, bO, bP, sr, ss, st, su int64
	var hu, sv, sw, bQ, bR, hv, hw, sx, sy, sz, sA, hx, hy, hz, sB, sC int64
	var sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, hA, sN, sO, hB, hC, sP int64
	var sQ, sR, sS, sT, bS, sU, sV, sW, sX, hD, hE, hF, hG, hH, bT, hI int64
	var hJ, hK, hL, bU, hM, hN, hO, hP, hQ, bV, hR, hS, hT, hU, hV, bW int64
	var hW, hX, hY, bX, hZ, h0, h1, h2, h3, bY, sY, sZ, s0, s1, s2, s3 int64
	var s4, s5, s6, s7, h4, s8, s9, h5, h6, h7, h8, h9, ia, bZ, ib, ic int64
	var id, ie, b0, ig, ih, ii, ij, ik, b1, il, im, in, io, b2, ip, iq int64
	var ir, b3, is, it, iu, iv, iw, b4, ta, tb, tc, td, te, tf, ix, iy int64
	var iz, b5, iA, iB, iC, iD, iE, b6, iF, iG, iH, iI, iJ, b7, iK, iL int64
	var iM, b8, iN, iO, iP, iQ, iR, b9, tg, th, ti, tj, tk, tl, tm, tn int64
	var to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD int64
	var tE, iS, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, iT int64
	var e, f, ca, iU, tS, cb, iV, tT, tU, tV, iW, tW, tX, tY, cc, tZ float64
	var t0, iX, t1, iY, iZ, t2, i0, i1, t3, i2, i3, cd, t4, Z, t5, i4 float64
	var i5, t6, i6, i7, ce, i8, aa, i9, cf, ja, ab, jb, cg, jc, t7, t8 float64
	var t9, ua, ub, uc, jd, je, ud, F, ue, jf, G, uf, jg, H, ug, jh float64
	var I, uh, ji, J, ui, jj, K, uj, jk, L, uk, jl, ul, N, um, jm float64
	var O, un, jn, P, uo, jo, Q, up, jp, R, uq, jq, S, ur, jr, T float64
	var us, js, i, n, o, p, ut, q, uu, uv, uw, ux, uy, uz, jt, ju float64
	var uA, uB, uC, uD, uE, uF, j, jv, jw, r, s, t, u, v, w, x float64
	var y, z, A, B, C, D, uG float64
	jx = m.G0
	b = jx - 6400
	m.G0 = b
	if 33030144 <= uint32(b+4336) {
		goto G
	}
	jy = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(jy-(b+4336)) < 131073 {
		goto G
	}
	Fn1427(m, b+4336)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
G:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c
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
	jA = 0
	jB = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = Fn3674(m, jA, 6)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, _consts[2]))
	ci = ch + jC
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jB + 233
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(ch)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = E
	eL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = E
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = m7
	Fn36(m, b+4320, b+3024, l1, b+3008, b+2992, b+2976)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	W = base.I32_trunc_sat_f64_u(e)
	l = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	ad = base.I32_wrap_i64(l)
	if ad != 7 {
		goto bQ
	}
	if W == 0 {
		goto b
	}
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = f
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	d = ac + l1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	ca = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.I64_extend_i32_u(aE) & 255
	if 1 < uint32((aE+-1)&255) {
		goto bR
	}
	iU = float64(0)
	if base.F64_gt(ca, iU)|base.F64_lt(ca, iU) == 1 {
		goto H
	}
b:
	iT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iT
	*(*int64)(unsafe.Add(a, uint32(l0))) = iT
	m.G0 = b + 6400
	return
a:
	return
H:
	na = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = nb
	Fn3806(m, b+4288, b+2944, 147936, 1326680)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = nf
	Fn3806(m, b+6384, b+2928, 159568, 1326752)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = eM
	tS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	cj = base.I32_trunc_sat_f64_u(tS)
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))))
	if eO != 7 {
		goto bS
	}
	if cj == 0 {
		goto d
	}
bS:
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = nh
	Fn3806(m, b+6384, b+2912, 146088, 1326824)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = az
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = nk
	cb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	Fn3806(m, b+4240, b+2896, 146088, 1326896)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = az
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = cb
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	iV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if az != 1 {
		goto bT
	}
	if eP != 1 {
		goto d
	}
	if base.F64_eq(cb, iV) != 0 {
		goto g
	}
d:
	np = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = nq
	Fn3806(m, b+6384, b+2848, 146088, 1326968)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bm
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = eQ
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if base.I32_wrap_i64(bm) != 7 {
		goto bU
	}
	tT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if base.I32_trunc_sat_f64_u(tT) == 0 {
		goto g
	}
bU:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = nt
	Fn3806(m, b+6384, b+2832, 159568, 1327112)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = nv
	if nr == 1 {
		cm = b + 4256
		goto bV
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nx
	Fn1523(m, b+6384, b+2816)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cm = b + 6384
bV:
	tU = *(*float64)(unsafe.Add(a, uint32(cm)))
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	if ny == 1 {
		cn = b + 4288
		goto bW
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = nA
	Fn1523(m, b+3712, b+2800)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	cn = b + 3712
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	tV = *(*float64)(unsafe.Add(a, uint32(cn)))
	iW = base.F64_sub(tU, tV)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = iW
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = nC
	Fn3806(m, b+6384, b+2784, 149136, 1327040)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bn
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = eR
	if base.I32_wrap_i64(bn) != 7 {
		goto I
	}
	tW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if base.I32_trunc_sat_f64_u(tW) != 0 {
		goto I
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	tX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	iX = tX
	eY = nD
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = eY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = iX
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4602678819172646912
	eZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = eZ
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if nS != eZ {
		goto bY
	}
	t1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if base.F64_lt(t1, float64(0.5)) != 0 {
		goto J
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4621819117588971520
	e1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = e1
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if nZ != e1 {
		goto b0
	}
	t2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if base.F64_lt(t2, float64(10)) != 0 {
		goto K
	}
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4636737291354636288
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = e5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if n6 != e5 {
		goto b2
	}
	t3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if base.F64_lt(t3, float64(100)) != 0 {
		goto L
	}
b3:
	e7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 4680548431674998784
	Z = float64(84576)
	V = e7
e:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = og
	Fn3806(m, b+6384, b+2528, 159616, 1327184)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = e8
	oh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = oi
	Fn3806(m, b+6384, b+2512, 88496, 1327256)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = fb
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fa
	*(*int64)(unsafe.Add(a, uint32(l5))) = fb
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if j7 != 7 {
		goto b4
	}
	t5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if base.I32_trunc_sat_f64_u(t5) == 0 {
		goto f
	}
b4:
	if eO != 7 {
		goto b5
	}
	if cj == 0 {
		goto f
	}
b5:
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ok
	Fn3806(m, b+6384, b+2496, 159616, 1327328)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = bp
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = ol
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	if bp != 1 {
		goto b6
	}
	if fc != 1 {
		goto h
	}
	if base.F64_eq(i5, i4) != 0 {
		goto f
	}
h:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[42]))))
	aF = cs * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43])))
	ka = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[44])))
	if uint32(ka) <= uint32(ae) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43]))) = ae + ct
	kb = *(*int32)(unsafe.Add(a, _consts[45]))
	kc = 72
	*(*uint8)(unsafe.Add(a, uint32(kb+int32(uint32(ae)>>4)))) = uint8(kc)
	U = ae
b8:
	ke = 0
	cu = *(*int32)(unsafe.Add(a, _consts[2]))
	af = cu + U
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ke
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 4
	cv = U + 16
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	base.MemoryFill(m, cu+cv, int32(0), int32(32))
	t6 = *(*float64)(unsafe.Add(a, uint32(d)+3048))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = t6
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3056)))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fd
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = oq
	Fn3768(m, U, 0, b+2448)
	a = m.M
	cw = ac + U
	*(*int32)(unsafe.Add(a, uint32(cw))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = base.F64_convert_i32_u(U)
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = os
	Fn3806(m, b+6384, b+2432, 159616, 1328912)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ou
	kg = 0
	kh = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = Fn3674(m, kg, 6)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, _consts[2]))
	cy = cx + ki
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kh + 420
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = base.F64_convert_i32_u(cx)
	fe = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = fe
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = h
	ff = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h
	Fn360(m, b+6384, b+2416, l1, b+2400, b+2384, b+2368, b+2352, b+2336, b+2320)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = oD
	kk = *(*int32)(unsafe.Add(a, uint32(cw)))
	if uint32(kk) < 2 {
		goto b9
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if 1 < uint64(fg+-1) {
		goto ca
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	i7 = float64(0)
	if base.F64_gt(i6, i7)|base.F64_lt(i6, i7) == 1 {
		goto M
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = f
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = hb
	uu = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = uu
	if hb == 0 {
		goto cb
	}
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = qS
	Fn1559(m, b+4112, b+1344, 122360, b+1328, 1329272, 1)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = f
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hc
	uv = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = uv
	if hc == 0 {
		goto cc
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qW
	Fn1559(m, b+4064, b+1312, 140880, b+1296, 1329344, 1)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	a2 = b + 4064
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = f
	qX = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = qY
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	uw = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = hd
	if hd == 0 {
		goto ce
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = q2
	Fn1559(m, b+6384, b+1280, 140864, b+1264, 1329416, 1)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = f
	he = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = he
	ux = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = ux
	if he == 0 {
		goto cf
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = q8
	Fn1559(m, b+6384, b+1248, 92320, b+1232, 1329488, 1)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ra
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = f
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = hf
	uy = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = uy
	if hf == 0 {
		goto cg
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = re
	Fn1559(m, b+4016, b+1216, 92336, b+1200, 1329560, 1)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if ad < 6 {
		goto i
	}
	if base.B2i32(ad == 7)&base.B2i32(W == 0) != 0 {
		goto i
	}
	if ad|128 == 195 {
		goto i
	}
	hg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = hg
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = rg
	hh = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hg
	Fn1765(m, b+4000, b+1184, b+1168)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
ch:
	hi = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hi
	hj = 4684827730930302976
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hi
	rj = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = rk
	Fn1710(m, l2, b+1152, b+1136)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if hk == 0 {
		goto N
	}
	if hk != 7 {
		goto ci
	}
	uz = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(uz) == 0 {
		goto N
	}
ci:
	rl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ro
	Fn3806(m, b+3952, b+1120, 145608, 1329632)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = rq
	rr = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = rr
	rs = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = rs
	Fn3806(m, b+3920, b+1104, 92344, 1329704)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ru
	Fn3806(m, b+3904, b+1088, 140752, 1329776)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b)+3912))
	if lH != 6 {
		goto cj
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = rw
	Fn1927(m, b+3584, b+960)
	a = m.M
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(hl+-1) {
		goto ck
	}
	jt = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ju = float64(0)
	if base.F64_gt(jt, ju)|base.F64_lt(jt, ju) == 1 {
		goto O
	}
P:
	r5 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = r5
	r6 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = r6
	Fn3806(m, b+3856, b+816, 92344, 1329992)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	r7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = r7
	uE = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = uE
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	dL = 72
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(dK<<1)+uint32(_consts[42]))))
	a3 = dK * 12
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	lY = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[44])))
	if uint32(lY) <= uint32(aw) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43]))) = aw + dM
	lZ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*uint8)(unsafe.Add(a, uint32(lZ+int32(uint32(aw)>>4)))) = uint8(dL)
	X = aw
cm:
	ax = ac + X
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = X + 16
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	r8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = r9
	Fn3768(m, X, dN, b+800)
	a = m.M
	sa = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sb
	Fn3768(m, X, 1, b+784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(X)
	ht = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ht
	sc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = sg
	Fn1776(m, b+3872, b+768, b+752, b+736)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
cn:
	sh = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = si
co:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = so
	Fn2464(m, b+3984, b+720, b+704, b+688)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
cp:
	sp = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sp
	sq = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sq
	Fn3806(m, b+6384, b+576, 92344, 1330208)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	Fn3806(m, b+6384, b+560, 159408, 1330280)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bP
	sr = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bO
	st = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = st
	su = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = su
	Fn2464(m, b+4208, b+544, b+528, b+512)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto b
bR:
	if aE&255 == 0 {
		goto b
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = m9
	jE = Fn3680(m, b+2960)
	a = m.M
	if jE == 0 {
		goto b
	}
	goto H
bT:
	ck = base.I32_wrap_i64(eP)
	cl = base.I32_wrap_i64(az)
	if cl&-129 != 67 {
		goto cq
	}
	if ck&-129 == 67 {
		goto cr
	}
cq:
	if cl != ck {
		goto d
	}
	if base.I32_trunc_sat_f64_u(cb) != base.I32_trunc_sat_f64_u(iV) {
		goto d
	}
	goto g
cr:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = no
	jJ = Fn3787(m, b+2880, b+2864)
	a = m.M
	if jJ != 0 {
		goto g
	}
	goto d
I:
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = nF
	Fn3806(m, b+6384, b+2768, 159568, 1327112)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eS
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = nG
	if eS == 1 {
		co = b + 4288
		goto cs
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = nI
	Fn1523(m, b+3712, b+2752)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	co = b + 3712
cs:
	tY = *(*float64)(unsafe.Add(a, uint32(co)))
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = nK
	Fn3806(m, b+6384, b+2736, 149136, 1327040)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = eT
	cc = base.F64_sub(iW, tY)
ct:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if jS != 7 {
		goto cu
	}
	tZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if base.I32_trunc_sat_f64_u(tZ) == 0 {
		iX = cc
		eY = 1
		goto bX
	}
cu:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = nM
	Fn3806(m, b+6384, b+2720, 159568, 1327112)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eV
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = nN
	if eV == 1 {
		cp = b + 4288
		goto cv
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = nP
	Fn1523(m, b+3712, b+2704)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	cp = b + 3712
cv:
	t0 = *(*float64)(unsafe.Add(a, uint32(cp)))
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = nR
	Fn3806(m, b+6384, b+2688, 149136, 1327040)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = eW
	cc = base.F64_sub(cc, t0)
	goto ct
J:
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(e0+-1) {
		goto cw
	}
	iY = *(*float64)(unsafe.Add(a, uint32(l5)))
	iZ = float64(0)
	if base.F64_gt(iY, iZ)|base.F64_lt(iY, iZ) != 1 {
		goto j
	}
cx:
	Z = float64(159128)
	V = 195
	goto e
bY:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = nW
	jW = Fn3800(m, b+2672, b+2656)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 1 {
		goto bZ
	}
	goto J
j:
	Z = float64(155576)
	V = 195
	goto e
cw:
	if e0 == 0 {
		goto j
	}
	nX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = nY
	jY = Fn3680(m, b+2544)
	a = m.M
	if jY != 0 {
		goto cx
	}
	goto j
K:
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(e2+-1) {
		goto cy
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	i1 = float64(0)
	if base.F64_gt(i0, i1)|base.F64_lt(i0, i1) == 1 {
		goto Q
	}
R:
	e4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 4684079513267601408
	Z = float64(140848)
	V = e4
	goto e
b0:
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = n3
	jZ = Fn3800(m, b+2640, b+2624)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ != 1 {
		goto b1
	}
	goto K
Q:
	e3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 4685304369220943872
	Z = float64(176496)
	V = e3
	goto e
cy:
	if e2 == 0 {
		goto R
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = n5
	j1 = Fn3680(m, b+2560)
	a = m.M
	if j1 == 0 {
		goto R
	}
	goto Q
L:
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(e6+-1) {
		goto cz
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	i3 = float64(0)
	if base.F64_gt(i2, i3)|base.F64_lt(i2, i3) != 1 {
		goto k
	}
	cd = float64(158920)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = cd
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = od
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = bo
	t4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	Z = t4
	V = bo
	goto e
b2:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = oa
	j2 = Fn3800(m, b+2608, b+2592)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if j2 != 1 {
		goto b3
	}
	goto L
k:
	cd = float64(155632)
	goto S
cz:
	if e6 == 0 {
		goto k
	}
	ob = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = oc
	j4 = Fn3680(m, b+2576)
	a = m.M
	if j4 == 0 {
		goto k
	}
	cd = float64(158920)
	goto S
f:
	hu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if hu == 0 {
		goto cA
	}
	if hu != 7 {
		goto T
	}
	uF = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(uF) != 0 {
		goto T
	}
cA:
	sv = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sv
	sw = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sw
	Fn3806(m, b+6384, b+64, 84560, 1331360)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn3806(m, b+6384, b+48, 135360, 1331432)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = hw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = hw
	sx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = sA
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	j = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = j
	hx = base.I64_extend_i32_u(dO)
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hx
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hy
	hz = l + -1
	if 3 < uint64(hz) {
		goto l
	}
	switch base.I32_wrap_i64(hz) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto cB
	}
	ix = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ix) {
		goto cC
	}
	iy = ix
cD:
	b5 = iy
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = b5
	B = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	iB = iA + -1
	if 3 < uint64(iB) {
		goto m
	}
	switch base.I32_wrap_i64(iB) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto cE
	}
	iC = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(iC) {
		goto cF
	}
	iD = iC
cG:
	b6 = iD
V:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b6
	C = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	iG = iF + -1
	if 3 < uint64(iG) {
		goto n
	}
	switch base.I32_wrap_i64(iG) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto cH
	}
	iH = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(iH) {
		goto cI
	}
	iI = iH
cJ:
	b7 = iI
W:
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = b7
	switch dO + -1 {
	case 0:
		goto cK
	default:
	case 3:
		goto cL
	}
cM:
	b8 = hx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b8
	D = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	iO = iN + -1
	if 3 < uint64(iO) {
		goto o
	}
	switch base.I32_wrap_i64(iO) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cN
	}
	iP = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(iP) {
		goto cO
	}
	iQ = iP
cP:
	b9 = iQ
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = b9
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tl
	Fn2513(m, b+6384, b+32, b+16, b, 6, b+3040)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto b
b6:
	cq = base.I32_wrap_i64(fc)
	cr = base.I32_wrap_i64(bp)
	if cr&-129 != 67 {
		goto cQ
	}
	if cq&-129 == 67 {
		goto cR
	}
cQ:
	if cr != cq {
		goto h
	}
	if base.I32_trunc_sat_f64_u(i5) != base.I32_trunc_sat_f64_u(i4) {
		goto h
	}
	goto f
cR:
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = op
	j9 = Fn3787(m, b+2480, b+2464)
	a = m.M
	if j9 != 0 {
		goto f
	}
	goto h
b7:
	kd = Fn3696(m, ct, 72)
	a = m.M
	U = kd
	goto b8
cg:
	Fn3694(m, 42, 85048)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn3694(m, 42, 85048)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn3694(m, 42, 85048)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	Fn3694(m, 42, 85048)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	Fn3694(m, 42, 85048)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = qM
	Fn2464(m, b+6384, b+1680, b+1664, b+1648)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = qO
	goto b
aa:
	qF = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qG
	goto Z
p:
	qj = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = qj
	qk = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = qk
	Fn3806(m, b+4032, b+1840, 84560, 1330712)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	ql = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = qo
	qp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	ut = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = qp
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	dC = 72
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[42]))))
	a0 = dB * 12
	au = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	lp = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	if uint32(lp) <= uint32(au) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43]))) = au + dD
	lq = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*uint8)(unsafe.Add(a, uint32(lq+int32(uint32(au)>>4)))) = uint8(dC)
	g = au
cT:
	av = ac + g
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = g + 16
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = qr
	Fn3768(m, g, dE, b+1824)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = qt
	Fn3768(m, g, 1, b+1808)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = qv
	Fn3768(m, g, 2, b+1792)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = qx
	Fn3768(m, g, 3, b+1776)
	a = m.M
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aC
	dF = b + 1760
	q = *(*float64)(unsafe.Add(a, uint32(dF)))
	g4 = *(*int64)(unsafe.Add(a, uint32(dF)+8))
	g5 = g4 + -1
	if 3 < uint64(g5) {
		goto q
	}
	switch base.I32_wrap_i64(g5) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cU
	}
	g6 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(g6) {
		goto cV
	}
	g7 = g6
cW:
	aD = g7
ab:
	lu = *(*int32)(unsafe.Add(a, _consts[2]))
	dJ = lu + g
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 5
	if aD == 0 {
		goto cX
	}
	g9 = aD
cY:
	*(*int64)(unsafe.Add(a, uint32(dJ+32)+16)) = g9
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qz
	Fn3768(m, g, 5, b+1744)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3432)) = base.F64_convert_i32_u(g)
	ha = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ha
	qA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = qE
	Fn1776(m, b+4048, b+1728, b+1712, b+1696)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto aa
cZ:
	Fn3694(m, 42, 85048)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Fn3694(m, 42, 85048)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	fp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if fp == 0 {
		goto ac
	}
	if fp != 7 {
		goto c1
	}
	uc = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(uc) == 0 {
		goto ac
	}
c1:
	o7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = pa
	Fn3806(m, b+4128, b+2304, 145608, 1330352)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = pc
	pd = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = pd
	pe = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = pe
	Fn3806(m, b+4096, b+2288, 84560, 1330424)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = pg
	Fn3806(m, b+4080, b+2272, 135360, 1330496)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+4088))
	if kz != 6 {
		goto c2
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = pi
	Fn1927(m, b+3552, b+2064)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if 1 < uint64(fq+-1) {
		goto c3
	}
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	je = float64(0)
	if base.F64_gt(jd, je)|base.F64_lt(jd, je) == 1 {
		goto ad
	}
	goto p
M:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = f
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3072)))
	ce = *(*float64)(unsafe.Add(a, uint32(d)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = base.I64_extend_i32_u(aG) & 255
	if 1 < uint32((aG+-1)&255) {
		goto c4
	}
	i8 = float64(0)
	if base.F64_gt(ce, i8)|base.F64_lt(ce, i8) == 1 {
		goto c
	}
ae:
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = oJ
	Fn3806(m, b+4160, b+1520, 148216, 1328984)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if oK == 1 {
		cz = b + 4160
		goto c5
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = oM
	Fn1523(m, b+6384, b+1504)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	cz = b + 6384
c5:
	aa = *(*float64)(unsafe.Add(a, uint32(cz)))
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) == 0 {
		goto c6
	}
	cB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
c7:
	oN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if oN == 1 {
		cC = l6
		goto c8
	}
	oO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = oP
	Fn1523(m, b+3712, b+1488)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	cC = b + 3712
c8:
	ab = *(*float64)(unsafe.Add(a, uint32(cC)))
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto c9
	}
	cE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
da:
	if cE&cB != 0 {
		goto c
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = oR
	Fn3806(m, b+6384, b+1472, 159568, 1329056)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = fh
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 4636737291354636288
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = fi
	if fh != fi {
		goto db
	}
	t7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if base.F64_gt(t7, float64(100)) == 0 {
		goto c
	}
dc:
	bq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = f
	kt = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3072)) = uint8(kt)
	*(*int64)(unsafe.Add(a, uint32(d)+3064)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = f
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3088)))
	t8 = *(*float64)(unsafe.Add(a, uint32(d)+3080))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fj
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = oX
	Fn3771(m, U, 0, b+1424)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = oZ
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	t9 = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = t9
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = fk
	if fk == 0 {
		goto c0
	}
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fl
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = o1
	fm = 4684705960017526784
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fl
	Fn1559(m, b+4048, b+1408, 122360, b+1392, 1329128, 1)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	fn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fn
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = f
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = fo
	ua = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = ua
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = f
	o2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3104)))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = o2
	ub = *(*float64)(unsafe.Add(a, uint32(d)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = ub
	if fo == 0 {
		goto cZ
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = o6
	Fn1559(m, b+3968, b+1376, 140880, b+1360, 1329200, 1)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	a2 = b + 3968
	goto cd
ca:
	if fg == 0 {
		goto c
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = oF
	kl = Fn3680(m, b+1552)
	a = m.M
	if kl == 0 {
		goto c
	}
	goto M
c4:
	if aG&255 == 0 {
		goto ae
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = oH
	km = Fn3680(m, b+1536)
	a = m.M
	if km != 0 {
		goto c
	}
	goto ae
c6:
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		cA = 0
		goto dd
	}
	i9 = float64(4.294967296e+09)
	cf = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), i9)), aa)
	if base.F64_lt(cf, float64(0)) != 0 {
		goto de
	}
	ja = cf
df:
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ja))
dd:
	cB = cA
	goto c7
de:
	ja = base.F64_add(cf, i9)
	goto df
c9:
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		cD = 0
		goto dg
	}
	jb = float64(4.294967296e+09)
	cg = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), jb)), ab)
	if base.F64_lt(cg, float64(0)) != 0 {
		goto dh
	}
	jc = cg
di:
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(jc))
dg:
	cE = cD
	goto da
dh:
	jc = base.F64_add(cg, jb)
	goto di
db:
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oW
	kr = Fn3800(m, b+1456, b+1440)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if kr != -1 {
		goto c
	}
	goto dc
ac:
	p3 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p3
	p4 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = p4
	Fn3806(m, b+4144, b+1632, 84560, 1330784)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gE
	Fn3806(m, b+4112, b+1616, 135360, 1330856)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = f
	p5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = qa
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	i = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = i
	gG = base.I64_extend_i32_u(dl)
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = gG
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gH
	gI = l + -1
	if 3 < uint64(gI) {
		goto r
	}
	switch base.I32_wrap_i64(gI) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto dj
	}
	gJ = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(gJ) {
		goto dk
	}
	gK = gJ
dl:
	bF = gK
af:
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bF
	n = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	gN = gM + -1
	if 3 < uint64(gN) {
		goto s
	}
	switch base.I32_wrap_i64(gN) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto dm
	}
	gO = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(gO) {
		goto dn
	}
	gP = gO
do:
	bG = gP
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bG
	o = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	gR = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	gS = gR + -1
	if 3 < uint64(gS) {
		goto t
	}
	switch base.I32_wrap_i64(gS) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto dp
	}
	gT = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(gT) {
		goto dq
	}
	gU = gT
dr:
	bH = gU
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bH
	switch dl + -1 {
	case 0:
		goto ds
	default:
	case 3:
		goto dt
	}
du:
	bI = gG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bI
	p = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	g0 = gZ + -1
	if 3 < uint64(g0) {
		goto u
	}
	switch base.I32_wrap_i64(g0) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto dv
	}
	g1 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(g1) {
		goto dw
	}
	g2 = g1
dx:
	bJ = g2
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bJ
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = qg
	Fn2513(m, b+6384, b+1600, b+1584, b+1568, 6, b+3280)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = qi
	goto b
c2:
	pG = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = pH
	Fn3806(m, b+3808, b+2256, 86128, 1686176)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	pI = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = pI
	pJ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = pJ
	Fn3806(m, b+3792, b+2240, 84560, 1686248)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = f3
	pK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pK
	ul = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = ul
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = pM
	an = b + 2224
	f4 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	f5 = f4 + -1
	if 3 < uint64(f5) {
		goto ak
	}
	switch base.I32_wrap_i64(f5) {
	default:
	case 1, 2:
		goto ak
	case 3:
		goto dy
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(an)))
	if 18444492273895866367 < uint64(f6) {
		goto dz
	}
	f7 = f6
dA:
	by = f7
al:
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = by
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = pO
	ao = b + 2208
	f9 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	ga = f9 + -1
	if 3 < uint64(ga) {
		goto am
	}
	switch base.I32_wrap_i64(ga) {
	default:
	case 1, 2:
		goto am
	case 3:
		goto dB
	}
	gb = *(*int64)(unsafe.Add(a, uint32(ao)))
	if 18444492273895866367 < uint64(gb) {
		goto dC
	}
	gc = gb
dD:
	bz = gc
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bz
	pP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = pQ
	ap = b + 2192
	ge = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	gf = ge + -1
	if 3 < uint64(gf) {
		goto ao
	}
	switch base.I32_wrap_i64(gf) {
	default:
	case 1, 2:
		goto ao
	case 3:
		goto dE
	}
	gg = *(*int64)(unsafe.Add(a, uint32(ap)))
	if 18444492273895866367 < uint64(gg) {
		goto dF
	}
	gh = gg
dG:
	bA = gh
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bA
	pR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pS
	aq = b + 2176
	gj = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	gk = gj + -1
	if 3 < uint64(gk) {
		goto aq
	}
	switch base.I32_wrap_i64(gk) {
	default:
	case 1, 2:
		goto aq
	case 3:
		goto dH
	}
	gl = *(*int64)(unsafe.Add(a, uint32(aq)))
	if 18444492273895866367 < uint64(gl) {
		goto dI
	}
	gm = gl
dJ:
	bB = gm
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bB
	pT = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = pU
	ar = b + 2160
	gp = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	gq = gp + -1
	if 3 < uint64(gq) {
		goto as
	}
	switch base.I32_wrap_i64(gq) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto dK
	}
	gr = *(*int64)(unsafe.Add(a, uint32(ar)))
	if 18444492273895866367 < uint64(gr) {
		goto dL
	}
	gs = gr
dM:
	bC = gs
at:
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bC
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aB
	as = b + 2144
	gu = *(*int64)(unsafe.Add(a, uint32(as)+8))
	gv = gu + -1
	if 3 < uint64(gv) {
		goto au
	}
	switch base.I32_wrap_i64(gv) {
	default:
	case 1, 2:
		goto au
	case 3:
		goto dN
	}
	gw = *(*int64)(unsafe.Add(a, uint32(as)))
	if 18444492273895866367 < uint64(gw) {
		goto dO
	}
	gx = gw
dP:
	bD = gx
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bD
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = pW
	at = b + 2128
	gz = *(*int64)(unsafe.Add(a, uint32(at)+8))
	gA = gz + -1
	if 3 < uint64(gA) {
		goto aw
	}
	switch base.I32_wrap_i64(gA) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto dQ
	}
	gB = *(*int64)(unsafe.Add(a, uint32(at)))
	if 18444492273895866367 < uint64(gB) {
		goto dR
	}
	gC = gB
dS:
	bE = gC
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bE
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = p2
	Fn2513(m, b+4064, b+2112, b+2096, b+2080, 7, b+3360)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto Z
ad:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fr
	Fn3806(m, b+4016, b+2032, 86128, 1330568)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	pl = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = pl
	pm = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = pm
	Fn3806(m, b+3984, b+2016, 84560, 1330640)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ft
	pn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = pn
	ud = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = ud
	po = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = pp
	ag = b + 2000
	fu = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	fv = fu + -1
	if 3 < uint64(fv) {
		goto ay
	}
	switch base.I32_wrap_i64(fv) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto dT
	}
	fw = *(*int64)(unsafe.Add(a, uint32(ag)))
	if 18444492273895866367 < uint64(fw) {
		goto dU
	}
	fx = fw
dV:
	br = fx
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = br
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = pr
	ah = b + 1984
	fz = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	fA = fz + -1
	if 3 < uint64(fA) {
		goto aA
	}
	switch base.I32_wrap_i64(fA) {
	default:
	case 1, 2:
		goto aA
	case 3:
		goto dW
	}
	fB = *(*int64)(unsafe.Add(a, uint32(ah)))
	if 18444492273895866367 < uint64(fB) {
		goto dX
	}
	fC = fB
dY:
	bs = fC
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = bs
	ps = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pt
	ai = b + 1968
	fE = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	fF = fE + -1
	if 3 < uint64(fF) {
		goto aC
	}
	switch base.I32_wrap_i64(fF) {
	default:
	case 1, 2:
		goto aC
	case 3:
		goto dZ
	}
	fG = *(*int64)(unsafe.Add(a, uint32(ai)))
	if 18444492273895866367 < uint64(fG) {
		goto d0
	}
	fH = fG
d1:
	bt = fH
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bt
	pu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pv
	aj = b + 1952
	fJ = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	fK = fJ + -1
	if 3 < uint64(fK) {
		goto aE
	}
	switch base.I32_wrap_i64(fK) {
	default:
	case 1, 2:
		goto aE
	case 3:
		goto d2
	}
	fL = *(*int64)(unsafe.Add(a, uint32(aj)))
	if 18444492273895866367 < uint64(fL) {
		goto d3
	}
	fM = fL
d4:
	bu = fM
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bu
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = px
	ak = b + 1936
	fO = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	fP = fO + -1
	if 3 < uint64(fP) {
		goto aG
	}
	switch base.I32_wrap_i64(fP) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto d5
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(ak)))
	if 18444492273895866367 < uint64(fQ) {
		goto d6
	}
	fR = fQ
d7:
	bv = fR
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bv
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aA
	al = b + 1920
	fT = *(*int64)(unsafe.Add(a, uint32(al)+8))
	fU = fT + -1
	if 3 < uint64(fU) {
		goto aI
	}
	switch base.I32_wrap_i64(fU) {
	default:
	case 1, 2:
		goto aI
	case 3:
		goto d8
	}
	fV = *(*int64)(unsafe.Add(a, uint32(al)))
	if 18444492273895866367 < uint64(fV) {
		goto d9
	}
	fW = fV
ea:
	bw = fW
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bw
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pz
	am = b + 1904
	fY = *(*int64)(unsafe.Add(a, uint32(am)+8))
	fZ = fY + -1
	if 3 < uint64(fZ) {
		goto aK
	}
	switch base.I32_wrap_i64(fZ) {
	default:
	case 1, 2:
		goto aK
	case 3:
		goto eb
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(am)))
	if 18444492273895866367 < uint64(f0) {
		goto ec
	}
	f1 = f0
ed:
	bx = f1
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bx
	pA = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pF
	Fn2513(m, b+4048, b+1888, b+1872, b+1856, 7, b+3480)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto aa
c3:
	if fq == 0 {
		goto p
	}
	pj = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = pk
	kA = Fn3680(m, b+2048)
	a = m.M
	if kA == 0 {
		goto p
	}
	goto ad
aM:
	br = fu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jf)) | -2251799813685248
	goto az
ay:
	ue = *(*float64)(unsafe.Add(a, uint32(ag)))
	jf = ue
	goto aM
dT:
	F = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_ge(F, float64(0)) == 0 {
		goto ee
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		jf = F
		goto aM
	}
ee:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto aN
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto aN
	}
	cH = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
ef:
	br = base.I64_extend_i32_u(cH) | -2212217395085312
	goto az
dU:
	fx = 9221120237041090560
	goto dV
aN:
	kD = 0
	cF = Fn3674(m, kD, 4)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = cF + kE
	fy = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(F, float64(0))
	if uint64(fy) < 4294967296 {
		goto eg
	}
	cG = 2
eh:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cG
	cH = cF
	goto ef
eg:
	cG = 1
	goto eh
aO:
	bs = fz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jg)) | -2251799813685248
	goto aB
aA:
	uf = *(*float64)(unsafe.Add(a, uint32(ah)))
	jg = uf
	goto aO
dW:
	G = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_ge(G, float64(0)) == 0 {
		goto ei
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		jg = G
		goto aO
	}
ei:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto aP
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto aP
	}
	cK = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
ej:
	bs = base.I64_extend_i32_u(cK) | -2212217395085312
	goto aB
dX:
	fC = 9221120237041090560
	goto dY
aP:
	kF = 0
	cI = Fn3674(m, kF, 4)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = cI + kG
	fD = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(G, float64(0))
	if uint64(fD) < 4294967296 {
		goto ek
	}
	cJ = 2
el:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cJ
	cK = cI
	goto ej
ek:
	cJ = 1
	goto el
aQ:
	bt = fE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jh)) | -2251799813685248
	goto aD
aC:
	ug = *(*float64)(unsafe.Add(a, uint32(ai)))
	jh = ug
	goto aQ
dZ:
	H = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_ge(H, float64(0)) == 0 {
		goto em
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		jh = H
		goto aQ
	}
em:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto aR
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto aR
	}
	cN = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
en:
	bt = base.I64_extend_i32_u(cN) | -2212217395085312
	goto aD
d0:
	fH = 9221120237041090560
	goto d1
aR:
	kH = 0
	cL = Fn3674(m, kH, 4)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = cL + kI
	fI = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(H, float64(0))
	if uint64(fI) < 4294967296 {
		goto eo
	}
	cM = 2
ep:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cM
	cN = cL
	goto en
eo:
	cM = 1
	goto ep
aS:
	bu = fJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ji)) | -2251799813685248
	goto aF
aE:
	uh = *(*float64)(unsafe.Add(a, uint32(aj)))
	ji = uh
	goto aS
d2:
	I = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_ge(I, float64(0)) == 0 {
		goto eq
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		ji = I
		goto aS
	}
eq:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto aT
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto aT
	}
	cQ = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
er:
	bu = base.I64_extend_i32_u(cQ) | -2212217395085312
	goto aF
d3:
	fM = 9221120237041090560
	goto d4
aT:
	kJ = 0
	cO = Fn3674(m, kJ, 4)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = cO + kK
	fN = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(I, float64(0))
	if uint64(fN) < 4294967296 {
		goto es
	}
	cP = 2
et:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cP
	cQ = cO
	goto er
es:
	cP = 1
	goto et
aU:
	bv = fO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jj)) | -2251799813685248
	goto aH
aG:
	ui = *(*float64)(unsafe.Add(a, uint32(ak)))
	jj = ui
	goto aU
d5:
	J = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_ge(J, float64(0)) == 0 {
		goto eu
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		jj = J
		goto aU
	}
eu:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto aV
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto aV
	}
	cT = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
ev:
	bv = base.I64_extend_i32_u(cT) | -2212217395085312
	goto aH
d6:
	fR = 9221120237041090560
	goto d7
aV:
	kL = 0
	cR = Fn3674(m, kL, 4)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = cR + kM
	fS = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(J, float64(0))
	if uint64(fS) < 4294967296 {
		goto ew
	}
	cS = 2
ex:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cS
	cT = cR
	goto ev
ew:
	cS = 1
	goto ex
aW:
	bw = fT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jk)) | -2251799813685248
	goto aJ
aI:
	uj = *(*float64)(unsafe.Add(a, uint32(al)))
	jk = uj
	goto aW
d8:
	K = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.F64_ge(K, float64(0)) == 0 {
		goto ey
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		jk = K
		goto aW
	}
ey:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto aX
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto aX
	}
	cW = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
ez:
	bw = base.I64_extend_i32_u(cW) | -2212217395085312
	goto aJ
d9:
	fW = 9221120237041090560
	goto ea
aX:
	kN = 0
	cU = Fn3674(m, kN, 4)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = cU + kO
	fX = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(K, float64(0))
	if uint64(fX) < 4294967296 {
		goto eA
	}
	cV = 2
eB:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = cV
	cW = cU
	goto ez
eA:
	cV = 1
	goto eB
aY:
	bx = fY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jl)) | -2251799813685248
	goto aL
aK:
	uk = *(*float64)(unsafe.Add(a, uint32(am)))
	jl = uk
	goto aY
eb:
	L = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_ge(L, float64(0)) == 0 {
		goto eC
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		jl = L
		goto aY
	}
eC:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto aZ
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto aZ
	}
	cZ = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
eD:
	bx = base.I64_extend_i32_u(cZ) | -2212217395085312
	goto aL
ec:
	f1 = 9221120237041090560
	goto ed
aZ:
	kP = 0
	cX = Fn3674(m, kP, 4)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = cX + kQ
	f2 = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = f2
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(L, float64(0))
	if uint64(f2) < 4294967296 {
		goto eE
	}
	cY = 2
eF:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cY
	cZ = cX
	goto eD
eE:
	cY = 1
	goto eF
a0:
	by = f4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jm)) | -2251799813685248
	goto al
ak:
	um = *(*float64)(unsafe.Add(a, uint32(an)))
	jm = um
	goto a0
dy:
	N = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_ge(N, float64(0)) == 0 {
		goto eG
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		jm = N
		goto a0
	}
eG:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto a1
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto a1
	}
	c2 = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
eH:
	by = base.I64_extend_i32_u(c2) | -2212217395085312
	goto al
dz:
	f7 = 9221120237041090560
	goto dA
a1:
	kU = 0
	c0 = Fn3674(m, kU, 4)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = c0 + kV
	f8 = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(N, float64(0))
	if uint64(f8) < 4294967296 {
		goto eI
	}
	c1 = 2
eJ:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = c1
	c2 = c0
	goto eH
eI:
	c1 = 1
	goto eJ
a2:
	bz = f9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jn)) | -2251799813685248
	goto an
am:
	un = *(*float64)(unsafe.Add(a, uint32(ao)))
	jn = un
	goto a2
dB:
	O = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_ge(O, float64(0)) == 0 {
		goto eK
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		jn = O
		goto a2
	}
eK:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto a3
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto a3
	}
	c5 = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
eL:
	bz = base.I64_extend_i32_u(c5) | -2212217395085312
	goto an
dC:
	gc = 9221120237041090560
	goto dD
a3:
	kW = 0
	c3 = Fn3674(m, kW, 4)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = c3 + kX
	gd = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(O, float64(0))
	if uint64(gd) < 4294967296 {
		goto eM
	}
	c4 = 2
eN:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = c4
	c5 = c3
	goto eL
eM:
	c4 = 1
	goto eN
a4:
	bA = ge<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jo)) | -2251799813685248
	goto ap
ao:
	uo = *(*float64)(unsafe.Add(a, uint32(ap)))
	jo = uo
	goto a4
dE:
	P = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_ge(P, float64(0)) == 0 {
		goto eO
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		jo = P
		goto a4
	}
eO:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto a5
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto a5
	}
	c8 = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
eP:
	bA = base.I64_extend_i32_u(c8) | -2212217395085312
	goto ap
dF:
	gh = 9221120237041090560
	goto dG
a5:
	kY = 0
	c6 = Fn3674(m, kY, 4)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = c6 + kZ
	gi = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(P, float64(0))
	if uint64(gi) < 4294967296 {
		goto eQ
	}
	c7 = 2
eR:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = c7
	c8 = c6
	goto eP
eQ:
	c7 = 1
	goto eR
a6:
	bB = gj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jp)) | -2251799813685248
	goto ar
aq:
	up = *(*float64)(unsafe.Add(a, uint32(aq)))
	jp = up
	goto a6
dH:
	Q = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_ge(Q, float64(0)) == 0 {
		goto eS
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		jp = Q
		goto a6
	}
eS:
	if base.F64_ge(Q, float64(2.251799813685248e+15)) == 0 {
		goto a7
	}
	if base.F64_lt(Q, float64(2.251804108652544e+15)) == 0 {
		goto a7
	}
	db = base.I32_trunc_sat_f64_u(base.F64_add(Q, float64(-2.251799813685248e+15)))
eT:
	bB = base.I64_extend_i32_u(db) | -2212217395085312
	goto ar
dI:
	gm = 9221120237041090560
	goto dJ
a7:
	k0 = 0
	c9 = Fn3674(m, k0, 4)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = c9 + k1
	gn = base.I64_trunc_sat_f64_u(base.F64_abs(Q))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(Q, float64(0))
	if uint64(gn) < 4294967296 {
		goto eU
	}
	da = 2
eV:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = da
	db = c9
	goto eT
eU:
	da = 1
	goto eV
a8:
	bC = gp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jq)) | -2251799813685248
	goto at
as:
	uq = *(*float64)(unsafe.Add(a, uint32(ar)))
	jq = uq
	goto a8
dK:
	R = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.F64_ge(R, float64(0)) == 0 {
		goto eW
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		jq = R
		goto a8
	}
eW:
	if base.F64_ge(R, float64(2.251799813685248e+15)) == 0 {
		goto a9
	}
	if base.F64_lt(R, float64(2.251804108652544e+15)) == 0 {
		goto a9
	}
	de = base.I32_trunc_sat_f64_u(base.F64_add(R, float64(-2.251799813685248e+15)))
eX:
	bC = base.I64_extend_i32_u(de) | -2212217395085312
	goto at
dL:
	gs = 9221120237041090560
	goto dM
a9:
	k2 = 0
	dc = Fn3674(m, k2, 4)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = dc + k3
	gt = base.I64_trunc_sat_f64_u(base.F64_abs(R))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(R, float64(0))
	if uint64(gt) < 4294967296 {
		goto eY
	}
	dd = 2
eZ:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = dd
	de = dc
	goto eX
eY:
	dd = 1
	goto eZ
ba:
	bD = gu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(jr)) | -2251799813685248
	goto av
au:
	ur = *(*float64)(unsafe.Add(a, uint32(as)))
	jr = ur
	goto ba
dN:
	S = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_ge(S, float64(0)) == 0 {
		goto e0
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		jr = S
		goto ba
	}
e0:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto bb
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto bb
	}
	dh = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
e1:
	bD = base.I64_extend_i32_u(dh) | -2212217395085312
	goto av
dO:
	gx = 9221120237041090560
	goto dP
bb:
	k4 = 0
	df = Fn3674(m, k4, 4)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = df + k5
	gy = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(S, float64(0))
	if uint64(gy) < 4294967296 {
		goto e2
	}
	dg = 2
e3:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dg
	dh = df
	goto e1
e2:
	dg = 1
	goto e3
bc:
	bE = gz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(js)) | -2251799813685248
	goto ax
aw:
	us = *(*float64)(unsafe.Add(a, uint32(at)))
	js = us
	goto bc
dQ:
	T = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_ge(T, float64(0)) == 0 {
		goto e4
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		js = T
		goto bc
	}
e4:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto bd
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto bd
	}
	dk = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
e5:
	bE = base.I64_extend_i32_u(dk) | -2212217395085312
	goto ax
dR:
	gC = 9221120237041090560
	goto dS
bd:
	k6 = 0
	di = Fn3674(m, k6, 4)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = di + k7
	gD = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(T, float64(0))
	if uint64(gD) < 4294967296 {
		goto e6
	}
	dj = 2
e7:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dj
	dk = di
	goto e5
e6:
	dj = 1
	goto e7
r:
	bF = l<<43 | base.I64_extend_i32_u(W) | -2251799813685248
	goto af
dj:
	if base.F64_ge(e, float64(0)) == 0 {
		goto e8
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto r
	}
e8:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto be
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto be
	}
	do = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
e9:
	bF = base.I64_extend_i32_u(do) | -2212217395085312
	goto af
dk:
	gK = 9221120237041090560
	goto dl
be:
	lb = 0
	dm = Fn3674(m, lb, 4)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = dm + lc
	gL = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(e, float64(0))
	if uint64(gL) < 4294967296 {
		goto fa
	}
	dn = 2
fb:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = dn
	do = dm
	goto e9
fa:
	dn = 1
	goto fb
s:
	bG = gM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto ag
dm:
	if base.F64_ge(n, float64(0)) == 0 {
		goto fc
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto s
	}
fc:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto bf
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto bf
	}
	dr = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
fd:
	bG = base.I64_extend_i32_u(dr) | -2212217395085312
	goto ag
dn:
	gP = 9221120237041090560
	goto do
bf:
	ld = 0
	dp = Fn3674(m, ld, 4)
	a = m.M
	le = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = dp + le
	gQ = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(n, float64(0))
	if uint64(gQ) < 4294967296 {
		goto fe
	}
	dq = 2
ff:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = dq
	dr = dp
	goto fd
fe:
	dq = 1
	goto ff
t:
	bH = gR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto ah
dp:
	if base.F64_ge(o, float64(0)) == 0 {
		goto fg
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto t
	}
fg:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto bg
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto bg
	}
	du = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
fh:
	bH = base.I64_extend_i32_u(du) | -2212217395085312
	goto ah
dq:
	gU = 9221120237041090560
	goto dr
bg:
	lf = 0
	ds = Fn3674(m, lf, 4)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = ds + lg
	gV = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(o, float64(0))
	if uint64(gV) < 4294967296 {
		goto fi
	}
	dt = 2
fj:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dt
	du = ds
	goto fh
fi:
	dt = 1
	goto fj
dt:
	if base.F64_ge(i, float64(0)) == 0 {
		goto fk
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto du
	}
fk:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto bh
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto bh
	}
	dx = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
fl:
	bI = base.I64_extend_i32_u(dx) | -2212217395085312
	goto ai
ds:
	gW = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(gW) {
		goto fm
	}
	gX = gW
fn:
	bI = gX
	goto ai
fm:
	gX = 9221120237041090560
	goto fn
bh:
	lh = 0
	dv = Fn3674(m, lh, 4)
	a = m.M
	li = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = dv + li
	gY = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.F64_lt(i, float64(0))
	if uint64(gY) < 4294967296 {
		goto fo
	}
	dw = 2
fp:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dw
	dx = dv
	goto fl
fo:
	dw = 1
	goto fp
u:
	bJ = gZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto aj
dv:
	if base.F64_ge(p, float64(0)) == 0 {
		goto fq
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto u
	}
fq:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto bi
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto bi
	}
	dA = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
fr:
	bJ = base.I64_extend_i32_u(dA) | -2212217395085312
	goto aj
dw:
	g2 = 9221120237041090560
	goto dx
bi:
	lj = 0
	dy = Fn3674(m, lj, 4)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = dy + lk
	g3 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(p, float64(0))
	if uint64(g3) < 4294967296 {
		goto fs
	}
	dz = 2
ft:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dz
	dA = dy
	goto fr
fs:
	dz = 1
	goto ft
cS:
	lr = Fn3696(m, dD, dC)
	a = m.M
	g = lr
	goto cT
q:
	aD = g4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto ab
cU:
	if base.F64_ge(q, float64(0)) == 0 {
		goto fu
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto q
	}
fu:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto bj
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto bj
	}
	dI = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
fv:
	aD = base.I64_extend_i32_u(dI) | -2212217395085312
	goto ab
cV:
	g7 = 9221120237041090560
	goto cW
bj:
	ls = 0
	dG = Fn3674(m, ls, 4)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = dG + lt
	g8 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = g8
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(q, float64(0))
	if uint64(g8) < 4294967296 {
		goto fw
	}
	dH = 2
fx:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dH
	dI = dG
	goto fv
fw:
	dH = 1
	goto fx
cX:
	g9 = -2243003720663040
	goto cY
i:
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = ri
	goto ch
N:
	rY = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = rY
	rZ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rZ
	Fn3806(m, b+6384, b+672, 92344, 1330064)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	Fn3806(m, b+3936, b+656, 140752, 1330136)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = f
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = hr
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	uD = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = uD
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hq
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = hs
	r2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r2
	Fn2469(m, b+3984, b+640, b+624, b+608, b+592)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto cp
cj:
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = rM
	Fn3806(m, b+3808, b+1072, 86128, 1686032)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = rN
	rO = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = rO
	Fn3806(m, b+3792, b+1056, 92344, 1686104)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	uC = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	rP = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hp
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = uC
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hp
	Fn3633(m, b+3888, b+1040, b+1024, b+1008, b+992, b+976)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto co
O:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hm
	Fn3806(m, b+6384, b+928, 86128, 1329848)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = rz
	uA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = uA
	rA = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = rA
	rB = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = rB
	Fn3806(m, b+3824, b+912, 92344, 1329920)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	uB = *(*float64)(unsafe.Add(a, uint32(d)+3016))
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3024)))
	rC = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ho
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = uB
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = rK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ho
	Fn3633(m, b+3872, b+896, b+880, b+864, b+848, b+832)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto cn
ck:
	if hl == 0 {
		goto P
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ry
	lI = Fn3680(m, b+944)
	a = m.M
	if lI == 0 {
		goto P
	}
	goto O
cl:
	l7 = Fn3696(m, dM, dL)
	a = m.M
	X = l7
	goto cm
bk:
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = tR
	Fn2464(m, b+6384, b+112, b+96, b+80)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	goto b
bl:
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = tL
	goto bk
v:
	tm = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tm
	tn = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = tn
	Fn3806(m, b+4080, b+256, 84560, 1331288)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = f
	to = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = tt
	tu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	uG = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = tu
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	eH = 72
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eG<<1)+uint32(_consts[42]))))
	bl = eG * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[43])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	if uint32(m0) <= uint32(ay) {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[43]))) = ay + eI
	m1 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*uint8)(unsafe.Add(a, uint32(m1+int32(uint32(ay)>>4)))) = uint8(eH)
	k = ay
fz:
	Y = ac + k
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k + 16
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = eJ
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tw
	Fn3768(m, k, eJ, b+240)
	a = m.M
	tx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ty
	Fn3768(m, k, 1, b+224)
	a = m.M
	tz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = tA
	Fn3768(m, k, 2, b+208)
	a = m.M
	tB = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tC
	Fn3768(m, k, 3, b+192)
	a = m.M
	eK = 5
	*(*int32)(unsafe.Add(a, uint32(Y))) = eK
	*(*int64)(unsafe.Add(a, uint32(Y)+48)) = -2251799813685248
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = tE
	Fn3768(m, k, eK, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3176)) = base.F64_convert_i32_u(k)
	iS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iS
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = tJ
	Fn1776(m, b+4096, b+160, b+144, b+128)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto bl
l:
	b5 = l<<43 | base.I64_extend_i32_u(W) | -2251799813685248
	goto U
cB:
	if base.F64_ge(e, float64(0)) == 0 {
		goto fA
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto l
	}
fA:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto bm
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto bm
	}
	et = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
fB:
	b5 = base.I64_extend_i32_u(et) | -2212217395085312
	goto U
T:
	sB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sE
	Fn3806(m, b+4208, b+496, 145608, 1330928)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = sG
	sH = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sH
	sI = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sI
	Fn3806(m, b+4144, b+480, 84560, 1331000)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sK
	Fn3806(m, b+4128, b+464, 135360, 1331072)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if mi != 6 {
		goto fC
	}
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sM
	Fn1927(m, b+3264, b+368)
	a = m.M
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(hA+-1) {
		goto fD
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	jw = float64(0)
	if base.F64_gt(jv, jw)|base.F64_lt(jv, jw) == 1 {
		goto bn
	}
	goto v
fC:
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s5
	Fn3806(m, b+3808, b+448, 86128, 1686320)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	s6 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s6
	s7 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s7
	Fn3806(m, b+3792, b+432, 84560, 1686392)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	h4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = h4
	s8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = s9
	w = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	h5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	y = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	h7 = h6 + -1
	if 3 < uint64(h7) {
		goto w
	}
	switch base.I32_wrap_i64(h7) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto fE
	}
	h8 = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(h8) {
		goto fF
	}
	h9 = h8
fG:
	bZ = h9
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bZ
	ib = l + -1
	if 3 < uint64(ib) {
		goto x
	}
	switch base.I32_wrap_i64(ib) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto fH
	}
	ic = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ic) {
		goto fI
	}
	id = ic
fJ:
	b0 = id
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b0
	z = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	ih = ig + -1
	if 3 < uint64(ih) {
		goto y
	}
	switch base.I32_wrap_i64(ih) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto fK
	}
	ii = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(ii) {
		goto fL
	}
	ij = ii
fM:
	b1 = ij
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = b1
	il = h5 + -1
	if 3 < uint64(il) {
		goto z
	}
	switch base.I32_wrap_i64(il) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto fN
	}
	im = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(im) {
		goto fO
	}
	in = im
fP:
	b2 = in
br:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b2
	switch d8 + -1 {
	case 0:
		goto fQ
	default:
	case 3:
		goto fR
	}
fS:
	b3 = base.I64_extend_i32_u(d8)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b3
	A = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	it = is + -1
	if 3 < uint64(it) {
		goto A
	}
	switch base.I32_wrap_i64(it) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto fT
	}
	iu = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(iu) {
		goto fU
	}
	iv = iu
fV:
	b4 = iv
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = b4
	ta = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tf
	Fn2513(m, b+4112, b+416, b+400, b+384, 7, b+3104)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	goto bk
bn:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hB
	Fn3806(m, b+4064, b+336, 86128, 1331144)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	sP = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = sQ
	sR = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sR
	sS = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sS
	Fn3806(m, b+4032, b+320, 84560, 1331216)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = sT
	bS = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bS
	sU = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = sX
	hD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = hD
	r = *(*float64)(unsafe.Add(a, uint32(d)+3112))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3120)))
	s = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	hE = bS + -1
	if 3 < uint64(hE) {
		goto B
	}
	switch base.I32_wrap_i64(hE) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto fW
	}
	hF = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(hF) {
		goto fX
	}
	hG = hF
fY:
	bT = hG
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bT
	hI = l + -1
	if 3 < uint64(hI) {
		goto C
	}
	switch base.I32_wrap_i64(hI) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto fZ
	}
	hJ = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(hJ) {
		goto f0
	}
	hK = hJ
f1:
	bU = hK
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bU
	t = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	hN = hM + -1
	if 3 < uint64(hN) {
		goto D
	}
	switch base.I32_wrap_i64(hN) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto f2
	}
	hO = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(hO) {
		goto f3
	}
	hP = hO
f4:
	bV = hP
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bV
	u = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	hS = hR + -1
	if 3 < uint64(hS) {
		goto E
	}
	switch base.I32_wrap_i64(hS) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto f5
	}
	hT = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(hT) {
		goto f6
	}
	hU = hT
f7:
	bW = hU
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bW
	switch dP + -1 {
	case 0:
		goto f8
	default:
	case 3:
		goto f9
	}
ga:
	bX = base.I64_extend_i32_u(dP)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
by:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bX
	v = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	h0 = hZ + -1
	if 3 < uint64(h0) {
		goto F
	}
	switch base.I32_wrap_i64(h0) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto gb
	}
	h1 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(h1) {
		goto gc
	}
	h2 = h1
gd:
	bY = h2
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bY
	sY = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s3
	Fn2513(m, b+4096, b+304, b+288, b+272, 7, b+3192)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto bl
fD:
	if hA == 0 {
		goto v
	}
	sN = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sO
	mj = Fn3680(m, b+352)
	a = m.M
	if mj == 0 {
		goto v
	}
	goto bn
B:
	bT = bS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto bu
fW:
	if base.F64_ge(s, float64(0)) == 0 {
		goto ge
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto B
	}
ge:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto bA
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto bA
	}
	dS = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
gf:
	bT = base.I64_extend_i32_u(dS) | -2212217395085312
	goto bu
fX:
	hG = 9221120237041090560
	goto fY
bA:
	mm = 0
	dQ = Fn3674(m, mm, 4)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = dQ + mn
	hH = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = hH
	*(*int32)(unsafe.Add(a, uint32(a4))) = base.F64_lt(s, float64(0))
	if uint64(hH) < 4294967296 {
		goto gg
	}
	dR = 2
gh:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dR
	dS = dQ
	goto gf
gg:
	dR = 1
	goto gh
C:
	bU = l<<43 | base.I64_extend_i32_u(W) | -2251799813685248
	goto bv
fZ:
	if base.F64_ge(e, float64(0)) == 0 {
		goto gi
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto C
	}
gi:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto bB
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto bB
	}
	dV = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
gj:
	bU = base.I64_extend_i32_u(dV) | -2212217395085312
	goto bv
f0:
	hK = 9221120237041090560
	goto f1
bB:
	mo = 0
	dT = Fn3674(m, mo, 4)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = dT + mp
	hL = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(a5))) = base.F64_lt(e, float64(0))
	if uint64(hL) < 4294967296 {
		goto gk
	}
	dU = 2
gl:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dU
	dV = dT
	goto gj
gk:
	dU = 1
	goto gl
D:
	bV = hM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto bw
f2:
	if base.F64_ge(t, float64(0)) == 0 {
		goto gm
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto D
	}
gm:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto bC
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto bC
	}
	dY = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
gn:
	bV = base.I64_extend_i32_u(dY) | -2212217395085312
	goto bw
f3:
	hP = 9221120237041090560
	goto f4
bC:
	mq = 0
	dW = Fn3674(m, mq, 4)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = dW + mr
	hQ = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = hQ
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.F64_lt(t, float64(0))
	if uint64(hQ) < 4294967296 {
		goto gp
	}
	dX = 2
gq:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dX
	dY = dW
	goto gn
gp:
	dX = 1
	goto gq
E:
	bW = hR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto bx
f5:
	if base.F64_ge(u, float64(0)) == 0 {
		goto gr
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto E
	}
gr:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto bD
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto bD
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
gs:
	bW = base.I64_extend_i32_u(d1) | -2212217395085312
	goto bx
f6:
	hU = 9221120237041090560
	goto f7
bD:
	ms = 0
	dZ = Fn3674(m, ms, 4)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = dZ + mt
	hV = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = hV
	*(*int32)(unsafe.Add(a, uint32(a7))) = base.F64_lt(u, float64(0))
	if uint64(hV) < 4294967296 {
		goto gt
	}
	d0 = 2
gu:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d0
	d1 = dZ
	goto gs
gt:
	d0 = 1
	goto gu
f9:
	if base.F64_ge(r, float64(0)) == 0 {
		goto gv
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto ga
	}
gv:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto bE
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto bE
	}
	d4 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
gw:
	bX = base.I64_extend_i32_u(d4) | -2212217395085312
	goto by
f8:
	hW = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(hW) {
		goto gx
	}
	hX = hW
gy:
	bX = hX
	goto by
gx:
	hX = 9221120237041090560
	goto gy
bE:
	mu = 0
	d2 = Fn3674(m, mu, 4)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = d2 + mv
	hY = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(a8))) = base.F64_lt(r, float64(0))
	if uint64(hY) < 4294967296 {
		goto gz
	}
	d3 = 2
gA:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = d3
	d4 = d2
	goto gw
gz:
	d3 = 1
	goto gA
F:
	bY = hZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto bz
gb:
	if base.F64_ge(v, float64(0)) == 0 {
		goto gB
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto F
	}
gB:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto bF
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto bF
	}
	d7 = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
gC:
	bY = base.I64_extend_i32_u(d7) | -2212217395085312
	goto bz
gc:
	h2 = 9221120237041090560
	goto gd
bF:
	mw = 0
	d5 = Fn3674(m, mw, 4)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = d5 + mx
	h3 = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = h3
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(v, float64(0))
	if uint64(h3) < 4294967296 {
		goto gD
	}
	d6 = 2
gE:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = d6
	d7 = d5
	goto gC
gD:
	d6 = 1
	goto gE
w:
	bZ = h6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto bo
fE:
	if base.F64_ge(y, float64(0)) == 0 {
		goto gF
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto w
	}
gF:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	eb = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
gG:
	bZ = base.I64_extend_i32_u(eb) | -2212217395085312
	goto bo
fF:
	h9 = 9221120237041090560
	goto fG
bG:
	mB = 0
	d9 = Fn3674(m, mB, 4)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = d9 + mC
	ia = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(y, float64(0))
	if uint64(ia) < 4294967296 {
		goto gH
	}
	ea = 2
gI:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ea
	eb = d9
	goto gG
gH:
	ea = 1
	goto gI
x:
	b0 = l<<43 | base.I64_extend_i32_u(W) | -2251799813685248
	goto bp
fH:
	if base.F64_ge(e, float64(0)) == 0 {
		goto gJ
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto x
	}
gJ:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto bH
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto bH
	}
	ee = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
gK:
	b0 = base.I64_extend_i32_u(ee) | -2212217395085312
	goto bp
fI:
	id = 9221120237041090560
	goto fJ
bH:
	mD = 0
	ec = Fn3674(m, mD, 4)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = ec + mE
	ie = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = ie
	*(*int32)(unsafe.Add(a, uint32(bb))) = base.F64_lt(e, float64(0))
	if uint64(ie) < 4294967296 {
		goto gL
	}
	ed = 2
gM:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ed
	ee = ec
	goto gK
gL:
	ed = 1
	goto gM
y:
	b1 = ig<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto bq
fK:
	if base.F64_ge(z, float64(0)) == 0 {
		goto gN
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto y
	}
gN:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	eh = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
gO:
	b1 = base.I64_extend_i32_u(eh) | -2212217395085312
	goto bq
fL:
	ij = 9221120237041090560
	goto fM
bI:
	mF = 0
	ef = Fn3674(m, mF, 4)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = ef + mG
	ik = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = ik
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(z, float64(0))
	if uint64(ik) < 4294967296 {
		goto gP
	}
	eg = 2
gQ:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = eg
	eh = ef
	goto gO
gP:
	eg = 1
	goto gQ
z:
	b2 = h5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto br
fN:
	if base.F64_ge(x, float64(0)) == 0 {
		goto gR
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto z
	}
gR:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto bJ
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto bJ
	}
	ek = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
gS:
	b2 = base.I64_extend_i32_u(ek) | -2212217395085312
	goto br
fO:
	in = 9221120237041090560
	goto fP
bJ:
	mH = 0
	ei = Fn3674(m, mH, 4)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = ei + mI
	io = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = io
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(x, float64(0))
	if uint64(io) < 4294967296 {
		goto gT
	}
	ej = 2
gU:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ej
	ek = ei
	goto gS
gT:
	ej = 1
	goto gU
fR:
	if base.F64_ge(w, float64(0)) == 0 {
		goto gV
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto fS
	}
gV:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto bK
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto bK
	}
	en = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
gW:
	b3 = base.I64_extend_i32_u(en) | -2212217395085312
	goto bs
fQ:
	ip = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(ip) {
		goto gX
	}
	iq = ip
gY:
	b3 = iq
	goto bs
gX:
	iq = 9221120237041090560
	goto gY
bK:
	mJ = 0
	el = Fn3674(m, mJ, 4)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, _consts[2]))
	be = el + mK
	ir = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = ir
	*(*int32)(unsafe.Add(a, uint32(be))) = base.F64_lt(w, float64(0))
	if uint64(ir) < 4294967296 {
		goto gZ
	}
	em = 2
g0:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = em
	en = el
	goto gW
gZ:
	em = 1
	goto g0
A:
	b4 = is<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto bt
fT:
	if base.F64_ge(A, float64(0)) == 0 {
		goto g1
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto A
	}
g1:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto bL
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto bL
	}
	eq = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
g2:
	b4 = base.I64_extend_i32_u(eq) | -2212217395085312
	goto bt
fU:
	iv = 9221120237041090560
	goto fV
bL:
	mL = 0
	eo = Fn3674(m, mL, 4)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = eo + mM
	iw = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(A, float64(0))
	if uint64(iw) < 4294967296 {
		goto g3
	}
	ep = 2
g4:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ep
	eq = eo
	goto g2
g3:
	ep = 1
	goto g4
cC:
	iy = 9221120237041090560
	goto cD
bm:
	mO = 0
	er = Fn3674(m, mO, 4)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, _consts[2]))
	bg = er + mP
	iz = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = iz
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(e, float64(0))
	if uint64(iz) < 4294967296 {
		goto g5
	}
	es = 2
g6:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = es
	et = er
	goto fB
g5:
	es = 1
	goto g6
m:
	b6 = iA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto V
cE:
	if base.F64_ge(B, float64(0)) == 0 {
		goto g7
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto m
	}
g7:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	ew = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
g8:
	b6 = base.I64_extend_i32_u(ew) | -2212217395085312
	goto V
cF:
	iD = 9221120237041090560
	goto cG
bM:
	mQ = 0
	eu = Fn3674(m, mQ, 4)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, _consts[2]))
	bh = eu + mR
	iE = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(bh))) = base.F64_lt(B, float64(0))
	if uint64(iE) < 4294967296 {
		goto g9
	}
	ev = 2
ha:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ev
	ew = eu
	goto g8
g9:
	ev = 1
	goto ha
n:
	b7 = iF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto W
cH:
	if base.F64_ge(C, float64(0)) == 0 {
		goto hb
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto n
	}
hb:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto bN
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto bN
	}
	ez = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
hc:
	b7 = base.I64_extend_i32_u(ez) | -2212217395085312
	goto W
cI:
	iI = 9221120237041090560
	goto cJ
bN:
	mS = 0
	ex = Fn3674(m, mS, 4)
	a = m.M
	mT = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = ex + mT
	iJ = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(C, float64(0))
	if uint64(iJ) < 4294967296 {
		goto hd
	}
	ey = 2
he:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ey
	ez = ex
	goto hc
hd:
	ey = 1
	goto he
cL:
	if base.F64_ge(j, float64(0)) == 0 {
		goto hf
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto cM
	}
hf:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	eC = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
hg:
	b8 = base.I64_extend_i32_u(eC) | -2212217395085312
	goto X
cK:
	iK = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(iK) {
		goto hh
	}
	iL = iK
hi:
	b8 = iL
	goto X
hh:
	iL = 9221120237041090560
	goto hi
bO:
	mU = 0
	eA = Fn3674(m, mU, 4)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = eA + mV
	iM = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = iM
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(j, float64(0))
	if uint64(iM) < 4294967296 {
		goto hj
	}
	eB = 2
hk:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = eB
	eC = eA
	goto hg
hj:
	eB = 1
	goto hk
o:
	b9 = iN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto Y
cN:
	if base.F64_ge(D, float64(0)) == 0 {
		goto hl
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto o
	}
hl:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto bP
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto bP
	}
	eF = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
hm:
	b9 = base.I64_extend_i32_u(eF) | -2212217395085312
	goto Y
cO:
	iQ = 9221120237041090560
	goto cP
bP:
	mW = 0
	eD = Fn3674(m, mW, 4)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = eD + mX
	iR = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = iR
	*(*int32)(unsafe.Add(a, uint32(bk))) = base.F64_lt(D, float64(0))
	if uint64(iR) < 4294967296 {
		goto hn
	}
	eE = 2
ho:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = eE
	eF = eD
	goto hm
hn:
	eE = 1
	goto ho
fy:
	m2 = Fn3696(m, eI, eH)
	a = m.M
	k = m2
	goto fz
}
func Fn2433(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 34165660
	b = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = l0
	return l0
}
