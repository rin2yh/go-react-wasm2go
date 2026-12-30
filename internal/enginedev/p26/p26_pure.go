package p26

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p25"
	"math"
	"unsafe"
)

func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, eY, b, aF, bx, C, x, L, N, O, Y, Z, aa, by, eZ, e0 int32
	var bz, bA, aG, ab, e1, e2, e3, e4, o, e5, bB, e6, bC, e7, n, l int32
	var bD, I, q, bE, s, t, e8, aH, u, bF, e9, aI, v, bG, fa, fb int32
	var fc, fd, fe, F, bH, ac, bI, ff, bJ, A, bK, ad, bL, fg, bM, y int32
	var bN, aJ, fh, fi, fj, fk, fl, bO, bP, fm, bQ, bR, fn, fo, fp, fq int32
	var bS, bT, fr, aK, D, fs, bU, ft, fu, fv, fw, P, fx, bV, fy, bW int32
	var j, k, g, e, f, c, d, h, aL, bX, fz, bY, bZ, fA, fB, b0 int32
	var aM, aN, Q, b1, fC, fD, b2, fE, b3, fF, b4, b5, aO, ae, af, ag int32
	var fG, b6, b7, ah, fH, b8, b9, E, ai, aj, ca, fI, cb, R, aP, cc int32
	var ak, cd, fJ, fK, aQ, ce, al, cf, fL, fM, B, cg, am, ch, fN, ci int32
	var S, cj, ck, fO, an, cl, fP, cm, cn, fQ, fR, co, fS, ao, cp, fT int32
	var fU, fV, aR, ap, cq, aq, cr, fW, fX, aS, ar, aT, aU, cs, fY, fZ int32
	var f0, ct, cu, f1, f2, f3, f4, f5, f6, f7, cv, cw, f8, f9, cx, ga int32
	var gb, gc, as, cy, aV, cz, gd, aW, cA, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, aX, at, aY, aZ, cB, gp, gq, gr, a0, cC, gs, gt, au int32
	var cD, gu, gv, cE, gw, a1, av, cF, a2, cG, gx, a3, cH, gy, a4, aw int32
	var a5, a6, cI, gz, cJ, cK, gA, T, ax, cL, gB, gC, a7, ay, cM, a8 int32
	var cN, gD, gE, gF, gG, gH, cO, gI, cP, gJ, gK, gL, gM, U, az, cQ int32
	var a9, cR, gN, ba, cS, gO, gP, cT, gQ, bb, gR, gS, aA, cU, bc, gT int32
	var bd, gU, gV, gW, be, gX, gY, J, cV, gZ, g0, cW, g1, g2, g3, cX int32
	var g4, g5, cY, cZ, c0, K, g6, g7, g8, c1, g9, ha, hb, hc, c2, c3 int32
	var bf, c4, c5, hd, bg, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, c6 int32
	var c7, c8 int32
	var V, ho, r, c9, hp, G, da, bh, db, hq, H, dc, bi, dd, bj, de float64
	var bk, df, bl, dg, dh, di, dj, dk, aB, dl, dm, dn, hr, do, hs, dp float64
	var ht, hu, dq, i, dr, bm, bn, ds, hv, dt, du, bo, dv, bp, dw, bq float64
	var dx, br, dy, dz, bs, dA, dB, hw, hx, hy, hz, hA, dC, hB, dD, hC float64
	var dE, dF, dG, hD, hE, hF, hG, hH, hI, dH, dI, hJ, hK, hL, dJ, dK float64
	var dL, hM, hN, hO, hP, dM, hQ, dN, hR, dO, dP, dQ, hS, dR, hT, hU float64
	var hV, hW, dS, dT, bt, bu, hX, hY, hZ, h0, h1, h2, h3 float64
	var p, dU, h4, h5, h6, h7, dV, h8, h9, ia, ib, dW, ic, id, ie, ig int64
	var ih, ii, ij, ik, bv, il, im, in, io, ip, iq, ir, is, it, W, dX int64
	var iu, iv, iw, ix, dY, iy, iz, iA, iB, iC, iD, iE, iF, iG, X, dZ int64
	var d0, iH, iI, iJ, iK, iL, iM, d1, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, d2, d3, d4, bw, i1, i2, i3, i4, d5, i5 int64
	var i6, i7, i8, d6, i9, ja, jb, jc, d7, jd, je, jf, jg, d8, jh, ji int64
	var jj, d9, jk, jl, jm, ea, jn, jo, jp, eb, jq, jr, js, ec, jt, ju int64
	var jv, ed, ee, jw, jx, ef, jy, jz, jA, jB, eg, jC, eh, ei, ej, jD int64
	var ek, el, jE, jF, em, en, jG, jH, jI, jJ, eo, ep, eq, er, es, jK int64
	var jL, jM, et, jN, jO, jP, eu, jQ, jR, jS, jT, ev, ew, jU, jV, jW int64
	var jX, jY, jZ, j0, w, ex, ey, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var ka, kb, ez, kc, kd, ke, kf, aC, eA, eB, eC, kg, kh, aD, eD, eE int64
	var eF, ki, kj, kk, kl, eG, eH, eI, km, kn, ko, kp, kq, kr, ks, eJ int64
	var kt, ku, kv, kw, kx, ky, kz, eK, kA, kB, eL, kC, kD, eM, kE, kF int64
	var eN, kG, kH, kI, kJ, kK, kL, kM, kN, eO, eP, eQ, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, eR, eS, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, eT, eU, k7, aE, eV, k8, k9, la, lb, lc, eW, ld, le, lf, lg int64
	var lh, eX, li, lj int64
	_, _, _, _, _ = fz, fB, fC, gh, gV
	z = 0
	eY = m.G0
	b = eY - 9312
	m.G0 = b
	aF = 33030144
	bx = -1
	C = z
	x = z
	L = z
	N = z
	O = z
	V = float64(0)
	Y = z
	Z = z
	aa = z
	by = z
P:
	if bx == 1 {
		goto Q
	}
	if uint32(aF) <= uint32(b+2880) {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eZ-(b+2880)) < 131073 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aa
	Fn1427(m, b+2880)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
t:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aa
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[11]))))
	aG = bz * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[13])))
	if uint32(e1) <= uint32(ab) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12]))) = ab + bA
	e2 = *(*int32)(unsafe.Add(a, _consts[14]))
	e3 = 37
	*(*uint8)(unsafe.Add(a, uint32(e2+int32(uint32(ab)>>4)))) = uint8(e3)
	o = ab
S:
	e5 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e5+o))) = l1
	bB = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[15]))
	bC = e6 + o + bB
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bC)+16)) = uint8(bB)
	e7 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e7+o)+4)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	l = n + o
	ho = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = ho
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dU)
	if uint32(base.I32_wrap_i64(dU)) < 3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	Fn3723(m, o)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	I = n + bD
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 37
	r = *(*float64)(unsafe.Add(a, uint32(I)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = base.F64_convert_i32_u(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = base.I64_extend_i32_u(q)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4080)))
	c9 = *(*float64)(unsafe.Add(a, uint32(I)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(bE) & 255
	s = b + 2840
	t = b + 2872
	if q == 1 {
		G = r
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = h5
	Fn1523(m, b+2624, b+1816)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	hp = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	G = hp
U:
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	u = C
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
W:
	if bE&255 == 1 {
		H = c9
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h7
	Fn1523(m, b+2608, b+1800)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	hq = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	H = hq
X:
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	v = x
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
Z:
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+4064)) = uint8(fa)
	*(*float64)(unsafe.Add(a, uint32(I)+4056)) = base.F64_convert_i32_s(bG | bF)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	Fn254(m, b+2816, fb)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	fd = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	Fn255(m, b+2800, fd)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	bH = n + F
	bj = *(*float64)(unsafe.Add(a, uint32(bH)+uint32(_consts[16])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.I64_extend_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bj
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	if ac != 1 {
		goto aa
	}
	if dV != 1 {
		y = F
		goto d
	}
	if base.F64_eq(bj, de) != 0 {
		A = F
		goto g
	}
	y = F
d:
	bN = n + y
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+1120)))
	bl = *(*float64)(unsafe.Add(a, uint32(bN)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.I64_extend_i32_u(aJ) & 255
	if 1 < uint32((aJ+-1)&255) {
		goto ab
	}
	dg = float64(0)
	if base.F64_gt(bl, dg)|base.F64_lt(bl, dg) == 1 {
		goto u
	}
h:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = n + bS
	fr = 7
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[22]))) = uint8(fr)
	X = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[23]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	Fn3723(m, bS)
	a = m.M
	dZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dZ
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	do = base.F64_convert_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = do
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = X
	D = n + aK
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))))
	hs = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d0
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = X
	Fn2475(m, b+2768, b+1496, b+1480)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	dp = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = base.I64_extend_i32_u(bU) & 255
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if iI != 1 {
		goto v
	}
	if bU&255 != 1 {
		goto v
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[28]))) = uint8(ft)
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[29]))) = base.F64_add(dp, ht)
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iQ
	Fn226(m, b+2448, fv, b+1432, b+1416)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
x:
	bW = 0
	j = u
	k = v
	g = s
	e = t
	f = q
	i = r
	c = l
	d = n
	h = o
ac:
	aL = bW
	bX = by
y:
	switch aL {
	case 0:
		goto ad
	default:
	}
	if bX != 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	dr = base.F64_convert_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = dr
	ae = d + aO
	bm = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[31]))))
	bn = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = base.I64_extend_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.I64_extend_i32_u(af) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bm
	if ag != 1 {
		goto af
	}
	if af&255 != 1 {
		goto i
	}
	if base.F64_eq(bn, bm) != 0 {
		goto b
	}
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6
	ds = base.F64_convert_i32_u(b6)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = ds
	ah = d + b7
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[38]))))
	if fH != 7 {
		goto ah
	}
	hv = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(hv) == 0 {
		goto b
	}
ah:
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[38]))))
	dt = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = dt
	*(*float64)(unsafe.Add(a, uint32(l3))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = d2
	d3 = 37
	*(*int64)(unsafe.Add(a, uint32(g))) = d3
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(b8)
	b9 = d + b8
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[40]))))
	du = *(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d4
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = d + E
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[33]))))
	bo = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = bo
	dv = base.F64_convert_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bw
	bp = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.I64_extend_i32_u(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bp
	if bw != 1 {
		goto ai
	}
	if aj != 1 {
		R = E
		goto j
	}
	if base.F64_eq(bo, bp) != 0 {
		U = E
		goto k
	}
	R = E
j:
	aP = R
	dw = base.F64_convert_i32_u(R)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	cc = d + aP
	bq = *(*float64)(unsafe.Add(a, uint32(cc)+uint32(_consts[46])))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.I64_extend_i32_u(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bq
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if d5 != 1 {
		goto ak
	}
	if ak != 1 {
		goto l
	}
	if base.F64_eq(dx, bq) != 0 {
		goto e
	}
l:
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = fK
al:
	ce = d + aQ
	br = *(*float64)(unsafe.Add(a, uint32(ce)+uint32(_consts[50])))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = base.I64_extend_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = br
	dy = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if d6 != 1 {
		goto am
	}
	if al != 1 {
		goto m
	}
	if base.F64_eq(dy, br) != 0 {
		goto e
	}
m:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	B = fM
an:
	dz = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	cg = d + B
	bs = *(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[54])))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.I64_extend_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bs
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if d7 != 1 {
		goto ao
	}
	if am != 1 {
		S = B
		goto n
	}
	if base.F64_eq(dA, bs) != 0 {
		T = B
		goto o
	}
	S = B
n:
	cj = S
	dB = base.F64_convert_i32_u(S)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = dB
	ck = d + cj
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d8
	hw = *(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d8
	fO = Fn3804(m, b+968, b+952)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if fO != 0 {
		goto aq
	}
	cl = d + an
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d9
	hx = *(*float64)(unsafe.Add(a, uint32(cl)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jm
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d9
	fP = Fn3804(m, b+936, b+920)
	a = m.M
	if fP != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 37
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(cm)
	cn = d + cm
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[61]))))
	hy = *(*float64)(unsafe.Add(a, uint32(cn)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ea
	fQ = Fn3804(m, b+792, b+776)
	a = m.M
	if fQ != 0 {
		goto as
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	co = d + fR
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eb
	hz = *(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
	fS = Fn3804(m, b+296, b+280)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if fS != 0 {
		goto at
	}
	cp = d + ao
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ec
	hA = *(*float64)(unsafe.Add(a, uint32(cp)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ec
	fT = Fn3804(m, b+200, b+184)
	a = m.M
	if fT == 0 {
		goto au
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn252(m, b+2000, fU)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ed = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ed
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dC
	ap = d + aR
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[67]))) = uint8(cq)
	hB = *(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[69]))) = hB
	if uint32(cq) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, aR)
	a = m.M
c:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = gW + -1
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aF) <= uint32(b+7216) {
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gX-(b+7216)) < 131073 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn1427(m, b+7216)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
z:
	J = d + be
	cV = 7
	*(*uint8)(unsafe.Add(a, uint32(J)+3840)) = uint8(cV)
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(J)+3832)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, be)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(J)+3824)) = uint8(cV)
	*(*int64)(unsafe.Add(a, uint32(J)+3816)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, be)
	a = m.M
	gZ = 2
	*(*uint8)(unsafe.Add(a, uint32(J)+3856)) = uint8(gZ)
	*(*int64)(unsafe.Add(a, uint32(J)+3848)) = aE
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	cW = d + g0
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(cW)+912)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eV
	hX = *(*float64)(unsafe.Add(a, uint32(cW)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = hX
	if eV != aE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3694(m, 42, 85048)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lj = int64(*(*uint8)(unsafe.Add(a, uint32(c7))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lj
	h3 = *(*float64)(unsafe.Add(a, uint32(c8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = h3
	m.G0 = b + 9312
	return
aw:
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = d + hn
	c7 = c6 + 6304
	c8 = c6 + 6296
	goto B
a:
	hc = int32(m.ExcTag)
	li = int64(m.ExcVals[0])
	m.ExcPending = 0
	if hc == 0 {
		goto ax
	}
	m.ExcPending = 1
ay:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(P)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iU
	Fn224(m, b+2432, b+1720, b+1704)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = dq
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iV
	bV = n + P
	*(*float64)(unsafe.Add(a, uint32(bV)+uint32(_consts[71]))) = dq
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[72]))) = uint8(iW)
	fy = *(*int32)(unsafe.Add(a, uint32(b)+2848))
	if uint32(fy) < 3 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	Fn3723(m, P)
	a = m.M
	goto x
Q:
	bW = 1
	j = C
	k = x
	g = L
	e = N
	f = O
	i = V
	c = Y
	d = Z
	h = aa
	goto ac
R:
	e4 = Fn3696(m, bA, 37)
	a = m.M
	o = e4
	goto S
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		aH = 0
		goto az
	}
	da = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), da)), G)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto aA
	}
	db = bh
aB:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
az:
	u = aH
	bF = aH
	goto W
aA:
	db = base.F64_add(bh, da)
	goto aB
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		aI = 0
		goto aC
	}
	dc = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), dc)), H)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto aD
	}
	dd = bi
aE:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dd))
aC:
	v = aI
	bG = aI
	goto Z
aD:
	dd = base.F64_add(bi, dc)
	goto aE
g:
	bK = n + A
	bk = *(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.I64_extend_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bk
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	df = *(*float64)(unsafe.Add(a, uint32(l3)))
	if ad != 1 {
		goto aF
	}
	if dW != 1 {
		y = A
		goto d
	}
	if base.F64_eq(bk, df) != 0 {
		P = A
		goto p
	}
	y = A
	goto d
aa:
	bI = base.I32_wrap_i64(dV)
	if ac&127 != 67 {
		goto aG
	}
	if bI&-129 == 67 {
		goto aH
	}
aG:
	if ac != bI {
		y = F
		goto d
	}
	if base.I32_trunc_sat_f64_u(bj) == base.I32_trunc_sat_f64_u(de) {
		A = F
		goto g
	}
	y = F
	goto d
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ib
	ff = Fn3787(m, b+1784, b+1768)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if ff == 0 {
		y = bJ
		goto d
	}
	A = bJ
	goto g
aF:
	bL = base.I32_wrap_i64(dW)
	if ad&127 != 67 {
		goto aI
	}
	if bL&-129 == 67 {
		goto aJ
	}
aI:
	if ad != bL {
		y = A
		goto d
	}
	if base.I32_trunc_sat_f64_u(bk) != base.I32_trunc_sat_f64_u(df) {
		y = A
		goto d
	}
	P = A
	goto p
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ig
	fg = Fn3787(m, b+1752, b+1736)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if fg != 0 {
		P = bM
		goto p
	}
	y = bM
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ik
	Fn3806(m, b+2592, b+1672, 172368, 1518344)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = dh
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bv
	switch base.I32_wrap_i64(bv) + -11 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = is
	Fn3806(m, b+2544, b+1624, 90144, 1518416)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = dk
	it = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	W = it
	aB = dk
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = aB
	dX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = W
	if W != dX {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 2
	dl = float64(0)
	bO = base.F64_gt(aB, dl)
	if bO != 0 {
		goto aN
	}
	dm = dl
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = dm
	if bO != 0 {
		goto D
	}
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iG
	Fn652(m, b+2496, fp, b+1528, b+1512)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto h
ab:
	if aJ&255 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ii
	fh = Fn3680(m, b+1688)
	a = m.M
	if fh == 0 {
		goto h
	}
	goto u
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	io = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ip
	Fn2205(m, b+2560, b+1656)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = dj
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	W = iq
	aB = dj
	goto C
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	il = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = im
	Fn2129(m, b+2576, b+1640)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = di
	in = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	W = in
	aB = di
	goto C
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = n + bQ
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dY
	hr = *(*float64)(unsafe.Add(a, uint32(bR)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dY
	Fn251(m, b+2528, bQ, b+1576, b+1560)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iC
	Fn2488(m, b+2512, b+1544)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto E
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ix
	bP = Fn3800(m, b+1608, b+1592)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 2
	if bP == -1 {
		goto aP
	}
	dn = float64(0)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = dn
	if bP != -1 {
		goto E
	}
	goto D
aN:
	dm = float64(1)
	goto aO
aP:
	dn = float64(1)
	goto aQ
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iM
	Fn1974(m, b+2464, b+1464, b+1448)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[28]))) = uint8(d1)
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[29]))) = hu
	if uint32(base.I32_wrap_i64(d1)) < 3 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o
	Fn3723(m, aK)
	a = m.M
	goto w
b:
	gP = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = d + gP
	k4 = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+912)))
	*(*int64)(unsafe.Add(a, uint32(e))) = k4
	hW = *(*float64)(unsafe.Add(a, uint32(cT)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k6
	Fn3806(m, b+1904, b+88, 85768, 1665728)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = dS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eT
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.I32_wrap_i64(eT) != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(dS) == 0 {
		goto aS
	}
aR:
	if uint32(aF) <= uint32(b+5168) {
		goto F
	}
	gR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gR-(b+5168)) < 131073 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn1427(m, b+5168)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
F:
	aA = d + bb
	dT = *(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[39])))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[38]))))
	if cU != 7 {
		goto aT
	}
	if base.I32_trunc_sat_f64_u(dT) == 0 {
		goto c
	}
aT:
	bt = dT
	bc = cU
G:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = bt
	eU = base.I64_extend_i32_u(bc) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eU
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k7
	Fn258(m, b+5136, bb, b+72)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[39])))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[38]))))
	if bd != 7 {
		bt = bu
		bc = bd
		goto G
	}
	if base.I32_trunc_sat_f64_u(bu) != 0 {
		bt = bu
		bc = bd
		goto G
	}
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(U)
	az = d + U
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[33]))) = uint8(cQ)
	hU = *(*float64)(unsafe.Add(a, uint32(az)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(az)+uint32(_consts[32]))) = hU
	if uint32(cQ) < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, U)
	a = m.M
aU:
	eR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eR
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(a9)
	cR = d + a9
	gN = 7
	*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[40]))) = uint8(gN)
	*(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, a9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eR
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(ba)
	cS = d + ba
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[43]))))
	hV = *(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kZ
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k3
	Fn257(m, b+2336, ba, b+1304, b+1288, b+1272, b+1256)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kB
	Fn243(m, b+5104, b+1176)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if 1 < uint64(eL+-1) {
		goto aV
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) == 1 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[83]))
	cO = Fn3674(m, gG, 6)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, _consts[15]))
	cP = cO + gI
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(cP))) = gH + 864
	dR = base.F64_convert_i32_u(cO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = dR
	*(*float64)(unsafe.Add(a, uint32(l3))) = dR
	eN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = eN
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = eN
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if gJ != 32 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kL
	Fn1899(m, b+2304, b+1048, b+1032, b+1016)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kN
	goto c
o:
	eK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eK
	dN = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = dN
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dN
	ax = d + T
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[33]))) = uint8(cL)
	hR = *(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[32]))) = hR
	if uint32(cL) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, T)
	a = m.M
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(a4)
	aw = d + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[31]))))
	dM = *(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = dM
	*(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[32]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = base.I64_extend_i32_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[33]))) = uint8(a5)
	if uint32(a5) < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, a4)
	a = m.M
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(a6)
	cI = d + a6
	gz = 7
	*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[40]))) = uint8(gz)
	*(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, a6)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = d + cJ
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eJ
	hQ = *(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kv
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kz
	Fn257(m, b+2768, cJ, b+856, b+840, b+824, b+808)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(a1)
	av = d + a1
	hO = *(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(av)+uint32(_consts[32]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[33]))) = uint8(cF)
	if uint32(cF) < 3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, a1)
	a = m.M
aY:
	eH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eH
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(a2)
	cG = d + a2
	gx = 7
	*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[40]))) = uint8(gx)
	*(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, a2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eH
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(a3)
	cH = d + a3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[61]))))
	hP = *(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	kp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ko
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ks
	Fn257(m, b+2032, a3, b+360, b+344, b+328, b+312)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto b
J:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(ez+-1) {
		goto aZ
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto K
	}
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j8
	Fn3806(m, b+2704, b+600, 147208, 1665296)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ka
	Fn3806(m, b+2176, b+584, 207832, 1665368)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kb
	hL = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = hL
	goto J
ad:
	fz = 0
	bY = *(*int32)(unsafe.Add(a, _consts[70]))
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = bZ
	fA = *(*int32)(unsafe.Add(a, _consts[84]))
	if bY < fA {
		b3 = bZ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	fB = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[70]))
	aM = *(*int32)(unsafe.Add(a, _consts[84]))
	if b0 <= aM {
		b1 = aM
		goto a1
	}
	aN = aM
a2:
	if aN != 0 {
		goto a3
	}
	Q = 8
a4:
	if Q < b0 {
		aN = Q
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = Q
	b1 = Q
a1:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[85]))
	b2 = Fn1423(m, fD, b1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[85])) = b2
	if b2 != 0 {
		goto a5
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fF = *(*int32)(unsafe.Add(a, _consts[85]))
	b4 = fF + b3*164 + -164
	b5 = b + 1836
	if b5 == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	aL = 1
	bX = 0
	goto y
a5:
	fE = *(*int32)(unsafe.Add(a, _consts[70]))
	b3 = fE
	goto L
a3:
	Q = aN << 1
	goto a4
a6:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto a0
ae:
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = gi + -1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = j4
	j5 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = j5
	j6 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j6
	Fn253(m, b+1888, gj, b+1400, b+1384)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	aL = 0
	goto y
af:
	if ag&127 != 67 {
		goto a7
	}
	if af&127 == 67 {
		goto a8
	}
a7:
	if ag != af&255 {
		b7 = aO
		ds = dr
		goto ag
	}
	if base.I32_trunc_sat_f64_u(bn) != base.I32_trunc_sat_f64_u(bm) {
		goto i
	}
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i0
	fG = Fn3787(m, b+1368, b+1352)
	a = m.M
	if fG != 0 {
		goto b
	}
	goto i
ai:
	ca = base.I32_wrap_i64(bw)
	if ca&127 != 67 {
		goto a9
	}
	if aj&127 == 67 {
		goto ba
	}
a9:
	if ca != aj {
		aP = E
		dw = dv
		goto aj
	}
	if base.I32_trunc_sat_f64_u(bo) != base.I32_trunc_sat_f64_u(bp) {
		R = E
		goto j
	}
	U = E
	goto k
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = i4
	fI = Fn3787(m, b+1336, b+1320)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if fI != 0 {
		U = cb
		goto k
	}
	R = cb
	goto j
ak:
	cd = base.I32_wrap_i64(d5)
	if cd&-129 != 67 {
		goto bb
	}
	if ak&127 == 67 {
		goto bc
	}
bb:
	if cd != ak {
		aQ = aP
		goto al
	}
	if base.I32_trunc_sat_f64_u(dx) != base.I32_trunc_sat_f64_u(bq) {
		goto l
	}
	goto e
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i8
	fJ = Fn3787(m, b+1240, b+1224)
	a = m.M
	if fJ != 0 {
		goto e
	}
	goto l
am:
	cf = base.I32_wrap_i64(d6)
	if cf&-129 != 67 {
		goto bd
	}
	if al&127 == 67 {
		goto be
	}
bd:
	if cf != al {
		B = aQ
		goto an
	}
	if base.I32_trunc_sat_f64_u(dy) == base.I32_trunc_sat_f64_u(br) {
		goto e
	}
	goto m
be:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jc
	fL = Fn3787(m, b+1208, b+1192)
	a = m.M
	if fL != 0 {
		goto e
	}
	goto m
ao:
	ch = base.I32_wrap_i64(d7)
	if ch&-129 != 67 {
		goto bf
	}
	if am&127 == 67 {
		goto bg
	}
bf:
	if ch != am {
		cj = B
		dB = dz
		goto ap
	}
	if base.I32_trunc_sat_f64_u(dA) != base.I32_trunc_sat_f64_u(bs) {
		S = B
		goto n
	}
	T = B
	goto o
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jg
	fN = Fn3787(m, b+1000, b+984)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if fN != 0 {
		T = ci
		goto o
	}
	S = ci
	goto n
au:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = w
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ex
	ey = 4687108667802124288
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn1509(m, b+1984, b+168, b+152, b+136, b+120)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j2
	Fn3692(m, b+104)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto A
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(ao)
	as = d + ao
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[33]))) = uint8(cy)
	hJ = *(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[32]))) = hJ
	if uint32(cy) < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, ao)
	a = m.M
bh:
	ev = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ev
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(aV)
	cz = d + aV
	gd = 7
	*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[40]))) = uint8(gd)
	*(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, aV)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ev
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(aW)
	cA = d + aW
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[63]))))
	hK = *(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jW
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j0
	Fn257(m, b+2016, aW, b+264, b+248, b+232, b+216)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto b
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(ct)
	cu = d + ct
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[38]))))
	hD = *(*float64)(unsafe.Add(a, uint32(cu)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eg
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jC
	Fn3806(m, b+2256, b+760, 86328, 1665152)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eh
	hE = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = hE
	ei = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ei
	ej = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eh
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ei
	f2 = Fn3804(m, b+744, b+728)
	a = m.M
	if f2 != 0 {
		goto bi
	}
	ek = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ek
	el = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ek
	f3 = Fn3804(m, b+696, b+680)
	a = m.M
	if f3 != 0 {
		goto s
	}
	em = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = em
	en = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = em
	f4 = Fn3804(m, b+664, b+648)
	a = m.M
	if f4 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jI = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jI
	jJ = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jJ
	Fn3806(m, b+2720, b+440, 84560, 1665584)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ep
	Fn3806(m, b+2080, b+424, 84576, 1665656)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eq
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = hF
	er = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = er
	es = 4687105644145147904
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eq
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = er
	Fn2464(m, b+2048, b+408, b+392, b+376)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto f
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jx
	Fn243(m, b+5120, b+904)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	if 1 < uint64(ef+-1) {
		goto bj
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto M
	}
	goto q
aq:
	ee = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ee
	dD = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dD
	aq = d + an
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[33]))) = uint8(cr)
	hC = *(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[32]))) = hC
	if uint32(cr) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, an)
	a = m.M
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(aS)
	ar = d + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[31]))))
	dG = *(*float64)(unsafe.Add(a, uint32(ar)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = dG
	*(*float64)(unsafe.Add(a, uint32(ar)+uint32(_consts[32]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = base.I64_extend_i32_u(aT)
	*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[33]))) = uint8(aT)
	if uint32(aT) < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, aS)
	a = m.M
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(aU)
	cs = d + aU
	fY = 7
	*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[40]))) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, aU)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jB
	Fn262(m, b+2768, fZ, b+872)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto b
bj:
	if ef == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jz
	fX = Fn3680(m, b+888)
	a = m.M
	if fX == 0 {
		goto q
	}
	goto M
s:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = d + f9
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jP
	hI = *(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = hI
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(eu+-1) {
		goto bl
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) == 1 {
		goto N
	}
	goto r
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 37
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(cv)
	cw = d + cv
	et = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[38]))))
	hG = *(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = et
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jN
	Fn3806(m, b+2192, b+712, 149152, 1665224)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jO
	hH = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = hH
	goto s
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jT
	Fn249(m, b+2720, gb, b+616)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto J
bl:
	if eu == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jR
	ga = Fn3680(m, b+632)
	a = m.M
	if ga == 0 {
		goto r
	}
	goto N
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(aX)
	at = d + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[31]))))
	dL = *(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = dL
	*(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[32]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = base.I64_extend_i32_u(aY)
	*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[33]))) = uint8(aY)
	if uint32(aY) < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, aX)
	a = m.M
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(aZ)
	cB = d + aZ
	gp = 7
	*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[40]))) = uint8(gp)
	*(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kf
	Fn3806(m, b+2160, b+552, 149136, 1665440)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aC
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eA
	eB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eB
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	hM = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	gr = Fn3804(m, b+536, b+520)
	a = m.M
	if gr != 0 {
		goto bn
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(a0)
	cC = d + a0
	*(*float64)(unsafe.Add(a, uint32(cC)+uint32(_consts[39]))) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 37
	*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[38]))) = uint8(aC)
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, a0)
	a = m.M
	goto b
aZ:
	if ez == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kd
	gn = Fn3680(m, b+568)
	a = m.M
	if gn == 0 {
		goto f
	}
	goto K
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kh
	Fn3806(m, b+2128, b+504, 5712, 1665512)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aD
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eD
	eE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eE
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	hN = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	gt = Fn3804(m, b+488, b+472)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if gt != 0 {
		goto bo
	}
	cD = d + au
	*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[38]))) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[39]))) = hN
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, au)
	a = m.M
bp:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kj
	Fn259(m, b+2096, gu, b+456)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kl
	goto b
bo:
	cE = d + au
	gw = 7
	*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[38]))) = uint8(gw)
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[39]))) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, au)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eG
	goto b
H:
	eM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eM
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = dQ
	ay = d + a7
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[33]))) = uint8(cM)
	hS = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[32]))) = hS
	if uint32(cM) < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, a7)
	a = m.M
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(a8)
	cN = d + a8
	gD = 7
	*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[40]))) = uint8(gD)
	*(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[41]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, a8)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kF
	Fn262(m, b+2320, gE, b+1144)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto b
aV:
	if eL == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kD
	gC = Fn3680(m, b+1160)
	a = m.M
	if gC == 0 {
		goto I
	}
	goto H
aW:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eP
	Fn3806(m, b+2288, b+1128, 47120, 1698704)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eQ
	hT = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eQ
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kU
	Fn2469(m, b+2272, b+1112, b+1096, b+1080, b+1064)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kW
	goto c
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn263(m, b+2832, bb)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lb
	Fn1559(m, b+1872, b+56, 85736, b+40, 1666448, 1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	hY = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = hY
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lc
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = d + g3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(cX)+912)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eW
	hZ = *(*float64)(unsafe.Add(a, uint32(cX)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = hZ
	if eW != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3694(m, 42, 85048)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto A
br:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lg
	Fn1559(m, b+1856, b+24, 85744, b+8, 1666520, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = h0
	lh = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lh
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = d + cY
	*(*uint8)(unsafe.Add(a, uint32(cZ)+4064)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(cZ)+4056)) = i
	if uint32(f&255) < 3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	Fn3723(m, cY)
	a = m.M
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = d + c0
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[38]))))
	if g6 != 7 {
		goto bt
	}
	h1 = *(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(h1) == 0 {
		goto bu
	}
bt:
	c7 = K + 6320
	c8 = K + 6312
	goto B
bu:
	g7 = 7
	*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[17]))) = uint8(g7)
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	Fn3723(m, c0)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = d + g8
	g9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[37]))) = uint8(g9)
	*(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[34]))) = eX
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = uint8(f)
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = k
	Fn972(m, b+1840, ha)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto aw
ax:
	c2 = int32(li)
	m.G0 = b
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = b + 1836
	c5 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if c5 == 0 {
		goto O
	}
	if c4 == 0 {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hd == c4 {
		goto bv
	}
	bg = 0
bw:
	if bg != 0 {
		he = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		hf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		hg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		h2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
		hi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		hj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		hk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		hl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		bx = bg
		C = hk
		x = hl
		L = hj
		N = hi
		O = hh
		V = h2
		Y = hg
		Z = hf
		aa = he
		by = c3
		goto P
	}
	Fn21(m, bf, c3)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bg = c5
	goto bw
}
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var ey, b, ez, eA, bj, eB, eC, ai, bk, bl, aj, eD, eE, eF, bm, eG int32
	var eH, eI, G, O, bn, eJ, eK, eL, eM, l, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var bo, e9, fa, ak, al, am, fb, fc, an, fd, ao, fe, ff, P, H, fg int32
	var fh, Q, fi, fj, R, fk, bp, fl, fm, fn, fo, bq, D, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, br, fB, fC, n, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, ap, fU int32
	var fV, bs, bt, fW, S, aq, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, bu, f9, ga, gb, gc, gd, ge, bv, gf, gg, ar, as, at, bw int32
	var bx, by, au, T, gh, gi, gj, K, U, bz, gk, gl, gm, gn, av, gp int32
	var gq, aw, gr, gs, ax, gt, gu, ay, gv, gw, gx, gy, gz, gA, gB, az int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, bA, gL, gM, bB, o, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, p, g3 int32
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int32
	var aA, aB, aC, q, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, aD, hB, r, hC, hD, hE, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, aE, hT, hU, aF, h, hV, hW int32
	var bC, hX, aG, hY, hZ, bD, bE, bF, h0, bG, h1, h2, h3, bH, h4, bI int32
	var h5, h6, h7, bJ, s, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, in, io, ip, t, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, bK, bL, iI, V, iJ, iK, iL int32
	var iM, iN, f, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, jl, jm, bM, bN, jn, jo, aH, jp, jq, jr, aI, js int32
	var jt, ju, bO, jv, jw, bP, bQ, k, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, bR, u, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, v, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, w int32
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, x, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, aJ, kY, kZ, k0, k1, k2, k3, k4, bS, bT int32
	var bU, aK, W, k5, k6, k7, L, X, bV, k8, k9, la, lb, aL, aM, aN int32
	var lc int32
	var c, bW, ld, le, bX, bY, lf, lg, bZ, b0, b1, lh, li, b2, b3, lj int64
	var lk, b4, ll, lm, aO, ln, lo, lp, lq, lr, b5, ls, lt, lu, b6, lv int64
	var lw, lx, ly, lz, lA, aP, lB, lC, Y, lD, lE, lF, lG, y, lH, lI int64
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int64
	var lZ, ma, b7, mb, mc, b8, b9, md, me, ca, mf, mg, cb, cc, mh, mi int64
	var mj, mk, cd, ce, ml, mm, mn, mo, mp, mq, cf, Z, mr, ms, mt, cg int64
	var mu, mv, N, ch, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, E, mG int64
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, ci int64
	var cj, mW, ck, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9 int64
	var na, nb, nc, nd, ne, nf, z, ng, nh, ni, nj, nk, nl, nm, nn, no int64
	var np, aQ, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, aR, nB, nC int64
	var nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, aS, nO, cl, nP, nQ int64
	var nR, nS, nT, nU, nV, nW, aT, aU, aV, aW, cm, cn, nX, nY, nZ, n0 int64
	var co, n1, n2, cp, n3, n4, cq, cr, cs, ct, n5, n6, n7, n8, n9, oa int64
	var ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, cu, op int64
	var oq, or, os, ot, ou, ov, A, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, B int64
	var cv, oU, oV, oW, oX, oY, oZ, o0, cw, cx, cy, cz, cA, o1, cB, cC int64
	var o2, o3, o4, o5, o6, o7, cD, cE, o8, o9, cF, pa, cG, cH, pb, pc int64
	var pd, pe, pf, pg, cI, cJ, ph, pi, pj, pk, pl, pm, cK, cL, pn, po int64
	var pp, pq, pr, ps, cM, cN, pt, pu, cO, pv, cP, cQ, pw, px, py, pz int64
	var pA, pB, cR, cS, pC, pD, cT, cU, g, pE, pF, pG, pH, pI, pJ, pK int64
	var pL, pM, pN, pO, pP, cV, I, pQ, pR, pS, pT, aX, pU, pV, pW, pX int64
	var pY, aY, aZ, cW, pZ, p0, cX, p1, p2, p3, p4, p5, p6, p7, p8, p9 int64
	var qa, qb, qc, C, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, a0, qn int64
	var qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, aa, qA, J, a1 int64
	var qB, qC, qD, qE, qF, qG, qH, qI, qJ, d, qK, qL, i, ab, qM, qN int64
	var qO, qP, qQ, qR, qS, cY, cZ, qT, c0, qU, qV, c1, qW, qX, c2, c3 int64
	var qY, qZ, q0, q1, q2, q3, q4, q5, c4, ac, q6, q7, q8, c5, q9, ra int64
	var c6, c7, c8, c9, da, rb, rc, rd, db, re, rf, dc, rg, rh, dd, ri int64
	var rj, de, rk, rl, rm, rn, ro, rp, rq, rr, j, df, rs, rt, ru, rv int64
	var rw, rx, ry, rz, rA, rB, dg, dh, ad, rC, rD, rE, di, rF, rG, rH int64
	var rI, dj, rJ, rK, rL, rM, rN, rO, rP, dk, dl, rQ, rR, rS, rT, a2 int64
	var rU, rV, rW, rX, rY, dm, dn, rZ, r0, r1, r2, r3, r4, r5, r6, a3 int64
	var r7, r8, r9, sa, sb, do, dp, sc, sd, dq, dr, se, sf, sg, sh, si int64
	var sj, ds, sk, dt, sl, sm, du, sn, so, dv, dw, sp, sq, dx, dy, dz int64
	var dA, dB, sr, dC, ss, st, dD, su, sv, dE, sw, sx, dF, sy, sz, sA int64
	var sB, sC, sD, dG, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP int64
	var sQ, sR, dH, sS, ae, sT, sU, sV, sW, af, sX, sY, sZ, a4, s0, a5 int64
	var s1, s2, s3, s4, s5, s6, a6, s7, s8, s9, ta, tb, tc, dI, td, te int64
	var a7, tf, tg, th, ti, tj, dJ, tk, dK, dL, tl, tm, dM, dN, dO, dP int64
	var tn, to, a8, a9, tp, tq, tr, ts, tt, tu, dQ, tv, tw, tx, ty, tz int64
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, dR, dS int64
	var tO, tP, tQ, tR int64
	var tS, tT, ba, bb, dT, tU, tV, dU, tW, tX, bc, tY, dV, dW, F, tZ float64
	var t0, t1, t2, t3, t4, t5, dX, dY, bd, dZ, d0, t6, d1, d2, d3, d4 float64
	var t7, d5, be, t8, t9, ua, ub, uc, d6, d7, ud, ue, uf, ug, uh, ui float64
	var bf, bg, uj, e, uk, ag, ul, d8, d9, um, un, uo, up, uq, ea, eb float64
	var ur, ec, ed, ee, ef, eg, eh, us, ei, ej, ek, ut, uu, uv, uw, ux float64
	var uy, uz, bh, bi, ah, el, uA, uB, em, en, eo, uC, ep, eq, er, es float64
	var et, eu, ev, ew, ex, uD, uE float64
	_ = fk
	ey = m.G0
	b = ey - 7584
	m.G0 = b
	if 33030144 <= uint32(b+5520) {
		goto J
	}
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ez-(b+5520)) < 131073 {
		goto J
	}
	Fn1427(m, b+5520)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
J:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bj = base.I32_wrap_i64(bW)
	switch bj {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 33:
		goto aJ
	case 67:
		goto K
	default:
	}
	if bj == 195 {
		goto K
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4673071752606121984
d:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = bX
	eB = Fn3786(m, b+4048, 536, 9)
	a = m.M
	if eB != 0 {
		goto aK
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = lg
	eC = Fn3786(m, b+4032, 84128, 7)
	a = m.M
	if eC == 0 {
		goto aL
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = bZ
b:
	qJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = qJ
	d = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = d
	qK = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = qL
	e = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	i = d & -129
	if i != 67 {
		goto L
	}
	q = base.I32_trunc_sat_f64_u(e)
	hk = *(*int32)(unsafe.Add(a, _consts[138]))
	if hk != q {
		goto aM
	}
	hl = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = hl
aM:
	hm = *(*int32)(unsafe.Add(a, _consts[140]))
	if hm != q {
		goto aN
	}
	hn = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = hn
aN:
	ho = *(*int32)(unsafe.Add(a, _consts[142]))
	if ho != q {
		goto aO
	}
	hp = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = hp
aO:
	hq = *(*int32)(unsafe.Add(a, _consts[144]))
	if hq != q {
		goto aP
	}
	hr = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = hr
aP:
	hs = *(*int32)(unsafe.Add(a, _consts[146]))
	if hs != q {
		goto aQ
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = ht
aQ:
	hu = *(*int32)(unsafe.Add(a, _consts[148]))
	if hu != q {
		goto aR
	}
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = hv
aR:
	hw = *(*int32)(unsafe.Add(a, _consts[150]))
	if hw != q {
		goto aS
	}
	hx = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = hx
aS:
	hy = *(*int32)(unsafe.Add(a, _consts[152]))
	if hy != q {
		goto L
	}
	hz = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = hz
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = ab
	qM = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ab
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	Fn2464(m, b+7568, b+1520, b+1504, b+1488)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(l9))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qS
	aD = 0
	hB = Fn3786(m, b+1472, aD, aD)
	a = m.M
	if hB == aD {
		goto aT
	}
	if i != 67 {
		goto M
	}
	r = base.I32_trunc_sat_f64_u(e)
	hC = *(*int32)(unsafe.Add(a, _consts[138]))
	if hC != r {
		goto aU
	}
	hD = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = hD
aU:
	hE = *(*int32)(unsafe.Add(a, _consts[140]))
	if hE != r {
		goto aV
	}
	hF = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = hF
aV:
	hG = *(*int32)(unsafe.Add(a, _consts[142]))
	if hG != r {
		goto aW
	}
	hH = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = hH
aW:
	hI = *(*int32)(unsafe.Add(a, _consts[144]))
	if hI != r {
		goto aX
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = hJ
aX:
	hK = *(*int32)(unsafe.Add(a, _consts[146]))
	if hK != r {
		goto aY
	}
	hL = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = hL
aY:
	hM = *(*int32)(unsafe.Add(a, _consts[148]))
	if hM != r {
		goto aZ
	}
	hN = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = hN
aZ:
	hO = *(*int32)(unsafe.Add(a, _consts[150]))
	if hO != r {
		goto a0
	}
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = hP
a0:
	hQ = *(*int32)(unsafe.Add(a, _consts[152]))
	if hQ != r {
		goto M
	}
	hR = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = hR
M:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = cY
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cZ
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = qT
	Fn278(m, b+5440, b, b+1456, b+1440)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if aE < 6 {
		goto j
	}
	uk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(uk) == 0) != 0 {
		goto j
	}
	if aE|128 == 195 {
		goto j
	}
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = c0
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = qV
	c1 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c0
	Fn1765(m, b+5424, b+1424, b+1408)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
a1:
	c2 = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c3
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = qZ
	Fn1710(m, b+7568, b+1392, b+1376)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = q1
a2:
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 37
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	ag = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ag
	aF = *(*int32)(unsafe.Add(a, _consts[15]))
	h = aF + l2
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+480)))
	ul = *(*float64)(unsafe.Add(a, uint32(h)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = q4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = q5
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c4
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = q8
	Fn2464(m, b+4848, b+1360, b+1344, b+1328)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	if 1 < uint64(c5+-1) {
		goto a3
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) == 1 {
		goto N
	}
O:
	dg = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if dg != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 0
P:
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = tN
a5:
	lb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lb == 0 {
		goto a6
	}
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dR
	dS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
	tO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tP
	aL = b + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM < 6 {
		goto Q
	}
	if aM&2147483519 == 67 {
		goto Q
	}
	uE = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(aM != 7)|base.B2i32(base.I32_trunc_sat_f64_u(uE) != 0) != 0 {
		aN = aL
		goto a7
	}
Q:
	aN = b
a7:
	tQ = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tR
e:
	m.G0 = b + 7584
	return
a:
	return
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4658498825491578880
	goto d
aJ:
	ld = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = le
	Fn1896(m, b+5488, b+4064)
	a = m.M
	goto d
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4680518744861048832
	goto d
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4673067354559610880
	goto d
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4647925921678884864
	goto d
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4680517645349421056
	goto d
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4641803840935428096
	goto d
a8:
	Fn3694(m, 42, 85048)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	tS = *(*float64)(unsafe.Add(a, uint32(l5)))
	ai = base.I32_trunc_sat_f64_u(tS)
	b0 = bW & 4294967295
	if b0 != 7 {
		goto a9
	}
	if ai == 0 {
		goto b
	}
a9:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if bk|128 != 195 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, _consts[15]))
	tT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	aj = bl + base.I32_trunc_sat_f64_u(tT)
	eD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if eD != 6 {
		goto f
	}
	if bk != 195 {
		goto ba
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	bm = eE
bb:
	switch bm&65535 + -98 {
	case 0:
		goto bc
	default:
	case 12:
		goto bd
	case 13:
		goto be
	case 17:
		goto bf
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = 0
	mf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = mg
	an = 0
	fd = Fn3786(m, b+3536, an, an)
	a = m.M
	if fd == an {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4680546782407557120
bh:
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 37
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	bc = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bc
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	H = P + l2
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(H)+480)))
	tY = *(*float64)(unsafe.Add(a, uint32(H)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = mq
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = cf
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mt
	Fn2464(m, b+4528, b+3456, b+3440, b+3424)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if 1 < uint64(cg+-1) {
		goto bi
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) == 1 {
		goto R
	}
S:
	nE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = nF
	Fn270(m, b+5088, l2, b+2976)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if ap != 33 {
		goto bj
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = nH
	Fn1896(m, b+4448, b+2960)
	a = m.M
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = nJ
	fU = Fn3786(m, b+2944, 26696, 8)
	a = m.M
	bd = base.F64_convert_i32_s(fU)
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = bd
	if base.F64_eq(bd, float64(0)) != 0 {
		goto bl
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nN
	Fn3806(m, b+7568, b+2208, 88584, 1096280)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aS
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = nO
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if cl != 1 {
		goto bm
	}
	S = base.B2i32(aS == 1) & base.F64_eq(dZ, d0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = base.F64_convert_i32_s(S)
	if S == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bc
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+512)))
	t6 = *(*float64)(unsafe.Add(a, uint32(H)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = base.I64_extend_i32_u(aq) & 255
	if 1 < uint32((aq+-1)&255) {
		goto bn
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) != 1 {
		goto k
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = bc
	f1 = 2
	*(*uint8)(unsafe.Add(a, uint32(H)+512)) = uint8(f1)
	co = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(H)+504)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = co
U:
	if ap != 6 {
		goto bo
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = n2
	Fn1927(m, b+4416, b+2000)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if 1 < uint64(cp+-1) {
		goto bp
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) == 1 {
		goto W
	}
X:
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pJ
	Fn2475(m, b+7568, b+1904, b+1888)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = pL
bq:
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = pN
br:
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = pP
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 0
	gA = 0
	gB = *(*int32)(unsafe.Add(a, _consts[83]))
	az = gA
	I = cV
Y:
	pQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pR
	Fn2485(m, l8, b+1872)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	pS = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pT
	Fn3806(m, b+7568, b+1856, 5512, 1096568)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = aX
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = pU
	if 1 < uint64(aX+-1) {
		goto bs
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) == 1 {
		J = I
		goto i
	}
Z:
	pX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = pY
	Fn3806(m, b+7568, b+1792, 3152, 1096640)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l8))) = aZ
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = cW
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = aY
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cX
	ud = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_add(ud, float64(1))
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cW
	Fn278(m, b+5312, b, b+1776, b+1760)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if p3 != 1 {
		goto aa
	}
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if p4 != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 1
	ue = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	uf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = base.F64_add(ue, uf)
bt:
	if az&1 == 0 {
		gI = 0
		gJ = Fn3674(m, gI, 6)
		a = m.M
		gK = *(*int32)(unsafe.Add(a, _consts[15]))
		bA = gJ + gK
		*(*int32)(unsafe.Add(a, uint32(bA)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(bA))) = gB + 37
	}
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = qc
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = C
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = qe
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = C
	qf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = qm
	Fn280(m, b+7568, b+1712, l2, b+1696, b+1680, b+1664, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = a0
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qn
	if I&4294967167 != 67 {
		goto bu
	}
	if a0&4294967167 != 67 {
		goto l
	}
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = qr
	Fn3780(m, b+7568, b+1552, b+1536)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qt
ab:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aa
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = qA
	bB = 1
	if aa&-129 != 67 {
		az = bB
		I = aa
		goto Y
	}
	ui = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	o = base.I32_trunc_sat_f64_u(ui)
	gN = *(*int32)(unsafe.Add(a, _consts[138]))
	if gN != o {
		goto bv
	}
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = gO
bv:
	gP = *(*int32)(unsafe.Add(a, _consts[140]))
	if gP != o {
		goto bw
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = gQ
bw:
	gR = *(*int32)(unsafe.Add(a, _consts[142]))
	if gR != o {
		goto bx
	}
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = gS
bx:
	gT = *(*int32)(unsafe.Add(a, _consts[144]))
	if gT != o {
		goto by
	}
	gU = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = gU
by:
	gV = *(*int32)(unsafe.Add(a, _consts[146]))
	if gV != o {
		goto bz
	}
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = gW
bz:
	gX = *(*int32)(unsafe.Add(a, _consts[148]))
	if gX != o {
		goto bA
	}
	gY = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = gY
bA:
	gZ = *(*int32)(unsafe.Add(a, _consts[150]))
	if gZ != o {
		goto bB
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = g0
bB:
	g1 = *(*int32)(unsafe.Add(a, _consts[152]))
	if g1 != o {
		goto bC
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = g2
bC:
	az = bB
	I = aa
	goto Y
ba:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	bm = eF
	goto bb
bc:
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = b9
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = me
	ca = 4680764485709856768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = b9
	fc = Fn3787(m, b+3568, b+3552)
	a = m.M
	if fc != 0 {
		goto b
	}
	goto f
bf:
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = b7
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mc
	b8 = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = b7
	fb = Fn3787(m, b+3600, b+3584)
	a = m.M
	if fb == 0 {
		goto f
	}
	goto b
be:
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = b3
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = lk
	b4 = 4673071752606121984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = b3
	eH = Fn3787(m, b+4016, b+4000)
	a = m.M
	if eH == 0 {
		goto f
	}
	ll = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lm
	Fn3806(m, b+7568, b+3984, 86176, 1093112)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = aO
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ln
	ba = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 37
	G = bl + l2
	bb = *(*float64)(unsafe.Add(a, uint32(G)+392))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(G)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.I64_extend_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = bb
	dT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if aO != 1 {
		goto bD
	}
	if O != 1 {
		goto g
	}
	if base.F64_ne(dT, bb) != 0 {
		goto g
	}
	goto b
bd:
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b1
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = li
	b2 = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = b1
	eG = Fn3787(m, b+3632, b+3616)
	a = m.M
	if eG != 0 {
		goto b
	}
	goto f
g:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 37
	tU = *(*float64)(unsafe.Add(a, uint32(G)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = tU
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(G)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = b5
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = b5
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = lu
	eK = Fn3804(m, b+3936, b+3920)
	a = m.M
	if eK != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 37
	tV = *(*float64)(unsafe.Add(a, uint32(G)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = tV
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(G)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = b6
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = b6
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = lx
	eL = Fn3804(m, b+3904, b+3888)
	a = m.M
	if eL == 0 {
		goto f
	}
	ly = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = lz
	Fn3806(m, b+5456, b+3872, 86600, 1093184)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = lA
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aP
	dU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	if aP&-129 != 67 {
		goto ac
	}
	l = base.I32_trunc_sat_f64_u(dU)
	eN = *(*int32)(unsafe.Add(a, _consts[138]))
	if eN != l {
		goto bE
	}
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = eO
bE:
	eP = *(*int32)(unsafe.Add(a, _consts[140]))
	if eP != l {
		goto bF
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = eQ
bF:
	eR = *(*int32)(unsafe.Add(a, _consts[142]))
	if eR != l {
		goto bG
	}
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = eS
bG:
	eT = *(*int32)(unsafe.Add(a, _consts[144]))
	if eT != l {
		goto bH
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = eU
bH:
	eV = *(*int32)(unsafe.Add(a, _consts[146]))
	if eV != l {
		goto bI
	}
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = eW
bI:
	eX = *(*int32)(unsafe.Add(a, _consts[148]))
	if eX != l {
		goto bJ
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = eY
bJ:
	eZ = *(*int32)(unsafe.Add(a, _consts[150]))
	if eZ != l {
		goto bK
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = e0
bK:
	e1 = *(*int32)(unsafe.Add(a, _consts[152]))
	if e1 != l {
		goto ac
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = e2
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = dU
	lB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = lC
	Fn3806(m, b+5424, b+3856, 86584, 1093256)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = Y
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = lG
	Fn2464(m, b+5408, b+3840, b+3824, b+3808)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[83]))
	e7 = Fn3674(m, e5, 6)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, _consts[15]))
	bo = e7 + e8
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bo))) = e6 + 37
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = y
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = lS
	Fn280(m, b+5376, b+3792, l2, b+3776, b+3760, b+3744, b+3728, b+3712, b+3696, b+3680)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fa == 0 {
		goto bL
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lW
	ak = b + 3664
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al < 6 {
		goto ad
	}
	if al&2147483519 == 67 {
		goto ad
	}
	tW = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.B2i32(al != 7)|base.B2i32(base.I32_trunc_sat_f64_u(tW) != 0) != 0 {
		am = ak
		goto bM
	}
ad:
	am = b + 3648
bM:
	lX = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lY
	goto e
bD:
	bn = base.I32_wrap_i64(aO)
	if bn&-129 != 67 {
		goto bN
	}
	if O&127 == 67 {
		goto bO
	}
bN:
	if bn != O {
		goto g
	}
	if base.I32_trunc_sat_f64_u(dT) != base.I32_trunc_sat_f64_u(bb) {
		goto g
	}
	goto b
bO:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = lr
	eJ = Fn3787(m, b+3968, b+3952)
	a = m.M
	if eJ != 0 {
		goto b
	}
	goto g
bL:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ma
	goto e
bg:
	ao = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if ao < 6 {
		goto m
	}
	tX = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(ao == 7)&base.B2i32(base.I32_trunc_sat_f64_u(tX) == 0) != 0 {
		goto m
	}
	if ao|128 == 195 {
		goto m
	}
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cb
	cc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = cc
	mh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cb
	Fn1765(m, b+5456, b+3520, b+3504)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
bP:
	cd = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = ce
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ce
	Fn1710(m, b+7568, b+3488, b+3472)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = mo
	goto bh
m:
	mj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = mk
	goto bP
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bg
	hj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hj == 0 {
		goto bQ
	}
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = qE
	aA = b + 1824
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if aB < 6 {
		goto ae
	}
	if aB&2147483519 == 67 {
		goto ae
	}
	uj = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.B2i32(aB != 7)|base.B2i32(base.I32_trunc_sat_f64_u(uj) != 0) != 0 {
		aC = aA
		goto bR
	}
ae:
	aC = b + 1808
bR:
	qF = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qG
	goto e
i:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	if J&-129 != 67 {
		a1 = J
		bg = bf
		goto n
	}
	p = base.I32_trunc_sat_f64_u(bf)
	g3 = *(*int32)(unsafe.Add(a, _consts[138]))
	if g3 != p {
		goto bS
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = g4
bS:
	g5 = *(*int32)(unsafe.Add(a, _consts[140]))
	if g5 != p {
		goto bT
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = g6
bT:
	g7 = *(*int32)(unsafe.Add(a, _consts[142]))
	if g7 != p {
		goto bU
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = g8
bU:
	g9 = *(*int32)(unsafe.Add(a, _consts[144]))
	if g9 != p {
		goto bV
	}
	ha = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = ha
bV:
	hb = *(*int32)(unsafe.Add(a, _consts[146]))
	if hb != p {
		goto bW
	}
	hc = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = hc
bW:
	hd = *(*int32)(unsafe.Add(a, _consts[148]))
	if hd != p {
		goto bX
	}
	he = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = he
bX:
	hf = *(*int32)(unsafe.Add(a, _consts[150]))
	if hf != p {
		goto bY
	}
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = hg
bY:
	hh = *(*int32)(unsafe.Add(a, _consts[152]))
	if hh != p {
		goto bZ
	}
	hi = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = hi
bZ:
	a1 = J
	bg = bf
	goto n
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 0
	Q = P + ai
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[83]))
	R = base.I32_wrap_i64(b0)
	fk = base.B2i32(R != 72)
	N = 1
	bp = fi
	F = float64(0)
b0:
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ch
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = ch
	if R != 72 {
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 1
	fl = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(fl)
b2:
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if mB != 1 {
		goto b3
	}
	tZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if base.F64_lt(F, tZ) != 0 {
		goto af
	}
	J = N
	goto i
bi:
	if cg == 0 {
		goto S
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = mv
	fh = Fn3680(m, b+3408)
	a = m.M
	if fh == 0 {
		goto S
	}
	goto R
b1:
	mx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = my
	Fn2465(m, b+7568, b+3392)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = mA
	goto b2
af:
	if R != 72 {
		goto b4
	}
	if base.F64_gt(F, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	D = base.I32_trunc_sat_f64_u(F)
b5:
	if 2147483646 < uint32(D) {
		goto ah
	}
	if base.F64_ne(F, base.F64_convert_i32_u(D)) != 0 {
		goto ah
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(fp) <= uint32(D) {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(fq) <= uint32(D) {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	E = *(*int64)(unsafe.Add(a, uint32(P+fr+D<<3)))
	if E == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(E) {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = E
p:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = cj
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = mW
	if base.I32_wrap_i64(cj) != 0 {
		goto b7
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(ai)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ck
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = mX
	Fn2157(m, b+5376, b+3248, D)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
b7:
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = mZ
q:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = m7
	Fn278(m, b+5344, b, b+3232, b+3216)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if m8 != 1 {
		goto ai
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if m9 != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = 1
	t0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	t1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = base.F64_add(t0, t1)
b8:
	if bp&1 == 0 {
		fy = 0
		fz = Fn3674(m, fy, 6)
		a = m.M
		fA = *(*int32)(unsafe.Add(a, _consts[15]))
		br = fz + fA
		*(*int32)(unsafe.Add(a, uint32(br)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(br))) = fj + 37
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = nf
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = z
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = z
	ni = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = np
	Fn280(m, b+7568, b+3168, l2, b+3152, b+3136, b+3120, b+3104, b+3088, b+3072, b+3056)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = aQ
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = nq
	if N&4294967167 != 67 {
		goto b9
	}
	if aQ&4294967167 != 67 {
		goto r
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = nu
	Fn3780(m, b+5312, b+3008, b+2992)
	a = m.M
aj:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aR
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = nB
	if aR&-129 != 67 {
		goto ak
	}
	t4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	n = base.I32_trunc_sat_f64_u(t4)
	fD = *(*int32)(unsafe.Add(a, _consts[138]))
	if fD != n {
		goto ca
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = fE
ca:
	fF = *(*int32)(unsafe.Add(a, _consts[140]))
	if fF != n {
		goto cb
	}
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = fG
cb:
	fH = *(*int32)(unsafe.Add(a, _consts[142]))
	if fH != n {
		goto cc
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = fI
cc:
	fJ = *(*int32)(unsafe.Add(a, _consts[144]))
	if fJ != n {
		goto cd
	}
	fK = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = fK
cd:
	fL = *(*int32)(unsafe.Add(a, _consts[146]))
	if fL != n {
		goto ce
	}
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = fM
ce:
	fN = *(*int32)(unsafe.Add(a, _consts[148]))
	if fN != n {
		goto cf
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = fO
cf:
	fP = *(*int32)(unsafe.Add(a, _consts[150]))
	if fP != n {
		goto cg
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = fQ
cg:
	fR = *(*int32)(unsafe.Add(a, _consts[152]))
	if fR != n {
		goto ak
	}
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = fS
ak:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = nD
	t5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	dX = base.F64_add(t5, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = dX
	N = aR
	bp = 1
	F = dX
	goto b0
b3:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = mF
	fn = Fn3800(m, b+3376, b+3360)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn != -1 {
		J = N
		goto i
	}
	goto af
o:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = ci
	goto p
b4:
	if R&-129 != 67 {
		goto ch
	}
	mK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mN
	Fn1679(m, b+7568, b+3312, b+3296)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = mP
	goto q
ag:
	if base.F64_gt(F, float64(0)) != 0 {
		goto ci
	}
	bq = 0
cj:
	D = bq
	goto b5
ci:
	bq = -1
	goto cj
ah:
	mG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = mJ
	Fn2471(m, b+5408, b+3280, b+3264)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto q
b6:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto p
ch:
	mQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = mT
	Fn2471(m, b+7568, b+3344, b+3328)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = mV
	goto q
ai:
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = nd
	Fn1974(m, b+5504, b+3200, b+3184)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto b8
r:
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ny
	Fn1593(m, b+7568, b+3040, b+3024)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = nA
	goto aj
b9:
	if N != 1 {
		goto r
	}
	if aQ != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 1
	t2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	t3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_add(t2, t3)
	goto aj
bj:
	if ap == 6 {
		goto ck
	}
	dY = float64(0)
cl:
	bd = dY
	goto bk
ck:
	dY = float64(1)
	goto cl
bl:
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = om
	f7 = Fn3786(m, b+2928, 26712, 6)
	a = m.M
	if f7 != 0 {
		goto cm
	}
	t7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	a1 = 1
	bg = t7
	goto n
bm:
	bs = base.I32_wrap_i64(aS)
	bt = base.I32_wrap_i64(cl)
	if bt&-129 != 67 {
		goto cn
	}
	if bs&-129 == 67 {
		nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
		*(*int64)(unsafe.Add(a, uint32(b)+2200)) = nP
		nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		*(*int64)(unsafe.Add(a, uint32(b)+2192)) = nQ
		nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
		*(*int64)(unsafe.Add(a, uint32(b)+2176)) = nR
		nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
		*(*int64)(unsafe.Add(a, uint32(b)+2184)) = nS
		fW = Fn3787(m, b+2192, b+2176)
		a = m.M
		S = fW
		goto T
	}
cn:
	if bt != bs {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 0
		goto U
	}
	S = base.B2i32(base.I32_trunc_sat_f64_u(dZ) == base.I32_trunc_sat_f64_u(d0))
	goto T
k:
	nV = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = nV
	nW = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nW
	Fn3806(m, b+7568, b+2144, 84560, 1096352)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	Fn3806(m, b+7568, b+2128, 85584, 1096424)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aV
	cm = 4680824958849384448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aV
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nY
	Fn2464(m, b+7568, b+2112, b+2096, b+2080)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = n0
	goto V
bn:
	if aq&255 == 0 {
		goto k
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nU
	fX = Fn3680(m, b+2160)
	a = m.M
	if fX != 0 {
		goto V
	}
	goto k
bo:
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = oc
	Fn3806(m, b+5072, b+2064, 84024, 1669112)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = oi
	Fn2464(m, b+7568, b+2048, b+2032, b+2016)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ok
	goto br
W:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cq
	Fn3806(m, b+5296, b+1968, 84024, 1096496)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cs
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = n8
	Fn2464(m, b+7568, b+1952, b+1936, b+1920)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oa
	goto bq
bp:
	if cp == 0 {
		goto X
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = n4
	f2 = Fn3680(m, b+1984)
	a = m.M
	if f2 == 0 {
		goto X
	}
	goto W
cm:
	on = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = oo
	Fn3806(m, b+7568, b+2912, 47120, 1096712)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = cu
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = op
	bu = base.I32_wrap_i64(cu)
	if bu != 33 {
		goto co
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = or
	Fn1896(m, b+4368, b+2896)
	a = m.M
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ot
	f9 = Fn3786(m, b+2880, 26696, 8)
	a = m.M
	be = base.F64_convert_i32_s(f9)
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = be
	if base.F64_eq(be, float64(0)) != 0 {
		goto cq
	}
	ou = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ov
	Fn279(m, b+5376, l2, b+2384)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[83]))
	gd = Fn3674(m, gb, 6)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, _consts[15]))
	bv = gd + ge
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bv))) = gc + 37
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = A
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = oH
	Fn280(m, b+7568, b+2368, l2, b+2352, b+2336, b+2320, b+2304, b+2288, b+2272, b+2256)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = oJ
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gg == 0 {
		goto cr
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = oN
	ar = b + 2240
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if as < 6 {
		goto al
	}
	if as&2147483519 == 67 {
		goto al
	}
	t8 = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.B2i32(as != 7)|base.B2i32(base.I32_trunc_sat_f64_u(t8) != 0) != 0 {
		at = ar
		goto cs
	}
al:
	at = b + 2224
cs:
	oO = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oP
	goto e
co:
	if bu == 6 {
		goto ct
	}
	d5 = float64(0)
cu:
	be = d5
	goto cp
ct:
	d5 = float64(1)
	goto cu
cq:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	bx = 72
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[11]))))
	au = bw * 12
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[12])))
	gh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[13])))
	if uint32(gh) <= uint32(T) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[12]))) = T + by
	gi = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(gi+int32(uint32(T)>>4)))) = uint8(bx)
	K = T
cw:
	U = P + K
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = K + 16
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	oS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = oT
	Fn3768(m, K, bz, b+2864)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = base.F64_convert_i32_u(K)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = B
	oU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	oV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cv
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = oU
	Fn1657(m, l6, b+2848, b+2832, b+2816, b+2800)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	oX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = oY
	gl = Fn3786(m, b+2784, 88832, 15)
	a = m.M
	if gl == 0 {
		goto cx
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = o0
	Fn2040(m, b+7568, b+2768)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = cx
	cy = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cw
	Fn1660(m, b+7568, b+2752, b+2736)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = cA
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = o1
	av = base.I32_wrap_i64(cA)
	if av < 6 {
		goto s
	}
	t9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if base.B2i32(av == 7)&base.B2i32(base.I32_trunc_sat_f64_u(t9) == 0) != 0 {
		goto s
	}
	if av|128 == 195 {
		goto s
	}
	cB = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = cC
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cC
	Fn1765(m, b+7568, b+2720, b+2704)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = o5
cy:
	cD = 4680842551035428864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cE
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = o9
	Fn1710(m, b+7568, b+2688, b+2672)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cF
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = pa
	aw = base.I32_wrap_i64(cF)
	if aw < 6 {
		goto t
	}
	ua = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if base.B2i32(aw == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ua) == 0) != 0 {
		goto t
	}
	if aw|128 == 195 {
		goto t
	}
	cG = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = cH
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cH
	Fn1765(m, b+7568, b+2656, b+2640)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = pe
cz:
	cI = 4680844750058684416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = cJ
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cJ
	Fn1710(m, b+7568, b+2624, b+2608)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = pk
cA:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if ax < 6 {
		goto u
	}
	ub = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if base.B2i32(ax == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ub) == 0) != 0 {
		goto u
	}
	if ax|128 == 195 {
		goto u
	}
	cK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = cL
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = po
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cL
	Fn1765(m, b+7568, b+2592, b+2576)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = pq
cB:
	cM = 4680837053477289984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cN
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = pu
	Fn1710(m, b+7568, b+2560, b+2544)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = cO
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = pv
	ay = base.I32_wrap_i64(cO)
	if ay < 6 {
		goto v
	}
	uc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if base.B2i32(ay == 7)&base.B2i32(base.I32_trunc_sat_f64_u(uc) == 0) != 0 {
		goto v
	}
	if ay|128 == 195 {
		goto v
	}
	cP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = cP
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = cQ
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cQ
	Fn1765(m, b+7568, b+2528, b+2512)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = pz
cC:
	cR = 4680845299814498304
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = cS
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cS
	Fn1710(m, b+7568, b+2496, b+2480)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = cU
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = g
	Fn1509(m, b+4128, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = pF
	Fn3692(m, b+2400)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oR
	goto e
cv:
	gj = Fn3696(m, by, bx)
	a = m.M
	K = gj
	goto cw
cx:
	pl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = pm
	goto cA
s:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = o7
	goto cy
t:
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = pg
	goto cz
u:
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ps
	goto cB
v:
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = pB
	goto cC
bs:
	if aX == 0 {
		goto Z
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pW
	gE = Fn3680(m, b+1840)
	a = m.M
	if gE != 0 {
		J = I
		goto i
	}
	goto Z
aa:
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = p8
	Fn1974(m, b+7568, b+1744, b+1728)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = qa
	goto bt
l:
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = qx
	Fn1593(m, b+7568, b+1584, b+1568)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qz
	goto ab
bu:
	if I != 1 {
		goto l
	}
	if a0 != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 1
	ug = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	uh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_add(ug, uh)
	goto ab
bQ:
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qI
	goto e
aT:
	q2 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = q3
	goto a2
j:
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = qX
	goto a1
N:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 195
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(l7))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if c7 != c6 {
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 0
am:
	rm = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = rr
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[83]))
	bF = Fn3674(m, bD, 6)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, _consts[15]))
	bG = bF + h0
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bG))) = bE + 38
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = base.F64_convert_i32_u(bF)
	h1 = 0
	h2 = Fn3674(m, h1, 6)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, _consts[15]))
	bH = h2 + h3
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(bH))) = bE + 37
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = j
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = j
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = rB
	Fn280(m, b+5440, b+1184, l2, b+1168, b+1152, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto a5
a3:
	if c5 == 0 {
		goto O
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ra
	hW = Fn3680(m, b+1312)
	a = m.M
	if hW == 0 {
		goto O
	}
	goto N
cD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 2
	um = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	bC = base.B2i32(c7 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(um) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(bC)
	if bC != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ag
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+496)))
	un = *(*float64)(unsafe.Add(a, uint32(h)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = un
	c9 = 4680783177407528960
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = c9
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = c8
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = da
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = rd
	Fn2486(m, b+5344, b+1296, b+1280, b+1264)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if aG < 6 {
		goto w
	}
	uo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(uo) == 0) != 0 {
		goto w
	}
	if aG|128 == 195 {
		goto w
	}
	db = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = db
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = rf
	dc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = db
	Fn1765(m, b+5328, b+1248, b+1232)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
cE:
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = dd
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = rj
	de = 4676902451117293568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dd
	Fn1710(m, l7, b+1216, b+1200)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	rk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = rl
	goto am
w:
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = rh
	goto cE
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 2
	up = *(*float64)(unsafe.Add(a, uint32(l9)))
	bI = base.B2i32(dg != 7) | base.B2i32(base.I32_trunc_sat_f64_u(up) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.F64_convert_i32_u(bI)
	if bI != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ag
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(h)+432)))
	uq = *(*float64)(unsafe.Add(a, uint32(h)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = uq
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = rE
	Fn2464(m, b+5344, b+1056, b+1040, b+1024)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(di+-1) {
		goto cF
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) == 1 {
		goto an
	}
x:
	k1 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if k1 != 72 {
		goto cG
	}
	uD = *(*float64)(unsafe.Add(a, uint32(l6)))
	k2 = *(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(uD))+12))
	if k2 == 0 {
		goto cH
	}
	tn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = to
	Fn3806(m, b+7568, b+128, 88560, 1096136)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	tp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ts
	Fn2464(m, b+5312, b+112, b+96, b+80)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
cI:
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = tz
cJ:
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = tL
	goto P
an:
	rH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = rI
	Fn3806(m, b+5328, b+992, 87736, 1093976)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if dj != 0 {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 0
ao:
	r1 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = r6
	Fn3806(m, b+7568, b+848, 87736, 1095416)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = a3
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = r7
	if a3 == 0 {
		goto h
	}
	if a3 != 7 {
		goto cL
	}
	us = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.I32_trunc_sat_f64_u(us) == 0 {
		goto h
	}
cL:
	if i == 67 {
		goto cM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = d
	if uint64(d+-1) < 2 {
		goto cN
	}
	if d == 0 {
		goto c
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = r9
	iN = Fn3680(m, b+832)
	a = m.M
	if iN != 0 {
		goto y
	}
c:
	si = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = sj
	Fn3806(m, b+7568, b+736, 87736, 1095632)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ds
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = sk
	aH = base.I32_wrap_i64(ds)
	if aH < 6 {
		goto z
	}
	ut = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if base.B2i32(aH == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ut) == 0) != 0 {
		goto z
	}
	if aH|128 == 195 {
		goto z
	}
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = dt
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = sm
	du = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	Fn1765(m, b+5216, b+720, b+704)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
cO:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = dv
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dw
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = sq
	Fn1710(m, b+7568, b+688, b+672)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = dy
	uu = *(*float64)(unsafe.Add(a, uint32(h)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = uu
	dz = 4680783177407528960
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = dz
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = dA
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(h)+496)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dA
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = sr
	Fn2486(m, b+5168, b+656, b+640, b+624)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if aI < 6 {
		goto A
	}
	uv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	if base.B2i32(aI == 7)&base.B2i32(base.I32_trunc_sat_f64_u(uv) == 0) != 0 {
		goto A
	}
	if aI|128 == 195 {
		goto A
	}
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = dC
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = st
	dD = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dC
	Fn1765(m, b+5152, b+608, b+592)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
cP:
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = dE
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sx
	dF = 4676902451117293568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dE
	Fn1710(m, b+5248, b+576, b+560)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if sy != 1 {
		goto B
	}
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if sz != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 1
	uw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	ux = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_add(uw, ux)
	bO = 1
cQ:
	if bO == 0 {
		goto ap
	}
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if sF != 1 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 1
	uy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	uz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.F64_add(uy, uz)
cR:
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sP
	Fn275(m, l7, l2, b+480, b+464)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = sR
	dH = 2
	bP = 0
	bQ = Fn3786(m, b+448, bP, bP)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = dH
	if bQ != 0 {
		goto cS
	}
	bh = float64(1)
cT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = bh
	if bQ != 0 {
		ah = bh
		goto cU
	}
	if i != 67 {
		goto cV
	}
	k = base.I32_trunc_sat_f64_u(e)
	jx = *(*int32)(unsafe.Add(a, _consts[138]))
	if jx != k {
		goto cW
	}
	jy = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = jy
cW:
	jz = *(*int32)(unsafe.Add(a, _consts[140]))
	if jz != k {
		goto cX
	}
	jA = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = jA
cX:
	jB = *(*int32)(unsafe.Add(a, _consts[142]))
	if jB != k {
		goto cY
	}
	jC = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = jC
cY:
	jD = *(*int32)(unsafe.Add(a, _consts[144]))
	if jD != k {
		goto cZ
	}
	jE = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = jE
cZ:
	jF = *(*int32)(unsafe.Add(a, _consts[146]))
	if jF != k {
		goto c0
	}
	jG = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = jG
c0:
	jH = *(*int32)(unsafe.Add(a, _consts[148]))
	if jH != k {
		goto c1
	}
	jI = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = jI
c1:
	jJ = *(*int32)(unsafe.Add(a, _consts[150]))
	if jJ != k {
		goto c2
	}
	jK = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = jK
c2:
	jL = *(*int32)(unsafe.Add(a, _consts[152]))
	if jL != k {
		goto c3
	}
	jM = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = jM
c3:
	bR = k
c4:
	bi = base.F64_convert_i32_u(base.B2i32(d != 7) | base.B2i32(bR != 0))
c5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = bi
	ah = bi
cU:
	el = float64(0)
	if base.F64_gt(ah, el)|base.F64_lt(ah, el) != 1 {
		af = dH
		em = ah
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ag
	sS = int64(*(*uint8)(unsafe.Add(a, uint32(h)+432)))
	uA = *(*float64)(unsafe.Add(a, uint32(h)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = uA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = sS
	if i != 67 {
		goto aq
	}
	u = base.I32_trunc_sat_f64_u(e)
	jN = *(*int32)(unsafe.Add(a, _consts[138]))
	if jN != u {
		goto c7
	}
	jO = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = jO
c7:
	jP = *(*int32)(unsafe.Add(a, _consts[140]))
	if jP != u {
		goto c8
	}
	jQ = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = jQ
c8:
	jR = *(*int32)(unsafe.Add(a, _consts[142]))
	if jR != u {
		goto c9
	}
	jS = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = jS
c9:
	jT = *(*int32)(unsafe.Add(a, _consts[144]))
	if jT != u {
		goto da
	}
	jU = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = jU
da:
	jV = *(*int32)(unsafe.Add(a, _consts[146]))
	if jV != u {
		goto db
	}
	jW = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = jW
db:
	jX = *(*int32)(unsafe.Add(a, _consts[148]))
	if jX != u {
		goto dc
	}
	jY = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = jY
dc:
	jZ = *(*int32)(unsafe.Add(a, _consts[150]))
	if jZ != u {
		goto dd
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = j0
dd:
	j1 = *(*int32)(unsafe.Add(a, _consts[152]))
	if j1 != u {
		goto aq
	}
	j2 = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = j2
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = ae
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = sV
	Fn2464(m, b+7568, b+432, b+416, b+400)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	uB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	af = sW
	em = uB
c6:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = af
	if 1 < uint64(af+-1) {
		goto de
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	eo = float64(0)
	if base.F64_gt(en, eo)|base.F64_lt(en, eo) == 1 {
		goto ar
	}
C:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = a5
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = s1
	if 1 < uint64(a5+-1) {
		goto df
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) == 1 {
		goto as
	}
D:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = a6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = s7
	if 1 < uint64(a6+-1) {
		goto dg
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	et = float64(0)
	if base.F64_gt(es, et)|base.F64_lt(es, et) == 1 {
		goto at
	}
E:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = a7
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = tf
	if 1 < uint64(a7+-1) {
		goto dh
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto au
	}
F:
	dO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l9))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dO
	goto x
cF:
	if di == 0 {
		goto x
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = rG
	h6 = Fn3680(m, b+1008)
	a = m.M
	if h6 == 0 {
		goto x
	}
	goto an
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 2
	ur = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	bJ = base.B2i32(dj != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ur) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = base.F64_convert_i32_u(bJ)
	if bJ != 1 {
		goto ao
	}
	if i != 67 {
		goto av
	}
	s = base.I32_trunc_sat_f64_u(e)
	h8 = *(*int32)(unsafe.Add(a, _consts[138]))
	if h8 != s {
		goto di
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = h9
di:
	ia = *(*int32)(unsafe.Add(a, _consts[140]))
	if ia != s {
		goto dj
	}
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = ib
dj:
	ic = *(*int32)(unsafe.Add(a, _consts[142]))
	if ic != s {
		goto dk
	}
	id = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = id
dk:
	ie = *(*int32)(unsafe.Add(a, _consts[144]))
	if ie != s {
		goto dl
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = ig
dl:
	ih = *(*int32)(unsafe.Add(a, _consts[146]))
	if ih != s {
		goto dm
	}
	ii = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = ii
dm:
	ij = *(*int32)(unsafe.Add(a, _consts[148]))
	if ij != s {
		goto dn
	}
	ik = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = ik
dn:
	il = *(*int32)(unsafe.Add(a, _consts[150]))
	if il != s {
		goto do
	}
	im = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = im
do:
	in = *(*int32)(unsafe.Add(a, _consts[152]))
	if in != s {
		goto av
	}
	io = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = io
av:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = d
	if 1 < uint64(d+-1) {
		goto dp
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	ed = float64(0)
	if base.F64_gt(ec, ed)|base.F64_lt(ec, ed) == 1 {
		goto aw
	}
G:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = a2
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = rU
	if 1 < uint64(a2+-1) {
		goto dq
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) != 1 {
		goto H
	}
ax:
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = r0
	goto ao
aw:
	if i != 67 {
		goto ay
	}
	t = base.I32_trunc_sat_f64_u(e)
	iq = *(*int32)(unsafe.Add(a, _consts[138]))
	if iq != t {
		goto dr
	}
	ir = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = ir
dr:
	is = *(*int32)(unsafe.Add(a, _consts[140]))
	if is != t {
		goto ds
	}
	it = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = it
ds:
	iu = *(*int32)(unsafe.Add(a, _consts[142]))
	if iu != t {
		goto dt
	}
	iv = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = iv
dt:
	iw = *(*int32)(unsafe.Add(a, _consts[144]))
	if iw != t {
		goto du
	}
	ix = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = ix
du:
	iy = *(*int32)(unsafe.Add(a, _consts[146]))
	if iy != t {
		goto dv
	}
	iz = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = iz
dv:
	iA = *(*int32)(unsafe.Add(a, _consts[148]))
	if iA != t {
		goto dw
	}
	iB = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = iB
dw:
	iC = *(*int32)(unsafe.Add(a, _consts[150]))
	if iC != t {
		goto dx
	}
	iD = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = iD
dx:
	iE = *(*int32)(unsafe.Add(a, _consts[152]))
	if iE != t {
		goto ay
	}
	iF = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = iF
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = rL
	Fn3806(m, b+5264, b+960, 87736, 1094048)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = rP
	Fn3806(m, b+5232, b+944, 87736, 1094120)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if dl != 1 {
		goto dy
	}
	V = base.B2i32(dk == 1) & base.F64_eq(ee, ef)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_s(V)
	goto G
dp:
	if d == 0 {
		goto G
	}
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = rK
	ip = Fn3680(m, b+976)
	a = m.M
	if ip == 0 {
		goto G
	}
	goto aw
dy:
	bK = base.I32_wrap_i64(dk)
	bL = base.I32_wrap_i64(dl)
	if bL&-129 != 67 {
		goto dz
	}
	if bK&-129 == 67 {
		rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = rQ
		rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
		*(*int64)(unsafe.Add(a, uint32(b)+928)) = rR
		rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = rS
		rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = rT
		iI = Fn3787(m, b+928, b+912)
		a = m.M
		V = iI
		goto I
	}
dz:
	if bL != bK {
		V = 0
		goto I
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(ee) == base.I32_trunc_sat_f64_u(ef))
	goto I
H:
	rX = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = rY
	Fn3806(m, b+7568, b+880, 87736, 1094192)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dm
	Fn271(m, b+5280, b, b+864)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto ax
dq:
	if a2 == 0 {
		goto H
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = rW
	iJ = Fn3680(m, b+896)
	a = m.M
	if iJ != 0 {
		goto ax
	}
	goto H
B:
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = sD
	Fn1974(m, b+7568, b+544, b+528)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = dG
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = sE
	bO = base.B2i32(dG == 1)
	goto cQ
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = 0
	goto B
y:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = sb
	Fn3806(m, b+7568, b+800, 87736, 1095488)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = do
	sc = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = sd
	Fn3806(m, b+5200, b+784, 87736, 1095560)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if dr != 1 {
		goto dA
	}
	if dq != 1 {
		goto c
	}
	if base.F64_eq(ej, ek) != 0 {
		goto h
	}
	goto c
cM:
	f = base.I32_trunc_sat_f64_u(e)
	iO = *(*int32)(unsafe.Add(a, _consts[138]))
	if iO != f {
		goto dB
	}
	iP = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = iP
dB:
	iQ = *(*int32)(unsafe.Add(a, _consts[140]))
	if iQ != f {
		goto dC
	}
	iR = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = iR
dC:
	iS = *(*int32)(unsafe.Add(a, _consts[142]))
	if iS != f {
		goto dD
	}
	iT = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = iT
dD:
	iU = *(*int32)(unsafe.Add(a, _consts[144]))
	if iU != f {
		goto dE
	}
	iV = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = iV
dE:
	iW = *(*int32)(unsafe.Add(a, _consts[146]))
	if iW != f {
		goto dF
	}
	iX = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = iX
dF:
	iY = *(*int32)(unsafe.Add(a, _consts[148]))
	if iY != f {
		goto dG
	}
	iZ = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = iZ
dG:
	i0 = *(*int32)(unsafe.Add(a, _consts[150]))
	if i0 != f {
		goto dH
	}
	i1 = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = i1
dH:
	i2 = *(*int32)(unsafe.Add(a, _consts[152]))
	if i2 != f {
		goto dI
	}
	i3 = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = i3
dI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = d
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = sa
	i4 = Fn3680(m, b+816)
	a = m.M
	if i4 == 0 {
		goto c
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[138]))
	if i5 != f {
		goto dJ
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = i6
dJ:
	i7 = *(*int32)(unsafe.Add(a, _consts[140]))
	if i7 != f {
		goto dK
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = i8
dK:
	i9 = *(*int32)(unsafe.Add(a, _consts[142]))
	if i9 != f {
		goto dL
	}
	ja = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = ja
dL:
	jb = *(*int32)(unsafe.Add(a, _consts[144]))
	if jb != f {
		goto dM
	}
	jc = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = jc
dM:
	jd = *(*int32)(unsafe.Add(a, _consts[146]))
	if jd != f {
		goto dN
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = je
dN:
	jf = *(*int32)(unsafe.Add(a, _consts[148]))
	if jf != f {
		goto dO
	}
	jg = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = jg
dO:
	jh = *(*int32)(unsafe.Add(a, _consts[150]))
	if jh != f {
		goto dP
	}
	ji = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = ji
dP:
	jj = *(*int32)(unsafe.Add(a, _consts[152]))
	if jj != f {
		goto dQ
	}
	jk = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = jk
dQ:
	goto y
cN:
	ei = float64(0)
	if base.F64_gt(e, ei)|base.F64_lt(e, ei) == 1 {
		goto y
	}
	goto c
dA:
	bM = base.I32_wrap_i64(dq)
	bN = base.I32_wrap_i64(dr)
	if bN&-129 != 67 {
		goto dR
	}
	if bM&-129 == 67 {
		goto dS
	}
dR:
	if bN != bM {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ej) == base.I32_trunc_sat_f64_u(ek) {
		goto h
	}
	goto c
dS:
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = sh
	jn = Fn3787(m, b+768, b+752)
	a = m.M
	if jn == 0 {
		goto c
	}
	goto h
z:
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = so
	goto cO
A:
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = sv
	goto cP
ap:
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sJ
	Fn1974(m, b+7568, b+512, b+496)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = sL
	goto cR
cS:
	bh = float64(0)
	goto cT
cV:
	if base.B2i32(d == 0) != 0 {
		bi = float64(0)
		goto c5
	}
	bR = base.I32_trunc_sat_f64_u(e)
	goto c4
ar:
	if i != 67 {
		goto az
	}
	v = base.I32_trunc_sat_f64_u(e)
	j5 = *(*int32)(unsafe.Add(a, _consts[138]))
	if j5 != v {
		goto dT
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = j6
dT:
	j7 = *(*int32)(unsafe.Add(a, _consts[140]))
	if j7 != v {
		goto dU
	}
	j8 = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = j8
dU:
	j9 = *(*int32)(unsafe.Add(a, _consts[142]))
	if j9 != v {
		goto dV
	}
	ka = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = ka
dV:
	kb = *(*int32)(unsafe.Add(a, _consts[144]))
	if kb != v {
		goto dW
	}
	kc = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = kc
dW:
	kd = *(*int32)(unsafe.Add(a, _consts[146]))
	if kd != v {
		goto dX
	}
	ke = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = ke
dX:
	kf = *(*int32)(unsafe.Add(a, _consts[148]))
	if kf != v {
		goto dY
	}
	kg = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = kg
dY:
	kh = *(*int32)(unsafe.Add(a, _consts[150]))
	if kh != v {
		goto dZ
	}
	ki = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = ki
dZ:
	kj = *(*int32)(unsafe.Add(a, _consts[152]))
	if kj != v {
		goto az
	}
	kk = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = kk
az:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sZ
	Fn3806(m, b+7568, b+368, 87736, 1095704)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = a4
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = s0
	if base.B2i32(a4 == 0) == 0 {
		goto d0
	}
	ep = float64(1)
d1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ep
	goto C
de:
	if af == 0 {
		goto C
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sY
	j4 = Fn3680(m, b+384)
	a = m.M
	if j4 == 0 {
		goto C
	}
	goto ar
d0:
	uC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	ep = base.F64_convert_i32_u(base.B2i32(a4 == 7) & base.B2i32(base.I32_trunc_sat_f64_u(uC) == 0))
	goto d1
as:
	if i != 67 {
		goto aA
	}
	w = base.I32_trunc_sat_f64_u(e)
	kn = *(*int32)(unsafe.Add(a, _consts[138]))
	if kn != w {
		goto d2
	}
	ko = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = ko
d2:
	kp = *(*int32)(unsafe.Add(a, _consts[140]))
	if kp != w {
		goto d3
	}
	kq = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = kq
d3:
	kr = *(*int32)(unsafe.Add(a, _consts[142]))
	if kr != w {
		goto d4
	}
	ks = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = ks
d4:
	kt = *(*int32)(unsafe.Add(a, _consts[144]))
	if kt != w {
		goto d5
	}
	ku = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = ku
d5:
	kv = *(*int32)(unsafe.Add(a, _consts[146]))
	if kv != w {
		goto d6
	}
	kw = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = kw
d6:
	kx = *(*int32)(unsafe.Add(a, _consts[148]))
	if kx != w {
		goto d7
	}
	ky = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = ky
d7:
	kz = *(*int32)(unsafe.Add(a, _consts[150]))
	if kz != w {
		goto d8
	}
	kA = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = kA
d8:
	kB = *(*int32)(unsafe.Add(a, _consts[152]))
	if kB != w {
		goto aA
	}
	kC = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = kC
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s4
	Fn3806(m, b+5136, b+336, 88288, 1095776)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = s6
	goto D
df:
	if a5 == 0 {
		goto D
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s3
	km = Fn3680(m, b+352)
	a = m.M
	if km == 0 {
		goto D
	}
	goto as
at:
	if i != 67 {
		goto aB
	}
	x = base.I32_trunc_sat_f64_u(e)
	kF = *(*int32)(unsafe.Add(a, _consts[138]))
	if kF != x {
		goto d9
	}
	kG = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = kG
d9:
	kH = *(*int32)(unsafe.Add(a, _consts[140]))
	if kH != x {
		goto ea
	}
	kI = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = kI
ea:
	kJ = *(*int32)(unsafe.Add(a, _consts[142]))
	if kJ != x {
		goto eb
	}
	kK = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = kK
eb:
	kL = *(*int32)(unsafe.Add(a, _consts[144]))
	if kL != x {
		goto ec
	}
	kM = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = kM
ec:
	kN = *(*int32)(unsafe.Add(a, _consts[146]))
	if kN != x {
		goto ed
	}
	kO = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = kO
ed:
	kP = *(*int32)(unsafe.Add(a, _consts[148]))
	if kP != x {
		goto ee
	}
	kQ = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = kQ
ee:
	kR = *(*int32)(unsafe.Add(a, _consts[150]))
	if kR != x {
		goto ef
	}
	kS = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = kS
ef:
	kT = *(*int32)(unsafe.Add(a, _consts[152]))
	if kT != x {
		goto aB
	}
	kU = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = kU
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ta
	Fn3806(m, b+5120, b+304, 88288, 1095848)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = tc
	Fn3806(m, b+5104, b+288, 88304, 1095920)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if 1 < uint64(dI+-1) {
		goto eg
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	ev = float64(0)
	aJ = base.F64_gt(eu, ev) | base.F64_lt(eu, ev) ^ 1
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.F64_convert_i32_u(aJ)
	goto E
dg:
	if a6 == 0 {
		goto E
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s9
	kE = Fn3680(m, b+320)
	a = m.M
	if kE == 0 {
		goto E
	}
	goto at
eg:
	if base.B2i32(dI == 0) != 0 {
		aJ = 1
		goto aC
	}
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = te
	kX = Fn3680(m, b+272)
	a = m.M
	aJ = base.B2i32(kX == 0)
	goto aC
au:
	ti = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tj
	Fn3806(m, b+7568, b+240, 88288, 1095992)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = dJ
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = tk
	if base.I32_wrap_i64(dJ) == 0 {
		goto a8
	}
	dK = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = dK
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = dL
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dL
	Fn1559(m, b+7568, b+224, 88304, b+208, 1096064, 1)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = dM
	goto F
dh:
	if a7 == 0 {
		goto F
	}
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = th
	kY = Fn3680(m, b+256)
	a = m.M
	if kY == 0 {
		goto F
	}
	goto au
cG:
	tA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tB
	Fn3806(m, b+5072, b+192, 88560, 1669040)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = tH
	Fn2464(m, b+7568, b+176, b+160, b+144)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = tJ
	goto cJ
cH:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	bT = 72
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<1)+uint32(_consts[11]))))
	aK = bS * 12
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13])))
	if uint32(k5) <= uint32(W) {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12]))) = W + bU
	k6 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(k6+int32(uint32(W)>>4)))) = uint8(bT)
	L = W
ei:
	X = aF + L
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = L + 16
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	tt = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = tu
	Fn3768(m, L, bV, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	dQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = base.F64_convert_i32_u(L)
	tv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	tw = *(*int64)(unsafe.Add(a, uint32(l6)))
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = tx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tv
	Fn1774(m, b+5312, b+48, b+32)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto cI
eh:
	k7 = Fn3696(m, bU, bT)
	a = m.M
	L = k7
	goto ei
a6:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var eQ, b, eR, eS, eT, eU, eV, eW, x, c, eX, aK, eY, eZ, e0, aL int32
	var aM, aN, e1, e2, e3, aO, e4, aP, aQ, aR, e5, aS, aT, aU, H, aV int32
	var e6, aW, aX, aY, e7, aZ, a0, e8, a1, a2, e9, fa, a3, a4, a5, fb int32
	var fc, a6, a7, a8, fd, a9, ba, I, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, fq, y, g, fr, fs, ft, bb, fu, fv, bc, fw, fx int32
	var fy, bd, fz, fA, fB, be, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, bf, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, z, gj, gk, bg, B, gl, gm, gn, gp, gq, bh, k, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, J, gB, gC, gD, gE, bi, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, K, gZ, g0, g1, g2, g3, g4, bj, bk, bl, g5, g6, g7, g8 int32
	var g9, bm, ha, hb, hc, hd, he, hf, hg, hh, bn, bo, hi, hj, bp, hk int32
	var hl, bq, hm, hn, ho, hp, hq, hr, hs, ht, hu, L, A, h, hv, hw int32
	var hx, br, hy, hz, hA, hB, hC, hD, hE, hF, bs, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var bt, h1, h2, h3, h4, h5, h6, bu, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik int32
	var d, il, im, bv, bw, bx, by, in, io, bz, bA, ip, iq, bB, bC, bD int64
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, N, iF int64
	var iG, iH, iI, iJ, iK, iL, bE, iM, iN, iO, iP, iQ, O, iR, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, i0, bF, bG, i1, i2, i3, i4, i5, bH, i6 int64
	var i7, i8, i9, ja, jb, jc, jd, je, P, jf, jg, jh, ji, jj, jk, jl int64
	var bI, jm, jn, jo, jp, jq, i, bJ, bK, bL, bM, jr, js, jt, ju, jv int64
	var jw, jx, jy, bN, jz, jA, jB, bO, jC, jD, bP, bQ, bR, jE, jF, jG int64
	var jH, jI, bS, jJ, jK, bT, bU, jL, jM, bV, bW, jN, jO, bX, bY, jP int64
	var jQ, bZ, b0, jR, jS, b1, jT, jU, Q, R, b2, b3, jV, jW, b4, b5 int64
	var b6, b7, jX, jY, jZ, j0, j1, j2, b8, j3, j4, b9, j5, j6, S, T int64
	var U, V, ca, cb, j7, j8, j9, ka, kb, kc, W, X, Y, Z, cc, cd int64
	var kd, ke, kf, kg, kh, ki, aa, ab, kj, kk, kl, km, ce, cf, kn, ko int64
	var kp, kq, kr, ks, kt, ku, C, kv, kw, cg, ch, ci, kx, ac, ky, kz int64
	var kA, ad, kB, kC, kD, kE, kF, kG, kH, kI, kJ, cj, ck, cl, kK, kL int64
	var kM, kN, kO, ae, af, cm, cn, co, kP, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, ag, kY, kZ, k0, k1, k2, ah, k3, k4, k5, k6, k7, ai, k8, k9 int64
	var la, cp, cq, cr, lb, lc, ld, le, lf, lg, lh, cs, ct, li, lj, lk int64
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, cu, D int64
	var lz, lA, lB, cv, lC, lD, cw, lE, lF, lG, lH, lI, lJ, lK, lL, l int64
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6 int64
	var l7, l8, cx, cy, l9, cz, ma, mb, mc, md, me, mf, mg, cA, mh, mi int64
	var mj, mk, ml, mm, mn, mo, cB, mp, mq, cC, cD, aj, ak, mr, ms, mt int64
	var mu, mv, mw, mx, my, mz, mA, mB, mC, al, am, an, ao, cE, cF, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT int64
	var mU, mV, mW, mX, mY, ap, mZ, m0, m1, m2, m3, m4, m5, aq, m6, m7 int64
	var m8, m9, na, cG, cH, cI, nb, cJ, nc, nd, ne, nf, ng, nh, ni, nj int64
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int64
	var nA, nB, nC, nD, nE, nF, nG, E, nH, nI, nJ, nK, nL, nM, nN, nO int64
	var nP, nQ, nR, nS, nT, nU, cK, cL, nV, nW, cM, nX, nY, nZ, n0, n1 int64
	var n2, n3, n4, n5, n6, n7, cN, n8, n9, oa, ob, oc, od, oe, of, og int64
	var cO, oh, oi, oj, cP, ok, ol, om, on, oo, op, oq, or, os, ot, ou int64
	var cQ, cR, ov, ow, ox, oy, oz, oA, cS, oB, cT, oC, oD, cU, oE, oF int64
	var oG, ar, oH, oI, oJ, oK, oL, oM, oN, cV, as, oO, cW, oP, oQ, oR int64
	var cX, cY, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5 int64
	var o6, o7, cZ, o8, o9, c0, pa, pb, c1, c2, c3, pc, pd, c4, c5, c6 int64
	var c7, pe, pf, c8, c9, da, pg, ph, db, pi, pj, dc, dd, de, df, pk int64
	var pl, pm, pn, dg, po, pp, at, dh, pq, pr, ps, pt, pu, pv, pw, px int64
	var di, dj, dk, dl, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, dm, dn int64
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, do, dp, dq, dr int64
	var pU, pV, pW, pX, pY, pZ, ds, dt, du, dv, p0, p1, p2, p3, p4, p5 int64
	var p6, p7, dw, p8, p9, dx, dy, dz, qa, qb, qc, qd, dA, qe, qf, dB int64
	var f, dC, F, qg, qh, qi, qj, qk, ql, qm, qn, dD, dE, dF, qo, qp int64
	var dG, dH, dI, dJ, qq, qr, qs, qt, qu, qv, dK, dL, dM, dN, qw, qx int64
	var qy, qz, qA, qB, dO, dP, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL int64
	var qM, qN, dQ, dR int64
	var e, qO, r, dS, au, dT, dU, qP, dV, s, dW, av, dX, qQ, n, dY float64
	var aw, dZ, d0, ax, d1, t, d2, ay, d3, qR, o, d4, az, d5, qS, p float64
	var d6, aA, d7, u, d8, aB, d9, v, ea, aC, eb, qT, q, ec, aD, ed float64
	var ee, qU, aE, qV, ef, eg, qW, qX, eh, qY, ei, ej, ek, el, em, qZ float64
	var q0, en, eo, ep, eq, er, es, et, eu, ev, q1, G, q2, ew, ex, j float64
	var q3, ey, ez, q4, eA, eB, eC, eD, eE, aF, eF, eG, eH, eI, q5, aG float64
	var aH, q6, aI, q7, q8, w, eJ, aJ, eK, q9, ra, rb, eL, rc, rd, eM float64
	var eN, eO, re, rf, eP, rg, rh, ri, rj, rk, rl float64
	_, _ = fh, gl
	eQ = m.G0
	b = eQ - 7504
	m.G0 = b
	if 33030144 <= uint32(b+5392) {
		goto A
	}
	eR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eR-(b+5392)) < 131073 {
		goto A
	}
	Fn1427(m, b+5392)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
A:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = im
	Fn3806(m, b+5360, b+4352, 150192, 1597040)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = bv
	Fn3806(m, b+7488, b+4336, 216112, 1597112)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = bx
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = io
	Fn3806(m, b+7488, b+4320, 211744, 1597184)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = bz
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = iq
	Fn3806(m, b+7488, b+4304, 90728, 1597256)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	c = x + l1
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	qO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = bD
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = ir
	Fn3806(m, b+5264, b+4288, 91560, 1597328)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = it
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK != 9 {
		goto af
	}
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = iv
	Fn1996(m, b+7488, b+4256)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ix
ag:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if iC == 1 {
		aL = b + 5360
		goto ah
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = iE
	Fn1523(m, b+7488, b+4240)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aL = b + 7488
ah:
	r = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aj:
	if aN&128 == 0 {
		goto ak
	}
	dU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = dU
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = N
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = iF
	Fn3806(m, b+7456, b+4224, 91560, 1567232)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = iL
	Fn401(m, b+7440, l1, b+4208, b+4192, b+4176)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	qP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = qP
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = bE
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = iQ
	Fn401(m, b+7440, l1, b+4160, b+4144, b+4128)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
al:
	m.G0 = b + 7504
	return
a:
	return
af:
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = iz
	Fn3806(m, b+7488, b+4272, 48512, 1597400)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = iB
	goto ag
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aM = 0
		goto am
	}
	dS = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), dS)), r)
	if base.F64_lt(au, float64(0)) != 0 {
		goto an
	}
	dT = au
ao:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dT))
am:
	aN = aM
	goto aj
an:
	dT = base.F64_add(au, dS)
	goto ao
ap:
	Fn3694(m, 42, 85048)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn3694(m, 42, 85048)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))))
	dV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = base.I64_extend_i32_u(aO) & 255
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if O == 1 {
		aP = b + 5296
		goto ar
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = iS
	Fn1523(m, b+7488, b+4112)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aP = b + 7488
ar:
	s = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
at:
	if aO&255 == 1 {
		n = dV
		goto au
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = iU
	Fn1523(m, b+7472, b+4096)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	qQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	n = qQ
au:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 2
	aU = aT & aR
	if aU != 0 {
		goto ax
	}
	d0 = float64(0)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))))
	ax = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = base.I64_extend_i32_u(H) & 255
	if aU == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = e
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))))
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[266])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.I64_extend_i32_u(aV) & 255
	if O == 1 {
		aW = b + 5296
		goto aA
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = iW
	Fn1523(m, b+7488, b+4048)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aW = b + 7488
aA:
	t = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aC:
	if H&255 == 1 {
		o = ax
		goto aD
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = iY
	Fn1523(m, b+7472, b+4032)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	qR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	o = qR
aD:
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aF:
	if aV&255 == 1 {
		p = d1
		goto aG
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = i0
	Fn1523(m, b+7456, b+4016)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	qS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	p = qS
aG:
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_s(a2 | a0&aY)
	if aK == 0 {
		goto aJ
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = bF
	bG = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bG
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bF
	Fn1777(m, b+5152, b+4000, b+3984, -1554927784)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if i3 == 1 {
		a3 = b + 5152
		goto aK
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = i5
	Fn1523(m, b+7488, b+3968)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	a3 = b + 7488
aK:
	u = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aM:
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_s(a5 | 128)
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bH
	Fn1559(m, b+5184, b+3952, 48512, b+3936, 1597472, 1)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	I = b + 5184
aN:
	jd = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = jd
	je = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = je
	ee = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = ee
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = P
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = jf
	Fn3806(m, b+7456, b+3920, 91560, 1567232)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jl
	Fn401(m, b+7440, l1, b+3904, b+3888, b+3872)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	qU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = qU
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bI
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = jq
	Fn401(m, b+7440, l1, b+3856, b+3840, b+3824)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	fh = base.B2i32(i == 0)
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(aE) != 0 {
		goto B
	}
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bJ
	bK = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = bJ
c:
	eh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	fV = base.B2i32(C == 0)
	if C == 0 {
		goto aO
	}
	if C != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(eh) != 0 {
		goto C
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 4648066659167240192
aP:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[267]))))
	qY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cg
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kx
	Fn2471(m, b+7488, b+2976, b+2960)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ac
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ky
	if 1 < uint64(ac+-1) {
		goto aQ
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) != 1 {
		goto l
	}
D:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ad
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = kB
	if 1 < uint64(ad+-1) {
		goto aR
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) != 1 {
		goto m
	}
n:
	if i == 0 {
		goto i
	}
	if i != 7 {
		goto aS
	}
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto i
	}
aS:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lt
	gg = Fn3786(m, b+2480, 209152, 8)
	a = m.M
	if gg != 0 {
		goto i
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = lv
	gh = Fn3786(m, b+2464, 218088, 9)
	a = m.M
	if gh != 0 {
		goto i
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lx
	gi = Fn3786(m, b+2448, 218104, 25)
	a = m.M
	if gi == 0 {
		goto b
	}
i:
	G = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	z = base.I32_wrap_i64(ly)
	switch z {
	case 0:
		goto aT
	default:
	case 2:
		goto aU
	case 7:
		goto aV
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	q2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = q2
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = D
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lB
	Fn2464(m, b+4768, b+2432, b+2416, b+2400)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	if 1 < uint64(cv+-1) {
		goto aW
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	ex = float64(0)
	if base.F64_gt(ew, ex)|base.F64_lt(ew, ex) == 1 {
		goto E
	}
F:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = mm
	Fn399(m, b+5296, l1, b+2160)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if J == 33 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	gB = base.B2i32(J == 6)
	if J == 6 {
		goto aY
	}
	eA = float64(0)
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = eA
	if gB == 0 {
		goto G
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mo
	Fn1927(m, b+4704, b+2144)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	if 1 < uint64(cB+-1) {
		goto a0
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) == 1 {
		goto H
	}
I:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = mU
	Fn2475(m, b+7488, b+2048, b+2032)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = mW
a1:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = mY
a2:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ap
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = mZ
	if 1 < uint64(ap+-1) {
		goto a3
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) == 1 {
		goto J
	}
b:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = nj
	gT = Fn3786(m, b+1680, 218088, 9)
	a = m.M
	if gT == 0 {
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gU != 7 {
		goto a4
	}
	q5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(q5) == 0 {
		goto K
	}
a4:
	nk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = nl
	Fn444(m, b+7488, b+1664)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = nt
	Fn434(m, b+7488, l1, b+1648, b+1632, b+1616, b+1600)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = nv
	Fn444(m, b+5360, b+1584)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	aG = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto a6
	}
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto L
	}
	E = 1
	aI = aH
M:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = E
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nH
	q7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if base.F64_ne(q7, float64(0)) != 0 {
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch g1 + -7 {
	case 0:
		goto a7
	default:
	case 2:
		goto a8
	}
a9:
	nM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nN
	Fn3806(m, b+7488, b+1472, 48512, 1599344)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = nP
ba:
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if nQ == 1 {
		bj = b + 5360
		goto bb
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = nS
	Fn1523(m, b+7488, b+1456)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	bj = b + 7488
bb:
	w = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bc
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bd:
	if bl&128 == 0 {
		goto e
	}
	nT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = nU
	Fn3806(m, b+7488, b+1440, 146088, 1599416)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = cL
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(l2))) = cL
be:
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g6 != 7 {
		goto bf
	}
	q9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(q9) == 0 {
		goto e
	}
bf:
	nV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = nW
	Fn3806(m, b+7488, b+1424, 86328, 1599488)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = cM
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = nX
	if cM != 1 {
		goto N
	}
	ra = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if base.F64_ne(ra, float64(13)) != 0 {
		goto N
	}
	nY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nZ
	Fn3806(m, b+5280, b+1408, 149152, 1599560)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if g9 == 7 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 4607182418800017408
bh:
	n0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = n5
	Fn442(m, b+7488, b, b+1392, b+1376, b+1360)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
p:
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eN = *(*float64)(unsafe.Add(a, uint32(l3)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR != 1 {
		goto bi
	}
	if cQ != 1 {
		goto g
	}
	if base.F64_ne(eM, eN) != 0 {
		goto g
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if A|128 != 195 {
		goto f
	}
	rg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	h = x + base.I32_trunc_sat_f64_u(rg)
	hv = *(*int32)(unsafe.Add(a, uint32(h)))
	switch hv + -8 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	case 3:
		goto bl
	case 17:
		goto bm
	}
f:
	qm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qn
	Fn3806(m, b+7488, b+224, 146088, 1602512)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dD
	Fn443(m, l4, l1, b+208)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if dF != 7 {
		goto O
	}
	rl = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(rl) != 0 {
		goto O
	}
	qo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qp
	Fn3806(m, b+7488, b+144, 146088, 1602584)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dG
	ic = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ic == 0 {
		goto aq
	}
	dI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = dI
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = dJ
	qq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qq
	Fn1559(m, b+7488, b+128, 146088, b+112, 1602656, 1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = qt
bn:
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qB
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = dO
	dP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = dP
	qC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qD = *(*int64)(unsafe.Add(a, uint32(l3)))
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dP
	qG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = qL
	Fn1214(m, b+7488, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
j:
	qM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qN
	Fn3806(m, b+7488, b, 146088, 1602872)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dR
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = dR
	goto al
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aQ = 0
		goto bo
	}
	dW = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), dW)), s)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bp
	}
	dX = av
bq:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dX))
bo:
	aR = aQ
	goto at
bp:
	dX = base.F64_add(av, dW)
	goto bq
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aS = 0
		goto br
	}
	dY = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), dY)), n)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto bs
	}
	dZ = aw
bt:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dZ))
br:
	aT = aS
	goto aw
bs:
	dZ = base.F64_add(aw, dY)
	goto bt
ax:
	d0 = float64(1)
	goto ay
k:
	kh = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kh
	ki = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ki
	Fn3806(m, b+7488, b+3200, 84560, 1597544)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aa
	Fn3806(m, b+5232, b+3184, 84576, 1597616)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = km
	Fn2480(m, b+5200, b+3168)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ce
	cf = 4686736757994029056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ce
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ku
	Fn3633(m, b+7488, b+3152, b+3136, b+3120, b+3104, b+3088)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto c
aJ:
	Fn3694(m, 42, 85048)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if O == 1 {
		a6 = b + 5296
		goto bu
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ja
	Fn1523(m, b+7488, b+4080)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	a6 = b + 7488
bu:
	v = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bv
	}
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bw:
	if H&255 == 1 {
		q = ax
		goto bx
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = jc
	Fn1523(m, b+7472, b+4064)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	qT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	q = qT
bx:
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_s(ba & a8)
	I = b + 5296
	goto aN
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aX = 0
		goto bA
	}
	d2 = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), d2)), t)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bB
	}
	d3 = ay
bC:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d3))
bA:
	aY = aX
	goto aC
bB:
	d3 = base.F64_add(ay, d2)
	goto bC
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aZ = 0
		goto bD
	}
	d4 = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), d4)), o)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bE
	}
	d5 = az
bF:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d5))
bD:
	a0 = aZ
	goto aF
bE:
	d5 = base.F64_add(az, d4)
	goto bF
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		a1 = 0
		goto bG
	}
	d6 = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), d6)), p)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto bH
	}
	d7 = aA
bI:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d7))
bG:
	a2 = a1
	goto aI
bH:
	d7 = base.F64_add(aA, d6)
	goto bI
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a4 = 0
		goto bJ
	}
	d8 = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), d8)), u)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto bK
	}
	d9 = aB
bL:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d9))
bJ:
	a5 = a4
	goto aM
bK:
	d9 = base.F64_add(aB, d8)
	goto bL
bv:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a7 = 0
		goto bM
	}
	ea = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), ea)), v)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto bN
	}
	eb = aC
bO:
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eb))
bM:
	a8 = a7
	goto bw
bN:
	eb = base.F64_add(aC, ea)
	goto bO
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		a9 = 0
		goto bP
	}
	ec = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ec)), q)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto bQ
	}
	ed = aD
bR:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ed))
bP:
	ba = a9
	goto bz
bQ:
	ed = base.F64_add(aD, ec)
	goto bR
B:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bL
	fi = Fn3786(m, b+3808, 209152, 8)
	a = m.M
	if fi != 0 {
		goto c
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = js
	fj = Fn3786(m, b+3792, 218088, 9)
	a = m.M
	if fj != 0 {
		goto c
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ju
	fk = Fn3786(m, b+3776, 218104, 25)
	a = m.M
	if fk != 0 {
		goto c
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jw
	fl = Fn3786(m, b+3760, 218136, 8)
	a = m.M
	if fl != 0 {
		goto c
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = jy
	fm = Fn3786(m, b+3744, 216128, 11)
	a = m.M
	if fm != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[269]))))
	qV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bN
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = jB
	Fn2471(m, b+5024, b+3728, b+3712)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if 1 < uint64(bO+-1) {
		goto bS
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	eg = float64(0)
	if base.F64_gt(ef, eg)|base.F64_lt(ef, eg) == 1 {
		goto c
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[269]))))
	qW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[270])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = qW
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bQ
	bR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bP
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bR
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = jG
	Fn2466(m, b+7488, b+3680, b+3664, b+3648)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if i&4294967167 != 67 {
		goto bT
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jI
	Fn2480(m, b+5168, b+3536)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if y|128 != 195 {
		goto d
	}
	qX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	g = x + base.I32_trunc_sat_f64_u(qX)
	fr = *(*int32)(unsafe.Add(a, uint32(g)))
	switch fr + -7 {
	case 0:
		goto bU
	case 1:
		goto bV
	case 2:
		goto bW
	default:
	case 4:
		goto bX
	}
d:
	j5 = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j5
	j6 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j6
	Fn3806(m, b+7488, b+3072, 84560, 1597832)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = S
	Fn3806(m, b+7488, b+3056, 84576, 1597904)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = V
	ca = 4686744454575423488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = ca
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = U
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ka
	Fn2469(m, b+7488, b+3040, b+3024, b+3008, b+2992)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto c
bS:
	if bO == 0 {
		goto P
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = jD
	fo = Fn3680(m, b+3696)
	a = m.M
	if fo != 0 {
		goto c
	}
	goto P
bT:
	kb = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kb
	kc = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kc
	Fn3806(m, b+7488, b+3632, 84560, 1597976)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = W
	Fn3806(m, b+7488, b+3616, 84576, 1598048)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = Z
	cc = 4686748852621934592
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = Y
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kg
	Fn2469(m, b+7488, b+3600, b+3584, b+3568, b+3552)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto c
bY:
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = b8
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j4
	b9 = 4686735108726587392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b8
	fJ = Fn3787(m, b+3232, b+3216)
	a = m.M
	if fJ != 0 {
		goto k
	}
	goto d
Q:
	jT = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jT
	jU = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jU
	Fn3806(m, b+7488, b+3392, 84560, 1597688)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Q
	Fn3806(m, b+7488, b+3376, 84576, 1597760)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = b2
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jW
	Fn2480(m, b+7488, b+3360)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = b5
	b6 = 4686740056528912384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = b7
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = b5
	Fn3633(m, b+7488, b+3344, b+3328, b+3312, b+3296, b+3280)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto c
bZ:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b0
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jS
	b1 = 4686735658482401280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = b0
	fE = Fn3787(m, b+3424, b+3408)
	a = m.M
	if fE == 0 {
		goto d
	}
	goto Q
b0:
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bY
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jQ
	bZ = 4686426420837089280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bY
	fD = Fn3787(m, b+3264, b+3248)
	a = m.M
	if fD == 0 {
		goto d
	}
	goto k
bU:
	if y != 195 {
		goto b1
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	be = fA
b2:
	if be != 102 {
		goto d
	}
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = bW
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = jO
	bX = 4686736208238215168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bW
	fC = Fn3787(m, b+3520, b+3504)
	a = m.M
	if fC != 0 {
		goto Q
	}
	goto d
bX:
	if y != 195 {
		goto b3
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bd = fx
b4:
	if bd != 105 {
		goto d
	}
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bU
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jM
	bV = 4686666114371944448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bU
	fz = Fn3787(m, b+3488, b+3472)
	a = m.M
	if fz != 0 {
		goto k
	}
	goto d
bW:
	if y != 195 {
		goto b5
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bc = fu
b6:
	if bc != 98 {
		goto d
	}
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = bS
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jK
	bT = 4686733459459145728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bS
	fw = Fn3787(m, b+3456, b+3440)
	a = m.M
	if fw != 0 {
		goto k
	}
	goto d
bV:
	if y != 195 {
		goto b7
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bb = fs
b8:
	switch bb&65535 + -98 {
	case 0:
		goto bZ
	default:
		goto d
	case 4:
		goto b0
	case 18:
		goto bY
	}
b7:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bb = ft
	goto b8
b5:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bc = fv
	goto b6
b3:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bd = fy
	goto b4
b1:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	be = fB
	goto b2
C:
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = kw
	goto aP
l:
	if fV == 0 {
		goto b9
	}
	ek = float64(1)
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ek
	goto D
aQ:
	if ac == 0 {
		goto l
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kA
	fX = Fn3680(m, b+2944)
	a = m.M
	if fX != 0 {
		goto D
	}
	goto l
b9:
	ek = base.F64_convert_i32_u(base.B2i32(C == 7) & base.B2i32(base.I32_trunc_sat_f64_u(eh) == 0))
	goto ca
m:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kF
	fZ = Fn3786(m, b+2912, 206512, 7)
	a = m.M
	if fZ != 0 {
		goto q
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kH
	f0 = Fn3786(m, b+2896, 216096, 9)
	a = m.M
	if f0 != 0 {
		goto q
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kJ
	f1 = Fn3786(m, b+2880, 101752, 6)
	a = m.M
	if f1 != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = e
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[267]))))
	qZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = qZ
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = ck
	cl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cj
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cl
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kM
	Fn2466(m, b+7488, b+2624, b+2608, b+2592)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kN
	kO = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kO
	Fn3806(m, b+7488, b+2576, 84560, 1598120)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ae
	Fn3806(m, b+7488, b+2560, 84576, 1598192)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	q0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = q0
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = cm
	cn = 4686753525546352640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cm
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kT
	Fn2469(m, b+7488, b+2544, b+2528, b+2512, b+2496)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = kV
	goto n
aR:
	if ad == 0 {
		goto m
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kD
	fY = Fn3680(m, b+2928)
	a = m.M
	if fY != 0 {
		goto n
	}
	goto m
q:
	if i != 0 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 0
R:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = ag
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = kY
	if 1 < uint64(ag+-1) {
		goto cc
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	ep = float64(0)
	if base.F64_gt(eo, ep)|base.F64_lt(eo, ep) == 1 {
		goto S
	}
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ah
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = k3
	if 1 < uint64(ah+-1) {
		goto cd
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	es = float64(0)
	if base.F64_gt(er, es)|base.F64_lt(er, es) == 1 {
		goto T
	}
s:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = ai
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = k8
	if 1 < uint64(ai+-1) {
		goto ce
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto U
	}
t:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = lr
	goto n
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 2
	bf = base.B2i32(i != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.F64_convert_i32_u(bf)
	if bf != 1 {
		goto R
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = kX
	f6 = Fn3786(m, b+2864, 209152, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 2
	if f6 != 0 {
		goto cf
	}
	en = float64(1)
cg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = en
	goto R
cf:
	en = float64(0)
	goto cg
S:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = k2
	f8 = Fn3786(m, b+2832, 218088, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = 2
	if f8 != 0 {
		goto ch
	}
	eq = float64(1)
ci:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = eq
	goto r
cc:
	if ag == 0 {
		goto r
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = k0
	f7 = Fn3680(m, b+2848)
	a = m.M
	if f7 == 0 {
		goto r
	}
	goto S
ch:
	eq = float64(0)
	goto ci
T:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = k7
	ga = Fn3786(m, b+2800, 218104, 25)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 2
	if ga != 0 {
		goto cj
	}
	et = float64(1)
ck:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = et
	goto s
cd:
	if ah == 0 {
		goto s
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = k5
	f9 = Fn3680(m, b+2816)
	a = m.M
	if f9 == 0 {
		goto s
	}
	goto T
cj:
	et = float64(0)
	goto ck
U:
	q1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[268])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = q1
	cp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = cp
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = cq
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[267]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cr
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cq
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ld
	Fn2466(m, b+7488, b+2768, b+2752, b+2736)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = le
	lf = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = lf
	Fn3806(m, b+5120, b+2720, 84560, 1598264)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = lh
	Fn3806(m, b+5104, b+2704, 84576, 1598336)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cs = 4686757373837049856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ct
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ln
	Fn2469(m, b+7488, b+2688, b+2672, b+2656, b+2640)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = lp
	goto t
ce:
	if ai == 0 {
		goto t
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = la
	gb = Fn3680(m, b+2784)
	a = m.M
	if gb == 0 {
		goto t
	}
	goto U
aU:
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto b
	}
	goto o
aV:
	if base.I32_trunc_sat_f64_u(G) != 0 {
		goto o
	}
	goto b
aT:
	if base.I32_trunc_sat_f64_u(G) != 0 {
		goto o
	}
	goto b
E:
	bg = base.I32_trunc_sat_f64_u(G)
	B = x + bg
	gl = base.B2i32(z != 72)
	j = float64(0)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = j
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cw
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = lE
	if z != 72 {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 1
	gm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(gm)
cn:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if lH != 1 {
		goto co
	}
	q3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if base.F64_lt(j, q3) != 0 {
		goto V
	}
	goto b
aW:
	if cv == 0 {
		goto F
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = lD
	gk = Fn3680(m, b+2384)
	a = m.M
	if gk == 0 {
		goto F
	}
	goto E
cm:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = lG
	Fn2465(m, b+5248, b+2368)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto cn
V:
	if z != 72 {
		goto cp
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto W
	}
	k = base.I32_trunc_sat_f64_u(j)
cq:
	if 2147483646 < uint32(k) {
		goto X
	}
	if base.F64_ne(j, base.F64_convert_i32_u(k)) != 0 {
		goto X
	}
	gr = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(gr) <= uint32(k) {
		goto u
	}
	gs = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(gs) <= uint32(k) {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(x+gt+k<<3)))
	if l == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(l) {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = l
v:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = cy
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = l9
	if base.I32_wrap_i64(cy) != 0 {
		goto cs
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_convert_i32_u(bg)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cz
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ma
	Fn2157(m, b+5216, b+2224, k)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
cs:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = mc
w:
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mg
	Fn425(m, b+7488, l1, b+2208, b+2192)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	if 1 < uint64(cA+-1) {
		goto ct
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	ez = float64(0)
	if base.F64_gt(ey, ez)|base.F64_lt(ey, ez) == 1 {
		goto Y
	}
	goto b
co:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = lL
	gp = Fn3800(m, b+2352, b+2336)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp != -1 {
		goto b
	}
	goto V
u:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = cx
	goto v
cp:
	if z&-129 != 67 {
		goto cu
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lV
	Fn1679(m, b+7488, b+2288, b+2272)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = lX
	goto w
W:
	if base.F64_gt(j, float64(0)) != 0 {
		goto cv
	}
	bh = 0
cw:
	k = bh
	goto cq
cv:
	bh = -1
	goto cw
X:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lP
	Fn2471(m, b+7488, b+2256, b+2240)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = lR
	goto w
cr:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto v
cu:
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l6
	Fn2471(m, b+7488, b+2320, b+2304)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = l8
	goto w
Y:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = mk
	q4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	j = base.F64_add(q4, float64(1))
	goto cl
ct:
	if cA == 0 {
		goto b
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mi
	gz = Fn3680(m, b+2176)
	a = m.M
	if gz == 0 {
		goto b
	}
	goto Y
cx:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = mI
	Fn3806(m, b+5072, b+1984, 84024, 1697552)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = mO
	Fn2464(m, b+7488, b+1968, b+1952, b+1936)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = mQ
	goto a2
G:
	mB = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mB
	mC = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mC
	Fn3806(m, b+7488, b+1776, 84560, 1598768)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = al
	Fn3806(m, b+7488, b+1760, 84576, 1598840)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = ao
	cE = 4686771117732397056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = an
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mG
	Fn2469(m, b+7488, b+1744, b+1728, b+1712, b+1696)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto b
aX:
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = my
	Fn1896(m, b+4720, b+2016)
	a = m.M
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mA
	bi = Fn3786(m, b+2000, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_s(bi)
	if bi != 0 {
		goto cx
	}
	goto G
aY:
	eA = float64(1)
	goto aZ
H:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cC
	Fn3806(m, b+7488, b+2112, 84024, 1598552)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aj
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = mu
	Fn2464(m, b+7488, b+2096, b+2080, b+2064)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = mw
	goto a1
a0:
	if cB == 0 {
		goto I
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = mq
	gC = Fn3680(m, b+2128)
	a = m.M
	if gC == 0 {
		goto I
	}
	goto H
J:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = m3
	Fn2485(m, b+5088, b+1904)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	aF = float64(0)
cy:
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = m5
	Fn3806(m, b+7488, b+1888, 5512, 1598624)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aq
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = m6
	if 1 < uint64(aq+-1) {
		goto cz
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) != 1 {
		goto x
	}
	goto b
a3:
	if ap == 0 {
		goto b
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = m1
	gL = Fn3680(m, b+1920)
	a = m.M
	if gL == 0 {
		goto b
	}
	goto J
x:
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = na
	Fn3806(m, b+7488, b+1856, 3152, 1598696)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = aF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = cH
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cG
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nb
	Fn425(m, b+7488, l1, b+1840, b+1824)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	if 1 < uint64(cJ+-1) {
		goto cA
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) == 1 {
		goto Z
	}
	goto b
cz:
	if aq == 0 {
		goto x
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = m8
	gO = Fn3680(m, b+1872)
	a = m.M
	if gO != 0 {
		goto b
	}
	goto x
Z:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = nf
	Fn2485(m, b+7488, b+1792)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = nh
	aF = base.F64_add(aF, float64(1))
	goto cy
cA:
	if cJ == 0 {
		goto b
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = nd
	gR = Fn3680(m, b+1808)
	a = m.M
	if gR == 0 {
		goto b
	}
	goto Z
K:
	nw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nD
	Fn434(m, b+5360, l1, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto a5
aa:
	E = 1
	aI = float64(0)
	goto M
L:
	Fn407(m, b+7488, l1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = e
	nG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3488)))
	q6 = *(*float64)(unsafe.Add(a, uint32(c)+3480))
	E = nG
	aI = q6
	goto M
a6:
	if K&255 == 0 {
		goto aa
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = nF
	gZ = Fn3680(m, b+1504)
	a = m.M
	if gZ == 0 {
		goto aa
	}
	goto L
a7:
	q8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(q8) == 0 {
		goto e
	}
	goto a9
a8:
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = nJ
	Fn1996(m, b+7488, b+1488)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = nL
	goto ba
bc:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bk = 0
		goto cB
	}
	eJ = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), eJ)), w)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto cC
	}
	eK = aJ
cD:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eK))
cB:
	bl = bk
	goto bd
cC:
	eK = base.F64_add(aJ, eJ)
	goto cD
ab:
	o6 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = o7
	goto be
N:
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n7
	Fn3806(m, b+7488, b+1344, 86328, 1599920)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cN
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = n8
	if cN != 1 {
		goto ac
	}
	rc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if base.F64_ne(rc, float64(19)) != 0 {
		goto ac
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = oe
	Fn442(m, b+7488, b, b+1328, b+1312, b+1296)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto p
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 2
	rb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bm = base.I32_trunc_sat_f64_u(rb)
	if bm != 0 {
		goto cE
	}
	eL = float64(0)
cF:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = eL
	if bm == 0 {
		goto p
	}
	goto bh
cE:
	eL = float64(1)
	goto cF
ac:
	of = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = of
	og = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = og
	Fn3806(m, b+7488, b+1280, 146088, 1599992)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cO
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = oh
	if base.I32_wrap_i64(cO) != 7 {
		goto cG
	}
	rd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.I32_trunc_sat_f64_u(rd) == 0 {
		goto p
	}
cG:
	oi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = oj
	Fn3806(m, b+7488, b+1264, 146088, 1600064)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cP
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ok
	if base.I32_wrap_i64(cP) == 0 {
		goto cH
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oo
	Fn1559(m, b+7488, b+1248, 5712, b+1232, 1600136, 1)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = os
	Fn3806(m, b+7488, b+1216, 146088, 1600208)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ou
	L = b + 5248
	goto ab
cH:
	Fn3694(m, 42, 85048)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	oz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = oA
	Fn3806(m, b+7488, b+1168, 149136, 1600280)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = cS
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = oB
	if base.I32_wrap_i64(cS) != 7 {
		goto y
	}
	eO = *(*float64)(unsafe.Add(a, uint32(l3)))
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bp = base.I32_wrap_i64(cT)
cI:
	re = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if base.I32_trunc_sat_f64_u(re) != 0 {
		goto y
	}
	oC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = oD
	Fn3806(m, b+7488, b+1152, 5712, 1600352)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cU
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = oE
	if base.I32_wrap_i64(cU) != 7 {
		goto cJ
	}
	rf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if base.I32_trunc_sat_f64_u(rf) == 0 {
		goto e
	}
cJ:
	oF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = oG
	Fn3806(m, b+7488, b+1136, 5712, 1600424)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ar
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = oH
	eP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if ar != 1 {
		goto cK
	}
	if cT != 1 {
		goto h
	}
	if base.F64_ne(eP, eO) != 0 {
		goto h
	}
	goto e
bi:
	bn = base.I32_wrap_i64(cQ)
	bo = base.I32_wrap_i64(cR)
	if bo&-129 != 67 {
		goto cL
	}
	if bn&-129 == 67 {
		goto cM
	}
cL:
	if bo != bn {
		goto g
	}
	if base.I32_trunc_sat_f64_u(eM) != base.I32_trunc_sat_f64_u(eN) {
		goto g
	}
	goto e
cM:
	ov = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = oy
	hi = Fn3787(m, b+1200, b+1184)
	a = m.M
	if hi != 0 {
		goto e
	}
	goto g
y:
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = oR
	Fn3806(m, b+7488, b+1056, 149136, 1600568)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cX
	oS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = oT
	Fn3806(m, b+7488, b+1040, 5712, 1600640)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = oV
	hr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if hr == 0 {
		goto cN
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = oZ
	Fn1559(m, b+7488, b+1024, 5712, b+1008, 1600712, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = o3
	Fn3806(m, b+7488, b+992, 149136, 1600784)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = o5
	L = b + 5360
	goto ab
h:
	oM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = oN
	Fn3806(m, b+7488, b+1088, 5712, 1600496)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cV
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(l2))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = as
	oO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = oO
	Fn3806(m, b+7488, b+1072, 149136, 1600280)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = cW
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = oP
	if base.I32_wrap_i64(cW) == 7 {
		goto cI
	}
	goto y
cK:
	bq = base.I32_wrap_i64(ar)
	if bq&-129 != 67 {
		goto cO
	}
	if bp&-129 == 67 {
		goto cP
	}
cO:
	if bq != bp {
		goto h
	}
	if base.I32_trunc_sat_f64_u(eP) != base.I32_trunc_sat_f64_u(eO) {
		goto h
	}
	goto e
cP:
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = oL
	hm = Fn3787(m, b+1120, b+1104)
	a = m.M
	if hm != 0 {
		goto e
	}
	goto h
cN:
	Fn3694(m, 42, 85048)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if A != 195 {
		goto cQ
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bu = h5
cR:
	if bu != 116 {
		goto f
	}
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = dA
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qf
	dB = 4686735108726587392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	h7 = Fn3787(m, b+912, b+896)
	a = m.M
	if h7 == 0 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = f
	dC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = f
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = f
	qg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ql
	Fn1214(m, b+7488, b+880, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto j
bl:
	if A != 195 {
		goto cS
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bt = hZ
cT:
	if bt != 105 {
		goto f
	}
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = dw
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = p9
	dx = 4686666114371944448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dw
	h1 = Fn3787(m, b+976, b+960)
	a = m.M
	if h1 == 0 {
		goto f
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h2 == 0 {
		goto cU
	}
	dy = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = dy
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = dz
	qa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qa
	Fn1559(m, b+7488, b+944, 149152, b+928, 1602440, 1)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = qd
	goto j
cV:
	Fn3694(m, 42, 85048)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ds = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ds
	dt = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dt
	du = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = du
	dv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dv
	p0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ds
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dv
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p7
	Fn1214(m, b+7488, b+320, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto j
ae:
	pS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = pT
	Fn3806(m, b+7488, b+432, 149136, 1601216)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = do
	if c3 == 0 {
		goto cV
	}
	dq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = dq
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = dr
	pU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	pV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = pU
	Fn1559(m, b+7488, b+416, 149136, b+400, 1601288, 1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pZ
	Fn444(m, b+5360, b+384)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto ad
cW:
	Fn3694(m, 42, 85048)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn3694(m, 42, 85048)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	Fn3694(m, 42, 85048)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if A != 195 {
		goto cZ
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bs = hE
c0:
	if bs != 117 {
		goto f
	}
	da = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = da
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ph
	db = 4686734009214959616
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	hG = Fn3787(m, b+784, b+768)
	a = m.M
	if hG == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	pi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = pj
	Fn3806(m, b+7488, b+752, 146088, 1602008)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dc
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hI == 0 {
		goto cX
	}
	de = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = de
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = df
	pk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	pl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = pk
	Fn1559(m, b+7488, b+736, 146088, b+720, 1602080, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = pn
c1:
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))))
	if dg != 7 {
		goto c2
	}
	ri = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.I32_trunc_sat_f64_u(ri) == 0 {
		goto c3
	}
c2:
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pp
	Fn3806(m, b+7488, b+704, 147936, 1602152)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = at
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dh
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l2))) = dh
	if base.I32_wrap_i64(at) != 7 {
		goto c4
	}
	rj = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(rj) == 0 {
		goto z
	}
c4:
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pr
	Fn1162(m, b+4528, l1, b+688)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if hM != 7 {
		goto z
	}
	rk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if base.I32_trunc_sat_f64_u(rk) != 0 {
		goto z
	}
	ps = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pv
	Fn1559(m, b+7488, b+672, 146088, b+656, 1602224, 1)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = px
c3:
	di = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = di
	dj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = dj
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = dk
	dl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = dl
	py = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = di
	pA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	pB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = pA
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pF
	Fn1214(m, b+7488, b+592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto j
bk:
	if A != 195 {
		goto c5
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	br = hw
c6:
	if br != 98 {
		goto f
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = cZ
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o9
	c0 = 4686733459459145728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cZ
	hy = Fn3787(m, b+496, b+480)
	a = m.M
	if hy == 0 {
		goto f
	}
	pa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pb
	Fn3806(m, b+7488, b+464, 146088, 1601000)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c1
	Fn443(m, l4, l1, b+448)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if c3 != 7 {
		goto ae
	}
	rh = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(rh) != 0 {
		goto ae
	}
	pc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pd
	Fn3806(m, b+7488, b+368, 146088, 1601072)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c4
	hC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hC == 0 {
		goto cY
	}
	c6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = c6
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = c7
	pe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	pf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pe
	Fn1559(m, b+7488, b+352, 146088, b+336, 1601144, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c8
	goto ad
c5:
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	br = hx
	goto c6
cZ:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	bs = hF
	goto c0
z:
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pH
	Fn3806(m, b+7488, b+640, 149136, 1602296)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dn
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(l2))) = dn
	if dg == 0 {
		goto cW
	}
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pL
	Fn1559(m, b+7488, b+624, 149136, b+608, 1602368, 1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = pR
	goto c1
cS:
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	bt = h0
	goto cT
cU:
	Fn3694(m, 42, 85048)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	bu = h6
	goto cR
O:
	qu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qv
	Fn3806(m, b+7488, b+192, 149136, 1602728)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dK
	if dF == 0 {
		goto ap
	}
	dM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = dM
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = dN
	qw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	qx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qw
	Fn1559(m, b+7488, b+176, 149136, b+160, 1602800, 1)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = qz
	goto bn
}
func Fn1543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, aJ, o, v, W, p, aK, C, aL, aM, aN, aO, q, aP, D int64
	var aQ, aR, X, aS, aT, Y, aU, aV, Z, r, aa, aW, aX, I, J, aY int64
	var ab, aZ, a0, ac, s, ad, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, K, t, bi, i, bj, bk, bl, bm, ae int64
	var u, af, ag, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var L, by, bz, j, bA, d, bB, N, O, ah, bC, P, Q, ai, bD, bE float64
	var w, R, aj, ak, B, al, am, k, bF, bG, S, bH, l, an, bI float64
	var bJ, b, e, ao, c, x, bK, bL, ap, bM, y, bN, bO, aq, ar, as int32
	var E, n, at, au, bP, bQ, bR, av, bS, F, aw, bT, bU, bV, bW, bX int32
	var bY, bZ, ax, b0, b1, b2, b3, b4, b5, b6, ay, az, aA, z, g, aB int32
	var T, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, aC, ch, U, ci, cj int32
	var ck, aD, cl, aE, aF, aG, V, G, cm, cn, co, cp, A, cq, aH, H int32
	var aI int32
	f = 0
	L = float64(0)
	bJ = m.G0
	b = bJ - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = base.I32_trunc_sat_f64_u(by)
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
		d = L
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bN) < 7 {
		d = L
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int64)(unsafe.Add(a, uint32(e+bO)+48))
	if v == 0 {
		d = L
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
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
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
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bP) < 3 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bQ) < 3 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+bR)+16))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto B
	}
	O = base.F64_reinterpret_i64(p)
C:
	ah = float64(0)
	F = base.F64_gt(O, ah) | base.F64_lt(O, ah) ^ 1
l:
	if 11 < uint32(at) {
		goto q
	}
	if F == 0 {
		goto q
	}
	aw = e + base.I32_trunc_sat_f64_u(j)
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bT-bU+e+-4)))
	if bV <= -1 {
		goto D
	}
q:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn1681(m, b+352, b+64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
e:
	S = float64(0)
	K = 0
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ce) < 3 {
		i = K
		l = S
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cf) < 3 {
		i = K
		l = S
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cg)+16))
	if t == 0 {
		i = K
		l = S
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
	U = base.F64_gt(l, an) | base.F64_lt(l, an) ^ 1
r:
	if base.B2i32(n != 12)&base.B2i32(E != 0)&U != 1 {
		goto G
	}
	if n != 11 {
		goto H
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
I:
	if E != 1 {
		goto J
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
s:
	m.G0 = b + 400
	return
x:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK == 0 {
		o = f
		y = x
		j = float64(0)
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bL)))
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
		bM = *(*int32)(unsafe.Add(a, uint32(c)))
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
		bz = *(*float64)(unsafe.Add(a, uint32(b)+384))
		o = aJ
		y = bM
		j = bz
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
		bA = *(*float64)(unsafe.Add(a, uint32(b)+384))
		d = bA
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
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	goto e
t:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	Fn1679(m, b+320, b+176, b+160)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto m
D:
	Fn3694(m, 42, 5368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bX) < 3 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bY) < 3 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+bZ)+16))
	if q == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(q) {
		goto O
	}
	Q = base.F64_reinterpret_i64(q)
P:
	ai = float64(0)
	if base.F64_gt(Q, ai)|base.F64_lt(Q, ai) != 1 {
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
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	if 1 < uint64(C+-1) {
		goto Q
	}
	O = N
	goto C
S:
	N = base.F64_convert_i32_u(base.I32_wrap_i64(p))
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
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	N = bB
	C = aK
	goto u
R:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	bS = Fn3680(m, b+80)
	a = m.M
	F = base.B2i32(bS == 0)
	goto l
a:
	return
b:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Y = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Fn1759(m, b+336, b+256, b+240)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if b2 != 1 {
		goto T
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = bD
U:
	R = float64(0)
	if base.F64_gt(w, R)|base.F64_lt(w, R) != 1 {
		B = R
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
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b4) < 2 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(b5) {
		goto Z
	}
Y:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	k = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ge(k, am) == 0 {
		goto aa
	}
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn3771(m, ao, 2, b+208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	goto e
ab:
	if D == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	b0 = Fn3680(m, b+272)
	a = m.M
	if b0 != 0 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+384))
	P = bC
	D = aP
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	if 1 < uint64(D+-1) {
		goto ab
	}
	Q = P
	goto P
ac:
	P = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	D = int64(uint64(q)>>43) & 255
	goto ad
T:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	Fn1514(m, b+384, b+224)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+384))
	w = bE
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
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+b6)+8))
	if r == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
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
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	bF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	az = 1
	Fn3771(m, base.I32_trunc_sat_f64_u(bF), az, b+192)
	a = m.M
	if E == az {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn1759(m, b+384, b+112, b+96)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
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
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	T = aB + base.I32_trunc_sat_f64_u(j)
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(b7) <= uint32(z) {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(z) < uint32(b8) {
		goto ai
	}
ah:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(g))) = ac
g:
	bG = *(*float64)(unsafe.Add(a, uint32(b)+384))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bG
	goto m
v:
	if base.F64_gt(k, float64(0)) != 0 {
		goto aj
	}
	aA = 0
ak:
	z = aA
	goto ag
aj:
	aA = -1
	goto ak
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	Fn1759(m, b+384, b+144, b+128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto g
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aB+b9+z<<3)))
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
		Fn3675(m, g, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
E:
	if t&4398046511104 != 0 {
		aC = b + 384
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
		bH = *(*float64)(unsafe.Add(a, uint32(b)+384))
		i = bi
		l = bH
		goto f
	}
	i = int64(uint64(t)>>43) & 255
	l = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto f
F:
	if base.B2i32(i == 0) != 0 {
		U = 1
		goto r
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	ch = Fn3680(m, b+48)
	a = m.M
	U = base.B2i32(ch == 0)
	goto r
G:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	goto s
H:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ci) < 2 {
		goto al
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(cj) {
		goto am
	}
al:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
i:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	if ag == 1 {
		aE = b + 320
		goto an
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	Fn1523(m, b+384, b+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aE = b + 384
an:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	bI = *(*float64)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(bI, float64(-1))
	goto I
am:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int64)(unsafe.Add(a, uint32(e+ck)+8))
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
		aD = b + 384
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
J:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[271])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[11]))))
	V = aF * 12
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	cm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	if uint32(cm) <= uint32(G) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12]))) = G + aG
	cn = *(*int32)(unsafe.Add(a, _consts[14]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(G)>>4)))) = uint8(co)
	A = G
ap:
	cq = 0
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	H = aH + A
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aI = A + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aH+aI, int32(0), int32(32))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn3771(m, A, 0, b+16)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Fn3771(m, A, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	goto s
ao:
	cp = Fn3696(m, aG, 72)
	a = m.M
	A = cp
	goto ap
}
func Fn1681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, c9, ah, da, db, ba, ay, x, dc, y, K, bb, bc, bd, dd int64
	var be, z, bf, bg, bh, de, df, dg, dh, A, di, ai, dj, dk, bi, bj int64
	var bk, aj, dl, dm, bl, bm, ak, dn, do, dp, dq, bn, dr, ds, bo, dt int64
	var du, L, N, dv, dw, bp, B, bq, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, br, bs, bt, az, dH, bu, C, bv, bw, dI, dJ, dK, dL, bx int64
	var D, by, bz, E, bA, bB, dM, dN, dO, dP, bC, F, bD, bE, dQ, dR int64
	var dS, dT, bF, G, bG, bH, dU, dV, dW, dX, dY, dZ, d0, bI, H, bJ int64
	var d1, d2, bK, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bL int64
	var bM, bN, aA, ef, aB, eg, eh, bO, ei, ej, ek, bP, I, bQ, bR, el int64
	var em, en, eo, bS, ep, eq, er, bT, es, et, eu, ev, bU, bV, bW, bX int64
	var bY, ew, ex, bZ, b0, ey int64
	var ez, b, g, h, d, eA, eB, eC, b1, eD, O, eE, eF, b2, eG, P int32
	var eH, eI, b3, b4, b5, b6, b7, eJ, aC, eK, eL, eM, b8, eN, eO, eP int32
	var eQ, b9, eR, J, eS, eT, eU, eV, eW, eX, aD, eY, eZ, e0, ca, cb int32
	var cc, f, cd, Q, e1, e2, e3, ce, l, cf, cg, aE, e4, e5, e6, e7 int32
	var e8, R, ch, e9, fa, ci, aF, cj, S, i, ck, cl, T, n, cm, aG int32
	var fb, fc, fd, fe, o, cn, co, aH, ff, fg, fh, cp, cq, aI, cr, U int32
	var p, cs, aJ, fi, fj, fk, fl, aK, ct, V, q, cu, aL, fm, fn, fo int32
	var fp, cv, cw, aM, al, fq, fr, fs, ft, W, fu, cx, am, cy, cz, X int32
	var r, cA, aN, fv, fw, fx, fy, cB, Y, s, cC, aO, fz, fA, fB, fC int32
	var cD, fD, cE, an, fE, ao, ap, cF, ac, cG, cH, ad, cI, aP, fF, cJ int32
	var aQ, aq, cK, ae, cL, cM, fG, cN, ar, fH, as, at, cO, af, cP, cQ int32
	var ag, aR, fI, aS, aT, fJ, cR, aU, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, aV, au, fK, fL, fM, aW, aX, fN, fO, fP, fQ, c1, Z, t, c2 int32
	var aY, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, aZ, a0, c3, a1, f1, u, f2, j, f3, a2, a3, c4, a4, f4 float64
	var k, a5, f5, aa, a6, a7, a8, c, c5, f6, ab, f7, f8, f9, av, aw float64
	var ga, ax, v, c6, c7, a9, gb, gc, c8, gd float64
	e = 0
	ez = m.G0
	b = ez - 1280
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
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	fZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(fZ)
	d = g + h
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eA) < 3 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eB) < 3 {
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int64)(unsafe.Add(a, uint32(g+eC)+16))
	if w == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(w) {
		goto R
	}
	a0 = base.F64_reinterpret_i64(w)
S:
	c3 = float64(0)
	if base.F64_gt(a0, c3)|base.F64_lt(a0, c3) == 1 {
		goto y
	}
c:
	a1 = float64(0)
	ay = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != 0 {
		goto T
	}
	y = ay
	P = O
	u = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = u
	if uint32(P) < 4 {
		j = a1
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eH) < 4 {
		j = a1
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int64)(unsafe.Add(a, uint32(g+eI)+24))
	if K == 0 {
		j = a1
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
	b6 = base.I32_trunc_sat_f64_s(j)
V:
	switch b6 {
	case 0:
		goto W
	default:
	case 4:
		goto X
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	Fn1544(m, b+1136, b+80)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eO) < 3 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eP) < 3 {
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int64)(unsafe.Add(a, uint32(g+eQ)+16))
	if A == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(A) {
		goto Y
	}
	a3 = base.F64_reinterpret_i64(A)
Z:
	c4 = float64(0)
	if base.F64_gt(a3, c4)|base.F64_lt(a3, c4) == 1 {
		goto A
	}
f:
	bV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	bW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	Fn3771(m, h, 2, b+48)
	a = m.M
	bX = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	Fn1777(m, b+1264, b+32, b+16, 344506837)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bZ
	b0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b0
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	Fn3771(m, h, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	*(*float64)(unsafe.Add(a, uint32(l0))) = gd
b:
	m.G0 = b + 1280
	return
y:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto b
aa:
	if ah == 0 {
		goto c
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = db
	eD = Fn3680(m, b+752)
	a = m.M
	if eD == 0 {
		goto c
	}
	goto y
R:
	if w&4398046511104 == 0 {
		goto ab
	}
	b1 = b + 1264
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aZ = f0
	ah = c9
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	if 1 < uint64(ah+-1) {
		goto aa
	}
	a0 = aZ
	goto S
ab:
	aZ = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	ah = int64(uint64(w)>>43) & 255
	goto ac
T:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eE == 0 {
		y = ay
		P = O
		u = float64(0)
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+eF)))
	if base.B2i32(x == 0) != 0 {
		y = ay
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
		b2 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		eG = *(*int32)(unsafe.Add(a, uint32(d)))
		dc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
		f1 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		y = dc
		P = eG
		u = f1
		goto d
	}
	y = int64(uint64(x)>>43) & 255
	P = O
	u = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto d
U:
	if K&4398046511104 != 0 {
		b3 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		f2 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		j = f2
		goto e
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto e
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ad
	}
	b4 = 2147483647
ae:
	if base.F64_ne(j, j) != 0 {
		goto af
	}
	b5 = b4
ag:
	b6 = b5
	goto V
ad:
	b4 = -2147483648
	goto ae
af:
	b5 = 0
	goto ag
W:
	J = base.I32_wrap_i64(y)
	if J != 38 {
		goto ah
	}
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	Fn3771(m, h, 2, b+256)
	a = m.M
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	eS = Fn3635(m, b+240, b+224, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS == 0 {
		goto ai
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto b
X:
	bb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bb
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	Fn3771(m, h, 2, b+128)
	a = m.M
	b7 = base.I32_trunc_sat_f64_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(b7)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	Fn1543(m, b+1184, b+112)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aC = g + b7
	eK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(eK) < 3 {
		goto aj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if 2 < uint32(eL) {
		goto ak
	}
aj:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = be
n:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	Fn3771(m, h, 2, b+96)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto b
a:
	return
ak:
	eM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	z = *(*int64)(unsafe.Add(a, uint32(g+eM)+16))
	if z == 0 {
		bf = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bf
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bf
		goto n
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1264)) = z
		goto n
	}
	if z&4398046511104 != 0 {
		b8 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto n
A:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
al:
	if ai == 0 {
		goto f
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	eR = Fn3680(m, b+64)
	a = m.M
	if eR == 0 {
		goto f
	}
	goto A
Y:
	if A&4398046511104 == 0 {
		goto am
	}
	b9 = b + 1264
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	di = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	a2 = f3
	ai = di
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	if 1 < uint64(ai+-1) {
		goto al
	}
	a3 = a2
	goto Z
am:
	a2 = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	ai = int64(uint64(A)>>43) & 255
	goto an
ah:
	a4 = float64(0)
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(eY) < 2 {
		k = a4
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eZ) < 2 {
		k = a4
		goto g
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int64)(unsafe.Add(a, uint32(g+e0)+8))
	if L == 0 {
		k = a4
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
	cd = g + base.I32_trunc_sat_f64_u(u)
	Q = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(Q)
	a5 = float64(0)
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e1) < 8 {
		aa = a5
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e2) < 8 {
		aa = a5
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int64)(unsafe.Add(a, uint32(g+e3)+56))
	if N == 0 {
		aa = a5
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
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dw
	l = b + 1152
	cf = 7
	cg = *(*int32)(unsafe.Add(a, _consts[15]))
	aE = cg + h
	e4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(e4) <= uint32(cf) {
		goto at
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(cf) < uint32(e5) {
		goto au
	}
at:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(l))) = bp
o:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dA
	e7 = Fn2123(m, b+528, b+512, f)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dC
	Fn3771(m, h, 7, b+496)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dE
	R = e7
as:
	a6 = base.F64_convert_i32_s(R)
	ch = g + Q
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	a7 = base.F64_convert_i32_u(e9)
	if base.F64_lt(a6, a7) == 0 {
		i = R
		c = a6
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ci = g + fa
	dF = *(*int64)(unsafe.Add(a, uint32(ci+R<<3)))
	if dF != -1 {
		i = R
		c = a6
		goto t
	}
	aF = R
av:
	cj = aF + 1
	if cj < aF {
		goto aw
	}
	S = cj
ax:
	a8 = base.F64_convert_i32_s(S)
	if base.F64_lt(a8, a7) == 0 {
		i = S
		c = a8
		goto t
	}
	dG = *(*int64)(unsafe.Add(a, uint32(ci+S<<3)))
	if dG == -1 {
		aF = S
		goto av
	}
	i = S
	c = a8
t:
	if base.F64_ge(c, a7) == 0 {
		goto ay
	}
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	Fn3771(m, h, 2, b+480)
	a = m.M
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto b
ai:
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bm
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	Fn3771(m, h, 2, b+208)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ak
	Fn3636(m, b+1264, b+192)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
	eV = Fn3637(m, b+176)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto az
	}
	aD = b + 1264
aA:
	dt = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
az:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bn
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ds
	bo = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	Fn1777(m, b+1248, b+160, b+144, 344506837)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aD = b + 1248
	goto aA
ao:
	if L&4398046511104 != 0 {
		ca = b + 1264
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		f4 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		k = f4
		goto g
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto g
B:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aB
	}
	cb = 2147483647
aC:
	if base.F64_ne(k, k) != 0 {
		goto aD
	}
	cc = cb
aE:
	f = cc
	goto ap
aB:
	cb = -2147483648
	goto aC
aD:
	cc = 0
	goto aE
aq:
	if 11 < uint32(J+-80) {
		goto aF
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eb
	cD = b + 736
	fD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[15]))
	f9 = *(*float64)(unsafe.Add(a, uint32(cD)))
	an = cE + base.I32_trunc_sat_f64_u(f9)
	fE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(cE+(fE-ao)+-4)))
	if fD <= ap {
		goto aG
	}
	aq = -1
u:
	if aq <= -1 {
		goto aH
	}
aF:
	cK = base.I32_trunc_sat_f64_u(u)
	ae = g + cK
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cL != -1 {
		aU = cL
		goto aI
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ed
	cM = b + 720
	aw = float64(0)
	fG = 0
	cN = *(*int32)(unsafe.Add(a, _consts[15]))
	ga = *(*float64)(unsafe.Add(a, uint32(cM)))
	ar = cN + base.I32_trunc_sat_f64_u(ga)
	fH = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = *(*int32)(unsafe.Add(a, uint32(cN+(fH-as)+-4)))
	if at < fG {
		v = aw
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if -1 < cO {
		aT = cO
		goto C
	}
	ee = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	af = base.I32_wrap_i64(ee)
	if 83 <= af {
		goto aJ
	}
	ag = 1
v:
	aR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if -1 < aR {
		goto aK
	}
	if at < as {
		v = aw
		goto p
	}
	ax = base.F64_floor(base.F64_div(base.F64_convert_i32_s(at-as), base.F64_convert_i32_u(ag)))
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto D
	}
	aS = base.I32_trunc_sat_f64_s(ax)
aL:
	if aS < 0 {
		v = aw
		goto p
	}
	aT = aS
C:
	v = base.F64_convert_i32_u(aT)
p:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto E
	}
	cR = base.I32_trunc_sat_f64_s(v)
aM:
	aU = cR
aI:
	if f < aU {
		goto aN
	}
	bL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bL
	bM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bL
	Fn3771(m, h, 2, b+704)
	a = m.M
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto b
ar:
	if N&4398046511104 != 0 {
		ce = b + 1264
		*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		f5 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		aa = f5
		goto h
	}
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto h
au:
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	B = *(*int64)(unsafe.Add(a, uint32(cg+e6+56)))
	if B == 0 {
		bq = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bq
		*(*int64)(unsafe.Add(a, uint32(l))) = bq
		goto o
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = B
		goto o
	}
	if B&4398046511104 != 0 {
		Fn3675(m, l, B)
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
	ck = 1
	c5 = base.F64_convert_i32_s(i + ck)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c5
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	dH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dH
	Fn3771(m, h, ck, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c5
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
	cl = 0
aR:
	T = cl
aP:
	if 2147483646 < uint32(T) {
		goto F
	}
	if base.F64_ne(c, base.F64_convert_i32_u(T)) != 0 {
		goto F
	}
	n = b + 1264
	cm = *(*int32)(unsafe.Add(a, _consts[15]))
	aG = cm + Q
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(fb) <= uint32(T) {
		goto aS
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(T) < uint32(fc) {
		goto aT
	}
aS:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(n))) = bu
i:
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	*(*float64)(unsafe.Add(a, uint32(l0))) = f6
	goto b
aO:
	o = b + 1264
	cn = 6
	co = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = co + h
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(ff) <= uint32(cn) {
		goto aU
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(cn) < uint32(fg) {
		goto aV
	}
aU:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(o))) = bx
q:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aI = base.I32_trunc_sat_f64_s(ab)
aW:
	if aI != 1 {
		goto aX
	}
	if -1 < i {
		U = i
		goto aY
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto aZ
	}
	cr = 0
a0:
	U = cr
aY:
	if 2147483646 < uint32(U) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(U)) != 0 {
		goto H
	}
	p = b + 1264
	cs = *(*int32)(unsafe.Add(a, _consts[15]))
	aJ = cs + Q
	fi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(fi) <= uint32(U) {
		goto a1
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(U) < uint32(fj) {
		goto a2
	}
a1:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(p))) = bz
j:
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	*(*float64)(unsafe.Add(a, uint32(l0))) = f7
	goto b
aQ:
	cl = -1
	goto aR
F:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = c
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	Fn1759(m, b+1264, b+288, b+272)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto i
aT:
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	C = *(*int64)(unsafe.Add(a, uint32(cm+fd+T<<3)))
	if C == 0 {
		bv = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bv
		*(*int64)(unsafe.Add(a, uint32(n))) = bv
		goto i
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = C
		goto i
	}
	if C&4398046511104 != 0 {
		Fn3675(m, n, C)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto i
aV:
	fh = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	D = *(*int64)(unsafe.Add(a, uint32(co+fh+48)))
	if D == 0 {
		by = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = by
		*(*int64)(unsafe.Add(a, uint32(o))) = by
		goto q
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto q
	}
	if D&4398046511104 != 0 {
		Fn3675(m, o, D)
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
	cp = 2147483647
a4:
	if base.F64_ne(ab, ab) != 0 {
		goto a5
	}
	cq = cp
a6:
	aI = cq
	goto aW
a3:
	cp = -2147483648
	goto a4
a5:
	cq = 0
	goto a6
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	aK = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(aK)
	if aI != 2 {
		goto a7
	}
	if -1 < i {
		V = i
		goto a8
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto a9
	}
	ct = 0
ba:
	V = ct
a8:
	if 2147483646 < uint32(V) {
		goto I
	}
	if base.F64_ne(c, base.F64_convert_i32_u(V)) != 0 {
		goto I
	}
	q = b + 1264
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = cu + aK
	fm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(fm) <= uint32(V) {
		goto bb
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(V) < uint32(fn) {
		goto bc
	}
bb:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(q))) = bC
k:
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dT
	*(*float64)(unsafe.Add(a, uint32(l0))) = f8
	goto b
aZ:
	cr = -1
	goto a0
H:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	dO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dO
	Fn1759(m, b+1264, b+320, b+304)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto j
a2:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cs+fk+U<<3)))
	if E == 0 {
		bA = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bA
		*(*int64)(unsafe.Add(a, uint32(p))) = bA
		goto j
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto j
	}
	if E&4398046511104 != 0 {
		Fn3675(m, p, E)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto j
a7:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[271])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[11]))))
	aM = cv * 12
	al = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	fq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[13])))
	if uint32(fq) <= uint32(al) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12]))) = al + cw
	fr = *(*int32)(unsafe.Add(a, _consts[14]))
	fs = 72
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(al)>>4)))) = uint8(fs)
	W = al
be:
	fu = 0
	cx = *(*int32)(unsafe.Add(a, _consts[15]))
	am = cx + W
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 4
	cy = W + 16
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	base.MemoryFill(m, cx+cy, int32(0), int32(32))
	if -1 < i {
		X = i
		goto bf
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bg
	}
	cz = 0
bh:
	X = cz
bf:
	if 2147483646 < uint32(X) {
		goto J
	}
	if base.F64_ne(c, base.F64_convert_i32_u(X)) != 0 {
		goto J
	}
	r = b + 1168
	cA = *(*int32)(unsafe.Add(a, _consts[15]))
	aN = cA + Q
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(fv) <= uint32(X) {
		goto bi
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(X) < uint32(fw) {
		goto bj
	}
bi:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(r))) = bF
l:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	Fn3771(m, W, 0, b+416)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d0
	if -1 < i {
		Y = i
		goto bk
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto bl
	}
	cB = 0
bm:
	Y = cB
bk:
	if 2147483646 < uint32(Y) {
		goto K
	}
	if base.F64_ne(c, base.F64_convert_i32_u(Y)) != 0 {
		goto K
	}
	s = b + 1264
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = cC + aK
	fz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(fz) <= uint32(Y) {
		goto bn
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(Y) < uint32(fA) {
		goto bo
	}
bn:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(s))) = bI
r:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d2
bp:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d9
	Fn3771(m, W, 1, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(W)
	goto b
a9:
	ct = -1
	goto ba
I:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = c
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bE
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	Fn1759(m, b+1264, b+352, b+336)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto k
bc:
	fo = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	F = *(*int64)(unsafe.Add(a, uint32(cu+fo+V<<3)))
	if F == 0 {
		bD = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = bD
		*(*int64)(unsafe.Add(a, uint32(q))) = bD
		goto k
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(q))) = F
		goto k
	}
	if F&4398046511104 != 0 {
		Fn3675(m, q, F)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto k
bd:
	ft = Fn3696(m, cw, 72)
	a = m.M
	W = ft
	goto be
bg:
	cz = -1
	goto bh
J:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bH
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	dW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	Fn1759(m, b+1168, b+448, b+432)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto l
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	G = *(*int64)(unsafe.Add(a, uint32(cA+fx+X<<3)))
	if G == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = bG
		*(*int64)(unsafe.Add(a, uint32(r))) = bG
		goto l
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(r))) = G
		goto l
	}
	if G&4398046511104 != 0 {
		Fn3675(m, r, G)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto l
bl:
	cB = -1
	goto bm
K:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = c
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bK
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bK
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d5
	Fn1759(m, b+1264, b+400, b+384)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d7
	goto bp
bo:
	fB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	H = *(*int64)(unsafe.Add(a, uint32(cC+fB+Y<<3)))
	if H == 0 {
		bJ = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = bJ
		*(*int64)(unsafe.Add(a, uint32(s))) = bJ
		goto r
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = H
		goto r
	}
	if H&4398046511104 != 0 {
		Fn3675(m, s, H)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto r
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*float64)(unsafe.Add(a, uint32(l0))) = c8
	goto b
M:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bU = ev
	c8 = gc
	goto L
s:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(f)
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	es = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	eu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	Fn1679(m, b+1264, b+576, b+560)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto M
aH:
	Fn3694(m, 42, 5520)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if -1 < cF {
		aQ = cF
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if 83 <= ac {
		goto bq
	}
	ad = 1
x:
	cI = -1
	aP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if cI < aP {
		goto br
	}
	if ap < ao {
		aQ = cI
		goto w
	}
	av = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ap-ao), base.F64_convert_i32_u(ad)))
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto N
	}
	aq = base.I32_trunc_sat_f64_s(av)
	goto u
w:
	aq = aQ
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
	cG = 8
bt:
	if ac == 89 {
		goto bu
	}
	cH = cG
bv:
	ad = cH
	goto x
bs:
	cG = 4
	goto bt
bu:
	cH = 2
	goto bv
br:
	if ap < aP*ad+ao {
		goto bw
	}
	cJ = aP
bx:
	aQ = cJ
	goto w
N:
	fF = Fn3683(m, av)
	a = m.M
	aq = fF
	goto u
bw:
	cJ = -1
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
	cP = 8
bz:
	if af == 89 {
		goto bA
	}
	cQ = cP
bB:
	ag = cQ
	goto v
by:
	cP = 4
	goto bz
bA:
	cQ = 2
	goto bB
D:
	fI = Fn3683(m, ax)
	a = m.M
	aS = fI
	goto aL
aK:
	if aR*ag+as <= at {
		aT = aR
		goto C
	}
	v = aw
	goto p
E:
	fJ = Fn3683(m, v)
	a = m.M
	cR = fJ
	goto aM
aN:
	cS = 1
	cT = f + cS
	c6 = base.F64_convert_i32_s(cT)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c6
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	ef = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ef
	Fn3771(m, h, cS, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c6
	if J != 67 {
		goto O
	}
	if aU <= cT {
		goto O
	}
	cU = ae + f<<1
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+4)))
	if cV&64512 != 55296 {
		goto s
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+6)))
	if cW&-1024&65535 != 56320 {
		goto s
	}
	c7 = base.F64_convert_i32_s(f + 2)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c7
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	eg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eg
	cX = 1
	Fn3771(m, h, cX, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = c7
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[272])))
	cZ = 67
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<(uint(cX)%32))+uint32(_consts[11]))))
	aV = cY * 12
	au = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12])))
	fK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13])))
	if uint32(fK) <= uint32(au) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[12]))) = au + c0
	fL = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*uint8)(unsafe.Add(a, uint32(fL+int32(uint32(au)>>4)))) = uint8(cZ)
	aW = au
bD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	aX = g + aW
	*(*uint16)(unsafe.Add(a, uint32(aX)+6)) = uint16(cW)
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(aX))) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aW)
	goto b
O:
	switch J + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto bE
	case 5:
		goto bF
	default:
	}
	if J == 195 {
		goto s
	}
bE:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(f)
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bS
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bS
	er = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = er
	Fn1759(m, b+1264, b+608, b+592)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto M
bC:
	fM = Fn3696(m, c0, cZ)
	a = m.M
	aW = fM
	goto bD
bF:
	fN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(fN) <= uint32(f) {
		goto P
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(fO) <= uint32(f) {
		goto P
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eh = *(*int64)(unsafe.Add(a, uint32(g+fP+f<<3)))
	if eh != 0 {
		goto bG
	}
P:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(f)
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bO
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	ek = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ek
	Fn1759(m, l0, b+640, b+624)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto b
bG:
	a9 = base.F64_convert_i32_s(f)
	if -1 < f {
		Z = f
		goto bH
	}
	if base.F64_gt(a9, float64(0)) != 0 {
		goto bI
	}
	c1 = 0
bJ:
	Z = c1
bH:
	if 2147483646 < uint32(Z) {
		goto Q
	}
	if base.F64_ne(a9, base.F64_convert_i32_u(Z)) != 0 {
		goto Q
	}
	t = b + 1168
	c2 = *(*int32)(unsafe.Add(a, _consts[15]))
	aY = c2 + cK
	fR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(fR) <= uint32(Z) {
		goto bK
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(Z) < uint32(fS) {
		goto bL
	}
bK:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(t))) = bP
m:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bU = eo
	c8 = gb
	goto L
bI:
	c1 = -1
	goto bJ
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a9
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	el = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bR
	en = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = en
	Fn1759(m, b+1168, b+672, b+656)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto m
bL:
	fT = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c2+fT+Z<<3)))
	if I == 0 {
		bQ = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = bQ
		*(*int64)(unsafe.Add(a, uint32(t))) = bQ
		goto m
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = I
		goto m
	}
	if I&4398046511104 != 0 {
		Fn3675(m, t, I)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto m
}
func Fn2082(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
