package p20

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p19"
	"unsafe"
)

func Fn21(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b int32
	a = 1
	if uint32(a) < uint32(l1) {
		b = l1
	} else {
		b = a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l0
	{
		m.ExcTag = uint32(int32(0))
		m.ExcVals[0] = uint64(uint32(l0 + 8))
		m.ExcPending = 1
	}
	return
}
func Fn43(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ez, b, eA, eB, eC, I, eD, eE, eF, a9, ba, bb, eG, eH, bc, bd int32
	var be, eI, eJ, j, e, aq, eK, eL, eM, eN, eO, bf, eP, bg, bh, ar int32
	var V, eQ, eR, eS, eT, W, eU, eV, X, bi, bj, bk, J, eW, eX, bl int32
	var eY, eZ, k, e0, K, as, bm, at, e1, e2, e3, au, av, aw, e4, e5 int32
	var bn, bo, e6, e7, e8, e9, fa, ax, fb, fc, fd, fe, ff, bp, fg, bq int32
	var fh, br, fi, bs, bt, ay, Y, fj, fk, fl, fm, Z, fn, fo, aa, bu int32
	var bv, bw, u, fp, bx, fq, fr, l, fs, L, az, by, aA, ft, fu, fv int32
	var aB, aC, aD, fw, fx, bz, bA, fy, bB, fz, bC, bD, aE, ab, fA, fB int32
	var fC, fD, ac, fE, fF, ad, bE, bF, bG, g, fG, fH, bH, fI, fJ, n int32
	var fK, N, aF, bI, aG, fL, fM, fN, aH, aI, aJ, fO, fP, bJ, bK, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, bL, fY, bM, bN, fZ, f0, f1, f2, bO int32
	var f3, bP, bQ, f4, f5, f6, f7, f8, f9, ga, gb, gc, bR, bS, bT, gd int32
	var ge, bU, bV, bW, gf, gg, gh, gi, gj, gk, gl, gm, bX, bY, bZ, gn int32
	var gp, b0, b1, b2, aK, ae, gq, gr, gs, O, af, b3, gt, b4, gu, aL int32
	var b5, b6, gv, gw, b7, gx, gy, gz, gA, d, aM, gB, gC, gD, gE, b8 int32
	var b9, ca, gF, cb, cc, cd, aN, gG, gH, gI, gJ, gK, P, v, gL, o int32
	var ce, cf, gM, ag, gN, Q, w, gO, p, cg, ch, gP, ah, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, ci, gZ, cj, ck, aO, ai, g0, g1, g2, g3 int32
	var aj, g4, g5, ak, cl, cm, cn, co, x, g6, cp, g7, g8, q, g9, R int32
	var aP, cq, aQ, ha, hb, hc, aR, aS, aT, hd, he, cr, cs, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, ct, hD, cu, cv, hE, hF, hG, cw, hH, cx, cy int32
	var hI, hJ, hK, hL, hM, cz, hN, cA, cB, hO, hP, hQ, S, y, hR, r int32
	var cC, cD, hS, al, hT, hU, hV, hW, hX, cE, cF, cG, hY, hZ, cH, cI int32
	var cJ, aU, am, h0, h1, h2, T, an, cK, h3, cL, h4, aV, cM, cN, h5 int32
	var h6, cO, h7, h8, h9 int32
	var c, ia, ib, ic, id, cP, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, cQ, cR, iq, ir, is, it, iu, z, cS, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, cT, cU, iE, iF, iG, iH, cV, cW, iI, iJ, iK, iL, cX int64
	var cY, cZ, iM, c0, iN, iO, iP, iQ, iR, iS, iT, c1, c2, iU, iV, iW int64
	var iX, iY, iZ, c3, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var c4, c5, jc, jd, je, jf, c6, c7, jg, c8, jh, ji, jj, jk, c9, jl int64
	var jm, da, db, jn, dc, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int64
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, dd, de int64
	var jN, jO, jP, jQ, aW, df, dg, jR, jS, dh, di, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, dj, dk, j6, j7, j8, j9, ka, dl int64
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, dm int64
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, dn, do, kz, kA, kB, kC, kD int64
	var dp, kE, kF, kG, dq, dr, ds, dt, du, dv, dw, ao, dx, s, dy, dz int64
	var dA, kH, f, kI, kJ, kK, kL, kM, kN, dB, dC, kO, kP, kQ, kR, kS int64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, dD int64
	var k8, k9, dE, la, dF, lb, lc, ld, le, aX, dG, lf, lg, dH, lh, li int64
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, dI, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, dJ, lL, lM int64
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, dK, dL, lW, lX, lY, lZ, l5 int64
	var l6, l7, l8, l9, ma, dM, dN, mb, dO, mc, md, me, mf, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int64
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, dP, mN int64
	var mO, mP, mQ, mR, mS, aY, dQ, mT, mU, dR, mV, mW, mX, mY, mZ, m0 int64
	var m1, m2, m3, m4, m5, m6, m7, m8, m9, dS, dT, na, nb, nc, nd, ne int64
	var dU, nf, ng, nh, ni, nj, dV, dW, nk, nl, dX, dY, dZ, d0, d1, ap int64
	var d2, t, d3, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var A, d4, aZ, d5, B, d6, a0, d7, nv, U, a1, d8, nw, nx, d9, ea float64
	var ny, nz, eb, ec, nA, ed, nB, nC, nD, ee, nE, nF, nG, nH, nI, C float64
	var ef, a2, eg, D, eh, a3, ei, nJ, E, ej, a4, ek, h, a5, nK, el float64
	var em, F, en, a6, eo, G, ep, a7, eq, nL, er, es, et, eu, ev, nM float64
	var nN, ew, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1 float64
	var n2, n3, n4, n5, H, ex, a8, ey, i float64
	ez = m.G0
	b = ez - 5072
	m.G0 = b
	if 33030144 <= uint32(b+3008) {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eA-(b+3008)) < 131073 {
		goto r
	}
	Fn935(m, b+3008)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
r:
	c = 0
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
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ib
	Fn2643(m, b+2976, b+2208, 87904, 1457864)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = id
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I = base.I32_wrap_i64(cP)
	if I != 9 {
		goto I
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ig
	Fn1130(m, b+5056, b+2176)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ii
J:
	in = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if in == 1 {
		a9 = b + 2976
		goto K
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ip
	Fn1032(m, b+5056, b+2160)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	a9 = b + 5056
K:
	A = *(*float64)(unsafe.Add(a, uint32(a9)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	bb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
M:
	if I == 0 {
		goto N
	}
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cQ
	cR = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cR
	iq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cQ
	Fn1170(m, b+2960, b+2144, b+2128, -1554927784)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if is == 1 {
		bc = b + 2960
		goto O
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = iu
	Fn1032(m, b+2704, b+2112)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bc = b + 2704
O:
	B = *(*float64)(unsafe.Add(a, uint32(bc)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
Q:
	z = cP & 4294967295
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_s(be & -129)
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cS
	Fn1562(m, b+5056, b+2096, 32800, b+2080, 1458008, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iz
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eJ != 7 {
		goto s
	}
	nv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(nv) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	U = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = U
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	e = j + l1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2048)))
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(aq) & 255
	if 1 < uint32((aq+-1)&255) {
		goto R
	}
	d8 = float64(0)
	if base.F64_gt(a1, d8)|base.F64_lt(a1, d8) == 1 {
		goto t
	}
u:
	nr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nu
	Fn42(m, l0, l1, b+16, b)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
b:
	m.G0 = b + 5072
	return
a:
	return
I:
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ik
	Fn2643(m, b+5056, b+2192, 32800, 1457936)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = im
	goto J
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		ba = 0
		goto S
	}
	d4 = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), d4)), A)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto T
	}
	d5 = aZ
U:
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d5))
S:
	bb = ba
	goto M
T:
	d5 = base.F64_add(aZ, d4)
	goto U
v:
	cH = 72
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI<<1)+uint32(_consts[5]))))
	aU = cI * 12
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	if uint32(h0) <= uint32(am) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6]))) = am + cJ
	h1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(am)>>4)))) = uint8(cH)
	T = am
W:
	an = j + T
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = T + 16
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	nk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nl
	cK = b + 112
	i = *(*float64)(unsafe.Add(a, uint32(cK)))
	dX = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	dY = dX + -1
	if 3 < uint64(dY) {
		goto d
	}
	switch base.I32_wrap_i64(dY) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto X
	}
	dZ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(dZ) {
		goto Y
	}
	d0 = dZ
Z:
	ap = d0
w:
	h5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[3]))
	cO = h6 + T
	*(*int32)(unsafe.Add(a, uint32(cO))) = 1
	if ap == 0 {
		goto aa
	}
	d2 = ap
ab:
	*(*int64)(unsafe.Add(a, uint32(cO+h5)+16)) = d2
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(T)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	nm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	no = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nm
	Fn702(m, b+2608, l1, b+96, b+80, b+64, b+48)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nq
	Fn2530(m, b+32)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dV = 7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dV
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dV
	goto v
ac:
	Fn2532(m, 42, 67560)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ni = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nj
	goto b
f:
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = mI
	Fn2643(m, b+2880, b+1072, 101720, 1460312)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mK
	Fn2643(m, b+2848, b+1056, 97008, 1460384)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = mM
	Fn658(m, b+5056, b+1040)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(dP)
	*(*float64)(unsafe.Add(a, uint32(d)+2056)) = n0
	if uint32(base.I32_wrap_i64(dP)) < 3 {
		goto g
	}
	hC = 0
	ct = *(*int32)(unsafe.Add(a, _consts[9]))
	if ct == hC {
		goto g
	}
	if uint32(l1) < uint32(ct) {
		goto ad
	}
	hD = *(*int32)(unsafe.Add(a, _consts[10]))
	cu = int32(uint32(l1) >> 5)
	cv = hD + cu&134217472 + cu&224
	mN = *(*int64)(unsafe.Add(a, uint32(cv)))
	mO = *(*int64)(unsafe.Add(a, uint32(cv)+16))
	if mN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mO^-1) == 0 {
		goto g
	}
ad:
	hE = *(*int32)(unsafe.Add(a, _consts[11]))
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(l1)>>9)))) = uint8(hF)
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+2016)) = uint8(z)
	n1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+2008)) = n1
	if uint32(I) < 3 {
		goto h
	}
	hG = 0
	cw = *(*int32)(unsafe.Add(a, _consts[9]))
	if cw == hG {
		goto h
	}
	if uint32(l1) < uint32(cw) {
		goto ae
	}
	hH = *(*int32)(unsafe.Add(a, _consts[10]))
	cx = int32(uint32(l1) >> 5)
	cy = hH + cx&134217472 + cx&224
	mP = *(*int64)(unsafe.Add(a, uint32(cy)))
	mQ = *(*int64)(unsafe.Add(a, uint32(cy)+16))
	if mP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mQ^-1) == 0 {
		goto h
	}
ae:
	hI = *(*int32)(unsafe.Add(a, _consts[11]))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hI+int32(uint32(l1)>>9)))) = uint8(hJ)
h:
	hK = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2096)) = uint8(hK)
	*(*int64)(unsafe.Add(a, uint32(d)+2088)) = 0
	hL = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2048)) = uint8(hL)
	*(*int64)(unsafe.Add(a, uint32(d)+2040)) = 4607182418800017408
	hM = 0
	cz = *(*int32)(unsafe.Add(a, _consts[9]))
	if cz == hM {
		goto x
	}
	if uint32(l1) < uint32(cz) {
		goto af
	}
	hN = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = int32(uint32(l1) >> 5)
	cB = hN + cA&134217472 + cA&224
	mR = *(*int64)(unsafe.Add(a, uint32(cB)))
	mS = *(*int64)(unsafe.Add(a, uint32(cB)+16))
	if mR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mS^-1) == 0 {
		goto x
	}
af:
	hO = *(*int32)(unsafe.Add(a, _consts[11]))
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(l1)>>9)))) = uint8(hP)
x:
	hQ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2032)) = uint8(hQ)
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+2024)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aY
	dQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aY
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mU
	S = b + 1024
	y = b + 1008
	hR = m.G0
	r = hR - 32
	m.G0 = r
	dR = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if dR != 1 {
		goto ag
	}
	mV = *(*int64)(unsafe.Add(a, uint32(y)+8))
	n2 = *(*float64)(unsafe.Add(a, uint32(S)))
	n3 = *(*float64)(unsafe.Add(a, uint32(y)))
	al = base.B2i32(mV == 1) & base.F64_eq(n2, n3)
i:
	m.G0 = r + 32
	if al != 0 {
		goto ah
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = m3
	Fn201(m, b+5056, l1, b+992, b+976)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
ah:
	m4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = m7
	Fn42(m, b+5056, l1, b+960, b+944)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = m9
	hV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hV == 0 {
		goto ac
	}
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dS
	dT = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dT
	na = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dS
	Fn1170(m, b+2784, b+928, b+912, -1554927784)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if nc == 1 {
		cE = b + 2784
		goto ai
	}
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ne
	Fn1032(m, b+5056, b+896)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	cE = b + 5056
ai:
	H = *(*float64)(unsafe.Add(a, uint32(cE)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	cG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
ak:
	dU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dU
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_s(cG | 134221824)
	nf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dU
	Fn1562(m, b+2800, b+880, 32800, b+864, 1460456, 1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	goto c
al:
	Fn2532(m, 42, 67560)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2532(m, 42, 67560)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn2532(m, 42, 67560)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn2532(m, 42, 67560)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn2532(m, 42, 67560)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2532(m, 42, 67560)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn2532(m, 42, 67560)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn2532(m, 42, 67560)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn2532(m, 42, 67560)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn2532(m, 42, 67560)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn2532(m, 42, 67560)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2532(m, 42, 67560)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		bd = 0
		goto aw
	}
	d6 = float64(4.294967296e+09)
	a0 = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), d6)), B)
	if base.F64_lt(a0, float64(0)) != 0 {
		goto ax
	}
	d7 = a0
ay:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d7))
aw:
	be = bd
	goto Q
ax:
	d7 = base.F64_add(a0, d6)
	goto ay
s:
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jQ
	Fn2643(m, b+5056, b+2064, 87936, 1459160)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aW
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = df
	dg = aW & 4294967295
	if dg != 7 {
		goto az
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.I32_trunc_sat_f64_u(nI) == 0 {
		goto aA
	}
az:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jS
	Fn2643(m, b+5056, b+2048, 94056, 1459232)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dh
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jU
	Fn122(m, b+5056, l1, b+2032)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if bb&128 == 0 {
		goto aB
	}
	if I != 9 {
		goto aC
	}
	jV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jW
	Fn1130(m, b+5056, b+2000)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jY
aD:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if j3 == 1 {
		bR = b + 2976
		goto aE
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j5
	Fn1032(m, b+5056, b+1984)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bR = b + 5056
aE:
	C = *(*float64)(unsafe.Add(a, uint32(bR)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	bT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
aG:
	if bT&256 == 0 {
		goto aH
	}
	if z == 0 {
		goto ar
	}
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dj
	dk = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dk
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dj
	Fn1170(m, b+2784, b+1968, b+1952, -1554927784)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if j8 == 1 {
		bU = b + 2784
		goto aI
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ka
	Fn1032(m, b+2704, b+1936)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bU = b + 2704
aI:
	D = *(*float64)(unsafe.Add(a, uint32(bU)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
aK:
	dl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_s(bW & -257)
	kb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dl
	Fn1562(m, b+5056, b+1920, 32800, b+1904, 1459376, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kl
	Fn65(m, b+5056, l1, b+1888, b+1872, b+1856)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = kn
	goto c
t:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iD
	Fn2643(m, b+5056, b+608, 88000, 1458080)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	eM = Fn2624(m, b+592, 92728, 6)
	a = m.M
	if eM == 0 {
		goto aL
	}
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iH
	Fn42(m, l2, l1, b+576, b+560)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cV
	cW = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cW
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cV
	Fn1562(m, b+2944, b+544, 88040, b+528, 1458656, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = iL
	bf = b + 2912
	eP = 2
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[5]))))
	ar = bg * 12
	V = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	if uint32(eQ) <= uint32(V) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))) = V + bh
	eR = *(*int32)(unsafe.Add(a, _consts[8]))
	eS = 7
	*(*uint8)(unsafe.Add(a, uint32(eR+int32(uint32(V)>>4)))) = uint8(eS)
	W = V
aN:
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_convert_i32_u(W)
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	X = eV + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(eP)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(eU)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	bi = W + 16
	bj = 2147483647
	if uint32(bi) < uint32(bj) {
		goto aO
	}
	bk = bj
aP:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bk
	nw = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	J = j + base.I32_trunc_sat_f64_u(nw)
	eW = 1793
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(eW)
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = cX
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cX
	eX = 2
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eX)
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if bl != 0 {
		goto aQ
	}
	eY = 0
	eZ = m.G0
	k = eZ - 32
	m.G0 = k
	e0 = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[14])))
	as = Fn2603(m, K, K)
	a = m.M
	bm = K << 3
	if bm == eY {
		goto aR
	}
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	e1 = *(*int32)(unsafe.Add(a, uint32(at+as)+4))
	base.MemoryCopy(m, at+e1, at+111672, bm)
aR:
	if K < 1 {
		goto aS
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[3]))
	au = 111672
	av = e2
	aw = e3
aT:
	cY = *(*int64)(unsafe.Add(a, uint32(aw+au)))
	if cY&-8796093022208 != -1618481116086272 {
		bn = aw
		goto aU
	}
	e4 = Fn2612(m, base.I32_wrap_i64(cY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(e4)
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cZ
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cZ
	iM = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = iM
	Fn2609(m, as, av, k)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = e5
aU:
	bo = av + 1
	if K != bo {
		au = au + 8
		av = bo
		aw = bn
		goto aT
	}
aS:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(as)
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c0
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iP
	Fn1487(m, b+5056, b+512, 1073960, b+496)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
aV:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+2936))
	if e7 == 0 {
		goto av
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iT
	Fn1562(m, b+2896, b+480, 87936, b+464, 1458728, 1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	c1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c1
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c1
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iV
	Fn598(m, l0, b+448, b+432)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto b
R:
	if aq&255 == 0 {
		goto u
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iB
	eK = Fn2518(m, b+624)
	a = m.M
	if eK == 0 {
		goto u
	}
	goto t
aL:
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iX
	Fn122(m, b+5056, l1, b+416)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = U
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2064)))
	nx = *(*float64)(unsafe.Add(a, uint32(e)+2056))
	*(*float64)(unsafe.Add(a, uint32(l2))) = nx
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(ax) & 255
	if 1 < uint32((ax+-1)&255) {
		goto aW
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) == 1 {
		goto y
	}
	goto e
aM:
	eT = Fn2534(m, bh, 7)
	a = m.M
	W = eT
	goto aN
aO:
	bk = bi
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(bl)
	goto aV
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = U
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c3
	ny = *(*float64)(unsafe.Add(a, uint32(e)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = ny
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c3
	Fn694(m, b+5056, l1, b+384, b+368)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = i4
	fd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fd != 7 {
		goto aX
	}
	nz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(nz) == 0 {
		goto z
	}
aX:
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i6
	Fn2643(m, b+2896, b+352, 73896, 1458800)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i8
	ff = Fn2624(m, b+336, 94032, 1)
	a = m.M
	if ff == 0 {
		goto z
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ja
aY:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(l2))) = jb
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c4
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = c4 & 4294967295
	if c5 == 7 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4607182418800017408
a0:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jf
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1936)))
	if fg != 7 {
		goto A
	}
	nA = *(*float64)(unsafe.Add(a, uint32(e)+1928))
	if base.I32_trunc_sat_f64_u(nA) != 0 {
		goto A
	}
	c9 = 7
	ee = float64(0)
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c9
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ee
	bB = b + 2816
	fz = 4
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[5]))))
	aE = bC * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	fA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	if uint32(fA) <= uint32(ab) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6]))) = ab + bD
	fB = *(*int32)(unsafe.Add(a, _consts[8]))
	fC = 7
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(ab)>>4)))) = uint8(fC)
	ac = ab
a3:
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_convert_i32_u(ac)
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = fF + ac
	*(*uint16)(unsafe.Add(a, uint32(ad)+2)) = uint16(fz)
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(fE)
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = 65536
	bE = ac + 16
	bF = 2147483647
	if uint32(bE) < uint32(bF) {
		goto a4
	}
	bG = bF
a5:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	nE = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	g = j + base.I32_trunc_sat_f64_u(nE)
	nF = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = nF
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(jl)
	nG = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = nG
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(jm)
	fG = 1793
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(fG)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	fH = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(fH)
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if bH != 0 {
		goto a6
	}
	fI = 0
	fJ = m.G0
	n = fJ - 32
	m.G0 = n
	fK = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[17])))
	aF = Fn2603(m, N, N)
	a = m.M
	bI = N << 3
	if bI == fI {
		goto a7
	}
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	fL = *(*int32)(unsafe.Add(a, uint32(aG+aF)+4))
	base.MemoryCopy(m, aG+fL, aG+111736, bI)
a7:
	if N < 1 {
		goto a8
	}
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = 111736
	aI = fM
	aJ = fN
a9:
	da = *(*int64)(unsafe.Add(a, uint32(aJ+aH)))
	if da&-8796093022208 != -1618481116086272 {
		bJ = aJ
		goto ba
	}
	fO = Fn2612(m, base.I32_wrap_i64(da))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n)+16)) = base.F64_convert_i32_u(fO)
	db = 72
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = db
	jn = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = jn
	Fn2609(m, aF, aI, n)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, _consts[3]))
	bJ = fP
ba:
	bK = aI + 1
	if N != bK {
		aH = aH + 8
		aI = bK
		aJ = bJ
		goto a9
	}
a8:
	m.G0 = n + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(aF)
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dc
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jq
	Fn1487(m, b+5056, b+288, 1074104, b+272)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
bb:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if fR == 0 {
		goto au
	}
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ju
	Fn1562(m, b+5056, b+256, 87936, b+240, 1458872, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jw
	Fn28(m, l4, l1, b+224)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fU == 0 {
		goto at
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jA
	Fn1562(m, b+5056, b+208, 4488, b+192, 1458944, 1)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jE
	Fn1562(m, b+5056, b+176, 87840, b+160, 1459016, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = U
	*(*uint8)(unsafe.Add(a, uint32(e)+2016)) = uint8(z)
	nH = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+2008)) = nH
	if uint32(I) < 3 {
		goto j
	}
	fX = 0
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	if bL == fX {
		goto j
	}
	if uint32(l1) < uint32(bL) {
		goto bc
	}
	fY = *(*int32)(unsafe.Add(a, _consts[10]))
	bM = int32(uint32(l1) >> 5)
	bN = fY + bM&134217472 + bM&224
	jH = *(*int64)(unsafe.Add(a, uint32(bN)))
	jI = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	if jH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(jI^-1) == 0 {
		goto j
	}
bc:
	fZ = *(*int32)(unsafe.Add(a, _consts[11]))
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(l1)>>9)))) = uint8(f0)
j:
	f1 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+2064)) = uint8(f1)
	*(*int64)(unsafe.Add(a, uint32(e)+2056)) = 0
	f2 = 0
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	if bO == f2 {
		goto B
	}
	if uint32(l1) < uint32(bO) {
		goto bd
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[10]))
	bP = int32(uint32(l1) >> 5)
	bQ = f3 + bP&134217472 + bP&224
	jJ = *(*int64)(unsafe.Add(a, uint32(bQ)))
	jK = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	if jJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(jK^-1) == 0 {
		goto B
	}
bd:
	f4 = *(*int32)(unsafe.Add(a, _consts[11]))
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(f4+int32(uint32(l1)>>9)))) = uint8(f5)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 0
be:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = jM
	if c5 != 7 {
		goto bf
	}
	if base.I32_trunc_sat_f64_u(eb) == 0 {
		goto v
	}
bf:
	if z == 0 {
		goto as
	}
	dd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dd
	de = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = de
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jN
	Fn1562(m, b+5056, b+144, 88040, b+128, 1459088, 1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aW:
	if ax&255 == 0 {
		goto e
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iZ
	fb = Fn2518(m, b+400)
	a = m.M
	if fb == 0 {
		goto e
	}
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 0
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 2
	bp = base.I32_trunc_sat_f64_u(eb)
	if bp != 0 {
		goto bg
	}
	ec = float64(0)
bh:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = ec
	if bp == 0 {
		goto be
	}
	goto a0
bg:
	ec = float64(1)
	goto bh
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = U
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1904)))
	ed = *(*float64)(unsafe.Add(a, uint32(e)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(bq) & 255
	nB = *(*float64)(unsafe.Add(a, uint32(e)+1912))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1920)))
	br = b + 2800
	fi = 2
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[5]))))
	ay = bs * 12
	Y = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	fj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[7])))
	if uint32(fj) <= uint32(Y) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[6]))) = Y + bt
	fk = *(*int32)(unsafe.Add(a, _consts[8]))
	fl = 7
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(Y)>>4)))) = uint8(fl)
	Z = Y
bj:
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_convert_i32_u(Z)
	fn = 0
	fo = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = fo + Z
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(fi)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(fn)
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 65536
	bu = Z + 16
	bv = 2147483647
	if uint32(bu) < uint32(bv) {
		goto bk
	}
	bw = bv
bl:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bw
	nC = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	u = j + base.I32_trunc_sat_f64_u(nC)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(fh)
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = nB
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = ed
	fp = 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(fp)
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if bx != 0 {
		goto bm
	}
	fq = 0
	fr = m.G0
	l = fr - 32
	m.G0 = l
	fs = *(*int32)(unsafe.Add(a, _consts[3]))
	L = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[19])))
	az = Fn2603(m, L, L)
	a = m.M
	by = L << 3
	if by == fq {
		goto bn
	}
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	ft = *(*int32)(unsafe.Add(a, uint32(aA+az)+4))
	base.MemoryCopy(m, aA+ft, aA+111704, by)
bn:
	if L < 1 {
		goto bo
	}
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = 111704
	aC = fu
	aD = fv
bp:
	c6 = *(*int64)(unsafe.Add(a, uint32(aD+aB)))
	if c6&-8796093022208 != -1618481116086272 {
		bz = aD
		goto bq
	}
	fw = Fn2612(m, base.I32_wrap_i64(c6))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = base.F64_convert_i32_u(fw)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = c7
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = c7
	jg = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = jg
	Fn2609(m, az, aC, l)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, _consts[3]))
	bz = fx
bq:
	bA = aC + 1
	if L != bA {
		aB = aB + 8
		aC = bA
		aD = bz
		goto bp
	}
bo:
	m.G0 = l + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(az)
	c8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c8
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jj
	Fn1487(m, b+5056, b+320, 1074032, b+304)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
br:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	nD = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	c9 = jk
	ee = nD
	goto a1
bi:
	fm = Fn2534(m, bt, 7)
	a = m.M
	Z = fm
	goto bj
bk:
	bw = bu
	goto bl
bm:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(bx)
	goto br
a2:
	fD = Fn2534(m, bD, 7)
	a = m.M
	ac = fD
	goto a3
a4:
	bG = bE
	goto a5
a6:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bH)
	goto bb
aA:
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lV
	Fn2643(m, b+5056, b+848, 87840, 1460528)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dK
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lX
	Fn2643(m, b+2944, b+832, 88000, 1460600)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l6
	Fn2643(m, b+2912, b+816, 69488, 1460672)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = l8
	ci = b + 2880
	gZ = 2
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[5]))))
	aO = cj * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	if uint32(g0) <= uint32(ai) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6]))) = ai + ck
	g1 = *(*int32)(unsafe.Add(a, _consts[8]))
	g2 = 7
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(ai)>>4)))) = uint8(g2)
	aj = ai
bt:
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ci))) = base.F64_convert_i32_u(aj)
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = g5 + aj
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(gZ)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(g4)
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = 65536
	cl = aj + 16
	cm = 2147483647
	if uint32(cl) < uint32(cm) {
		goto bu
	}
	cn = cm
bv:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cn
	co = *(*int32)(unsafe.Add(a, _consts[3]))
	nX = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	x = co + base.I32_trunc_sat_f64_u(nX)
	nY = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = nY
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(l9)
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = nZ
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(ma)
	g6 = 2
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(g6)
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[20])))
	if cp != 0 {
		goto bw
	}
	g7 = 0
	g8 = m.G0
	q = g8 - 32
	m.G0 = q
	g9 = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[21])))
	aP = Fn2603(m, R, R)
	a = m.M
	cq = R << 3
	if cq == g7 {
		goto bx
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ha = *(*int32)(unsafe.Add(a, uint32(aQ+aP)+4))
	base.MemoryCopy(m, aQ+ha, aQ+111784, cq)
bx:
	if R < 1 {
		goto by
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = 111784
	aS = hb
	aT = hc
bz:
	dM = *(*int64)(unsafe.Add(a, uint32(aT+aR)))
	if dM&-8796093022208 != -1618481116086272 {
		cr = aT
		goto bA
	}
	hd = Fn2612(m, base.I32_wrap_i64(dM))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = base.F64_convert_i32_u(hd)
	dN = 72
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dN
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dN
	mb = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(q))) = mb
	Fn2609(m, aP, aS, q)
	a = m.M
	he = *(*int32)(unsafe.Add(a, _consts[3]))
	cr = he
bA:
	cs = aS + 1
	if R != cs {
		aR = aR + 8
		aS = cs
		aT = cr
		goto bz
	}
by:
	m.G0 = q + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aP)
	dO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dO
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = me
	Fn1487(m, b+5056, b+800, 1074176, b+784)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
bB:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mi
	Fn108(m, l2, l1, b+768, b+752)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mm
	Fn2643(m, b+5056, b+736, 68440, 1460744)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mo
	hi = *(*int32)(unsafe.Add(a, uint32(b)+2984))
	if hi == 0 {
		goto an
	}
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ms
	Fn1562(m, b+5056, b+720, 68440, b+704, 1460816, 1)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = mu
	if z == 0 {
		goto am
	}
	mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = my
	Fn1562(m, b+5056, b+688, 87840, b+672, 1460888, 1)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = mA
	hl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hl == 0 {
		goto al
	}
	mB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mE
	Fn1562(m, b+5056, b+656, 4488, b+640, 1460960, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mG
	goto b
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	a5 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = a5
	gA = *(*int32)(unsafe.Add(a, _consts[3]))
	d = gA + l1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	nK = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = base.I64_extend_i32_u(aM) & 255
	if 1 < uint32((aM+-1)&255) {
		goto bC
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) != 1 {
		goto k
	}
C:
	kW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kZ
	Fn2643(m, b+2928, b+1456, 88024, 1460024)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if k0 == 1 {
		b8 = b + 2944
		goto bD
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k2
	Fn1032(m, b+5056, b+1440)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	b8 = b + 5056
bD:
	F = *(*float64)(unsafe.Add(a, uint32(b8)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto bE
	}
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
bF:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if k3 == 1 {
		cb = b + 2928
		goto bG
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k5
	Fn1032(m, b+2704, b+1424)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	cb = b + 2704
bG:
	G = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto bH
	}
	cd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = a5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	nL = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(aN) & 255
	if 1 < uint32((aN+-1)&255) {
		goto bJ
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	es = float64(0)
	if base.F64_gt(er, es)|base.F64_lt(er, es) != 1 {
		goto l
	}
D:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(dD+-1) {
		goto bK
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ev = float64(0)
	if base.F64_gt(eu, ev)|base.F64_lt(eu, ev) == 1 {
		goto E
	}
	goto f
aC:
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = j0
	Fn2643(m, b+5056, b+2016, 32800, 1459304)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = j2
	goto aD
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bS = 0
		goto bL
	}
	ef = float64(4.294967296e+09)
	a2 = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), ef)), C)
	if base.F64_lt(a2, float64(0)) != 0 {
		goto bM
	}
	eg = a2
bN:
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eg))
bL:
	bT = bS
	goto aG
bM:
	eg = base.F64_add(a2, ef)
	goto bN
aH:
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = kp
	Fn2643(m, b+5056, b+1840, 87936, 1459736)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dm
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kq
	if base.I32_wrap_i64(dm) != 7 {
		goto bO
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.I32_trunc_sat_f64_u(nJ) == 0 {
		goto bP
	}
bO:
	kr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ku
	Fn2643(m, b+2928, b+1824, 87840, 1459808)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if gj == 0 {
		goto aq
	}
	kv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ky
	Fn1562(m, b+2912, b+1808, 87840, b+1792, 1459880, 1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if z == 0 {
		goto ap
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dn
	do = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = do
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dn
	Fn1170(m, b+2784, b+1776, b+1760, -1554927784)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if kB == 1 {
		bX = b + 2784
		goto bQ
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = kD
	Fn1032(m, b+5056, b+1744)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	bX = b + 5056
bQ:
	E = *(*float64)(unsafe.Add(a, uint32(bX)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto bR
	}
	bZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
bS:
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_s(bZ | 128)
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dp
	Fn1562(m, b+2896, b+1728, 32800, b+1712, 1459952, 1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto c
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		bV = 0
		goto bT
	}
	eh = float64(4.294967296e+09)
	a3 = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), eh)), D)
	if base.F64_lt(a3, float64(0)) != 0 {
		goto bU
	}
	ei = a3
bV:
	bV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ei))
bT:
	bW = bV
	goto aK
bU:
	ei = base.F64_add(a3, eh)
	goto bV
bP:
	gp = *(*int32)(unsafe.Add(a, _consts[3]))
	b0 = 72
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[5]))))
	aK = b1 * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	gq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[7])))
	if uint32(gq) <= uint32(ae) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6]))) = ae + b2
	gr = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(gr+int32(uint32(ae)>>4)))) = uint8(b0)
	O = ae
bX:
	af = gp + O
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = O + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	dq = 4648119435725373440
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dq
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dq
	b3 = b + 1696
	h = *(*float64)(unsafe.Add(a, uint32(b3)))
	ds = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	dt = ds + -1
	if 3 < uint64(dt) {
		goto m
	}
	switch base.I32_wrap_i64(dt) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bY
	}
	du = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(du) {
		goto bZ
	}
	dv = du
b0:
	ao = dv
F:
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = gw + O
	*(*int32)(unsafe.Add(a, uint32(b7))) = 1
	if ao == 0 {
		goto b1
	}
	dx = ao
b2:
	*(*int64)(unsafe.Add(a, uint32(b7+gv)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = s
	dy = 4648119435725373440
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = s
	dz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dz
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(O)
	dA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dA
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = kH
	Fn798(m, b+2944, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = kJ
	Fn1015(m, b+2384, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kL
	Fn2530(m, b+1552)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		bY = 0
		goto b3
	}
	ej = float64(4.294967296e+09)
	a4 = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), ej)), E)
	if base.F64_lt(a4, float64(0)) != 0 {
		goto b4
	}
	ek = a4
b5:
	bY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ek))
b3:
	bZ = bY
	goto bS
b4:
	ek = base.F64_add(a4, ej)
	goto b5
bW:
	gs = Fn2534(m, b2, b0)
	a = m.M
	O = gs
	goto bX
m:
	ao = ds<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto F
bY:
	if base.F64_ge(h, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto m
	}
b6:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	b6 = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
b7:
	ao = base.I64_extend_i32_u(b6) | -2212217395085312
	goto F
bZ:
	dv = 9221120237041090560
	goto b0
G:
	gt = 0
	b4 = Fn2512(m, gt, 4)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = b4 + gu
	dw = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(h, float64(0))
	if uint64(dw) < 4294967296 {
		goto b8
	}
	b5 = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = b5
	b6 = b4
	goto b7
b8:
	b5 = 1
	goto b9
b1:
	dx = -2243003720663040
	goto b2
k:
	dB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dB
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dC
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dC
	Fn109(m, b+5056, l1, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kV
	goto C
bC:
	if aM&255 == 0 {
		goto k
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kN
	gB = Fn2518(m, b+1536)
	a = m.M
	if gB != 0 {
		goto C
	}
	goto k
bE:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		b9 = 0
		goto ca
	}
	en = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), en)), F)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto cb
	}
	eo = a6
cc:
	b9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eo))
ca:
	ca = b9
	goto bF
cb:
	eo = base.F64_add(a6, en)
	goto cc
bH:
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		cc = 0
		goto cd
	}
	ep = float64(4.294967296e+09)
	a7 = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), ep)), G)
	if base.F64_lt(a7, float64(0)) != 0 {
		goto ce
	}
	eq = a7
cf:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eq))
cd:
	cd = cc
	goto bI
ce:
	eq = base.F64_add(a7, ep)
	goto cf
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 2
	if cd&ca != 0 {
		goto cg
	}
	et = float64(0)
ch:
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = et
	goto D
bJ:
	if aN&255 == 0 {
		goto l
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k7
	gG = Fn2518(m, b+1408)
	a = m.M
	if gG != 0 {
		goto D
	}
	goto l
cg:
	et = float64(1)
	goto ch
E:
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	nM = *(*float64)(unsafe.Add(a, uint32(d)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = nM
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dE
	la = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = la
	Fn2643(m, b+2848, b+1376, 69792, 1460096)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if gJ != 7 {
		goto n
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.I32_trunc_sat_f64_u(nN) != 0 {
		goto n
	}
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dF
	ew = *(*float64)(unsafe.Add(a, uint32(d)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = ew
	if dF != 7 {
		goto ci
	}
	if base.I32_trunc_sat_f64_u(ew) == 0 {
		goto o
	}
ci:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = le
	Fn698(m, b+2752, l1, b+1360, b+1344)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aX
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aX
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lg
	P = b + 1328
	v = b + 1312
	gL = m.G0
	o = gL - 32
	m.G0 = o
	dH = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if dH != aX {
		goto cj
	}
	lh = *(*int64)(unsafe.Add(a, uint32(v)+8))
	nO = *(*float64)(unsafe.Add(a, uint32(P)))
	nP = *(*float64)(unsafe.Add(a, uint32(v)))
	ag = base.B2i32(lh == 1) & base.F64_eq(nO, nP)
p:
	m.G0 = o + 32
	if ag != 0 {
		goto o
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ln
	Fn2643(m, b+2832, b+1296, 96528, 1460168)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lr
	Q = b + 1280
	w = b + 1264
	gO = m.G0
	p = gO - 32
	m.G0 = p
	dI = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if dI != 1 {
		goto ck
	}
	ls = *(*int64)(unsafe.Add(a, uint32(w)+8))
	nS = *(*float64)(unsafe.Add(a, uint32(Q)))
	nT = *(*float64)(unsafe.Add(a, uint32(w)))
	ah = base.B2i32(ls == 1) & base.F64_eq(nS, nT)
q:
	m.G0 = p + 32
	if ah != 0 {
		goto o
	}
	if dg == 0 {
		goto ao
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lA
	Fn1562(m, b+5056, b+1248, 96528, b+1232, 1460240, 1)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = lE
	Fn25(m, b+5056, l1, b+1216, b+1200)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lI = *(*int64)(unsafe.Add(a, uint32(l2)))
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lH
	Fn717(m, b+5056, l1, b+1184, b+1168, b+1152)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	nW = *(*float64)(unsafe.Add(a, uint32(d)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = nW
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3440)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dJ
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lL
	Fn2530(m, b+1136)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	if dD == 0 {
		goto f
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k9
	gH = Fn2518(m, b+1392)
	a = m.M
	if gH == 0 {
		goto f
	}
	goto E
n:
	lM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lR
	Fn65(m, b+5056, l1, b+1120, b+1104, b+1088)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = lT
	goto c
o:
	Fn155(m, b+5056, l1)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto n
cj:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cf = base.I32_wrap_i64(dH)
	if cf&-129 != 67 {
		goto cl
	}
	if ce&-129 == 67 {
		li = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = li
		lj = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = lj
		lk = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(o))) = lk
		ll = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = ll
		gM = Fn2625(m, o+16, o)
		a = m.M
		ag = gM
		goto p
	}
cl:
	if cf != ce {
		ag = 0
		goto p
	}
	nQ = *(*float64)(unsafe.Add(a, uint32(P)))
	nR = *(*float64)(unsafe.Add(a, uint32(v)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(nQ) == base.I32_trunc_sat_f64_u(nR))
	goto p
ck:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = base.I32_wrap_i64(dI)
	if ch&-129 != 67 {
		goto cm
	}
	if cg&-129 == 67 {
		lt = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = lt
		lu = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = lu
		lv = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(p))) = lv
		lw = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = lw
		gP = Fn2625(m, p+16, p)
		a = m.M
		ah = gP
		goto q
	}
cm:
	if ch != cg {
		ah = 0
		goto q
	}
	nU = *(*float64)(unsafe.Add(a, uint32(Q)))
	nV = *(*float64)(unsafe.Add(a, uint32(w)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(nU) == base.I32_trunc_sat_f64_u(nV))
	goto q
bs:
	g3 = Fn2534(m, ck, 7)
	a = m.M
	aj = g3
	goto bt
bu:
	cn = cl
	goto bv
bw:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(cp)
	goto bB
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cD = base.I32_wrap_i64(dR)
	if cD&-129 != 67 {
		goto cn
	}
	if cC&-129 == 67 {
		mW = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = mW
		mX = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = mX
		mY = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(r))) = mY
		mZ = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = mZ
		hS = Fn2625(m, r+16, r)
		a = m.M
		al = hS
		goto i
	}
cn:
	if cD != cC {
		al = 0
		goto i
	}
	n4 = *(*float64)(unsafe.Add(a, uint32(S)))
	n5 = *(*float64)(unsafe.Add(a, uint32(y)))
	al = base.B2i32(base.I32_trunc_sat_f64_u(n4) == base.I32_trunc_sat_f64_u(n5))
	goto i
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		cF = 0
		goto co
	}
	ex = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), ex)), H)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto cp
	}
	ey = a8
cq:
	cF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ey))
co:
	cG = cF
	goto ak
cp:
	ey = base.F64_add(a8, ex)
	goto cq
V:
	h2 = Fn2534(m, cJ, cH)
	a = m.M
	T = h2
	goto W
d:
	ap = dX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
X:
	if base.F64_ge(i, float64(0)) == 0 {
		goto cr
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
cr:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	cN = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
cs:
	ap = base.I64_extend_i32_u(cN) | -2212217395085312
	goto w
Y:
	d0 = 9221120237041090560
	goto Z
H:
	h3 = 0
	cL = Fn2512(m, h3, 4)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = cL + h4
	d1 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(i, float64(0))
	if uint64(d1) < 4294967296 {
		goto ct
	}
	cM = 2
cu:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cM
	cN = cL
	goto cs
ct:
	cM = 1
	goto cu
aa:
	d2 = -2243003720663040
	goto ab
}
func Fn168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bY, a, bZ, b0, b1, b2, b3, b4, e, t, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, U, cp int32
	var cq, cr, cs, ct, cu, cv, B, cw, cx, C, cy, cz, cA, D, cB, cC int32
	var E, cD, cE, cF, g, cG, cH, cI, cJ, cK, V, u, cL, cM, cN, cO int32
	var cP, W, k, cQ, cR, cS, X, cT, cU, cV, cW, cX, cY, Y, Z, cZ int32
	var v, c0, c1, aa, l, ab, F, c2, c3, c4, ac, c5, c6, c7, c8, ad int32
	var ae, c9, da, db, af, ag, dc, G, ah, ai, n, aj, H, dd, de, df int32
	var ak, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, al int32
	var am, an, I, w, du, dv, dw, s, x, ao, dx, ap, dy, J, aq, ar int32
	var dz, dA, as, dB, dC, dD int32
	var c, dE, dF, at, dG, dH, dI, dJ, K, dK, dL, au, dM, dN, dO, av int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, y, aw, d6, d7, L, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, ax, ay, eR, eS, az, aA, N, eT, eU, eV, eW, O, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, aB, aC int64
	var fc, fd, fe, ff, fg, fh, z, aD, fi, fj, fk, fl, fm, aE, aF, aG int64
	var aH, aI, fn, fo, aJ, fp, fq, aK, aL, fr, fs, aM, aN, aO, aP, ft int64
	var fu, fv, fw, fx, fy, aQ, aR, fz, fA, aS, aT, fB, fC, fD, fE, fF int64
	var fG, aU, fH, fI, aV, fJ, fK, fL, fM, fN, fO, aW, fP, aX, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, aY, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, o, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, gp, gq, gr, gs, aZ, a0, gt, a1, gu, gv, gw, gx, gy, gz int64
	var gA, a2, a3, gB, gC, P, gD, a4, gE, gF, gG, gH, a5, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, p, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, a6, a7, g8, a8, g9, ha, hb, hc int64
	var hd, Q, he, a9, hf, hg, hh, hi, hj, hk, ba, bb, hl, hm, R, hn int64
	var bc, ho, hp, hq, hr, q, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, bd, be, hK, bf, hL, hM, hN, hO int64
	var hP, S, hQ, hR, hS, T, hT, hU, hV, hW, hX, bg, bh, hY, hZ, bi int64
	var bj, h0, h1, bk, bl, h2, h3, bm, bn, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, bo, bp, bq, br, bs, bt, bu, bv, A, bw, h int64
	var bx, by, bz, ix, bA, bB, d, iy, iz int64
	var bC, bD, iA, bE, bF, iB, bG, bH, iC, iD, bI, bJ, iE, bK, bL, iF float64
	var iG, i, iH, iI, iJ, j, iK, bM, bN, bO, bP, iL, iM, bQ, bR, bS float64
	var bT, r, iN, bU, bV, bW, bX, iO, f float64
	_, _ = cG, cL
	bY = m.G0
	a = bY - 4720
	m.G0 = a
	if 33030144 <= uint32(a+2672) {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bZ-(a+2672)) < 131073 {
		goto y
	}
	Fn935(m, a+2672)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
y:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = c
	dE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dF
	Fn164(m, a+2656, l1, a+2032)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if 1 < uint64(at+-1) {
		goto R
	}
	bC = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto z
	}
b:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(b, uint32(l0))) = bo
	m.G0 = a + 4720
	return
a:
	return
e:
	al = 72
	am = int32(*(*uint8)(unsafe.Add(b, _consts[4])))
	an = int32(*(*uint16)(unsafe.Add(b, uint32(am<<1)+uint32(_consts[5]))))
	I = am * 12
	w = *(*int32)(unsafe.Add(b, uint32(I)+uint32(_consts[6])))
	du = *(*int32)(unsafe.Add(b, uint32(I)+uint32(_consts[7])))
	if uint32(du) <= uint32(w) {
		goto S
	}
	*(*int32)(unsafe.Add(b, uint32(I)+uint32(_consts[6]))) = w + an
	dv = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(dv+int32(uint32(w)>>4)))) = uint8(al)
	s = w
T:
	x = e + s
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = s + 16
	*(*int32)(unsafe.Add(b, uint32(x))) = 0
	bp = 4636033603912859648
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bp
	bq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bp
	ao = a + 368
	f = *(*float64)(unsafe.Add(b, uint32(ao)))
	br = *(*int64)(unsafe.Add(b, uint32(ao)+8))
	bs = br + -1
	if 3 < uint64(bs) {
		goto f
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto U
	}
	bt = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bt) {
		goto V
	}
	bu = bt
W:
	A = bu
A:
	dz = 0
	dA = *(*int32)(unsafe.Add(b, _consts[3]))
	as = dA + s
	*(*int32)(unsafe.Add(b, uint32(as))) = 1
	if A == 0 {
		goto X
	}
	bw = A
Y:
	*(*int64)(unsafe.Add(b, uint32(as+dz)+16)) = bw
	*(*int32)(unsafe.Add(b, uint32(x))) = 1
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = h
	bx = 4636033603912859648
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bx
	by = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = by
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(s)
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bz
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ix
	Fn798(m, a+2352, a+352, a+336, a+320, a+304)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bB
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	Fn1015(m, a+2128, a+288, a+272, a+256, a+240)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = iz
	Fn2530(m, a+224)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dJ
	Fn2643(m, a+2352, a+2000, 87856, 1161872)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	K = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = K
	*(*float64)(unsafe.Add(b, uint32(l2))) = iA
	if 1 < uint64(K+-1) {
		goto Z
	}
	bE = *(*float64)(unsafe.Add(b, uint32(l2)))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto B
	}
	goto b
R:
	if at == 0 {
		goto b
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dH
	b2 = Fn2518(m, a+2016)
	b = m.M
	if b2 == 0 {
		goto b
	}
	goto z
B:
	e = *(*int32)(unsafe.Add(b, _consts[3]))
	t = e + l1
	au = int64(*(*uint8)(unsafe.Add(b, uint32(t)+704)))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = au
	iB = *(*float64)(unsafe.Add(b, uint32(t)+696))
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = iB
	dM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = au
	Fn1714(m, a+2608, a+1968, a+1952)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(av+-1) {
		goto aa
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto g
	}
C:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dU
	Fn2643(m, a+2352, a+1920, 87856, 1161944)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	iC = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = dV
	*(*float64)(unsafe.Add(b, uint32(l2))) = iC
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dX
	Fn2643(m, a+2624, a+1904, 68448, 1162016)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dZ
	b9 = Fn2624(m, a+1888, 30872, 5)
	b = m.M
	if b9 != 0 {
		goto ab
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d1
	ca = Fn2624(m, a+208, 93288, 8)
	b = m.M
	if ca != 0 {
		goto ac
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d3
	cb = Fn2624(m, a+112, 89432, 6)
	b = m.M
	if cb == 0 {
		goto b
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d5
	Fn2643(m, a+2352, a+96, 4392, 1166048)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = y
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aw
	if y == 0 {
		goto b
	}
	if y != 7 {
		goto ad
	}
	iD = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	if base.I32_trunc_sat_f64_u(iD) == 0 {
		goto b
	}
ad:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d7
	Fn2643(m, a+2352, a+80, 92168, 1166768)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = L
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = d8
	if 1 < uint64(L+-1) {
		goto ae
	}
	bI = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	bJ = float64(0)
	B = base.F64_gt(bI, bJ) | base.F64_lt(bI, bJ)
D:
	z = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = z
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_s(B)
	fi = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fm
	*(*int64)(unsafe.Add(b, uint32(a))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	Fn167(m, a+2592, a, a+48, a+32, a+16, a)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
Z:
	if K == 0 {
		goto b
	}
	dK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dL
	b4 = Fn2518(m, a+1984)
	b = m.M
	if b4 == 0 {
		goto b
	}
	goto B
g:
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 0
	goto C
aa:
	if av == 0 {
		goto g
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dQ
	b6 = Fn2518(m, a+1936)
	b = m.M
	if b6 != 0 {
		goto C
	}
	goto g
h:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aE
	Fn2643(m, a+2352, a+1536, 94168, 1164176)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aG
	C = base.I32_wrap_i64(N)
	if C < 6 {
		goto i
	}
	if base.B2i32(U == 0)&base.B2i32(C == 7) != 0 {
		goto i
	}
	if C|128 == 195 {
		goto i
	}
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aI
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fo
	aJ = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aI
	Fn1158(m, a+2544, a+1520, a+1504)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
af:
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aL
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fs
	Fn1199(m, a+2352, a+1488, a+1472)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aM
	Fn166(m, a+2512, l1, a+1456)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(a)+2520))
	if D < 6 {
		goto j
	}
	iF = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iF) == 0) != 0 {
		goto j
	}
	if D|128 == 195 {
		goto j
	}
	aO = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aP
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aP
	Fn1158(m, a+2352, a+1440, a+1424)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fw
ag:
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aQ
	aR = 4681209238163292160
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aQ
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fA
	Fn1199(m, a+2480, a+1408, a+1392)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+2488))
	if E < 6 {
		goto k
	}
	iG = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iG) == 0) != 0 {
		goto k
	}
	if E|128 == 195 {
		goto k
	}
	aS = 4674111890605998080
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aT
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fC
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aT
	Fn1158(m, a+2352, a+1376, a+1360)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fE
ah:
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aU
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fI
	aV = 4681210887430733824
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aU
	Fn1199(m, a+2448, a+1344, a+1328)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fO
	Fn1713(m, a+2352, a+1312, a+1296, a+1280)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aW
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = fP
	g = base.I32_wrap_i64(aW)
	cG = base.B2i32(g != 72)
	i = float64(0)
ai:
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = i
	aX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aX
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fQ
	if g != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 1
	iH = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	cH = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(iH))))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(cH)
ak:
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if fV != 1 {
		goto al
	}
	iI = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.F64_lt(i, iI) == 0 {
		goto E
	}
am:
	if g != 72 {
		goto an
	}
	if base.F64_gt(i, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto F
	}
	l = base.I32_trunc_sat_f64_u(i)
ao:
	if 2147483646 < uint32(l) {
		goto G
	}
	if base.F64_ne(i, base.F64_convert_i32_u(l)) != 0 {
		goto G
	}
	iM = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	ab = base.I32_trunc_sat_f64_u(iM)
	F = e + ab
	c2 = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(c2) <= uint32(l) {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(c3) <= uint32(l) {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(F)+4))
	p = *(*int64)(unsafe.Add(b, uint32(e+c4+l<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = p
m:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = g8
	if base.I32_wrap_i64(a7) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(ab)
	a8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = g9
	Fn1614(m, a+2352, a+864, l)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = hb
aq:
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hd
n:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = Q
	he = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = he
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bQ = *(*float64)(unsafe.Add(b, uint32(l2)))
	bR = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	if Q != 1 {
		goto ar
	}
	if a9 != 1 {
		goto d
	}
	if base.F64_ne(bR, bQ) != 0 {
		goto d
	}
c:
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = iw
	iO = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	i = base.F64_add(iO, float64(1))
	goto ai
ae:
	if base.B2i32(L == 0) == 0 {
		goto as
	}
	B = 0
	goto D
ac:
	e4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e7
	Fn2643(m, a+2352, a+192, 4392, 1165904)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fb
	Fn2643(m, a+2352, a+176, 93024, 1165976)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aC
	fc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aB
	Fn753(m, a+2352, l1, a+160, a+144, a+128)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
ab:
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ec
	Fn2643(m, a+2592, a+1872, 4392, 1163384)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eg
	Fn2643(m, a+2560, a+1856, 93024, 1163456)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ek
	Fn2643(m, a+2528, a+1840, 93024, 1163528)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eo
	Fn2643(m, a+2496, a+1824, 94136, 1163600)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = es
	Fn2643(m, a+2464, a+1808, 93072, 1163672)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ew
	Fn2643(m, a+2432, a+1792, 68448, 1163744)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ey
	Fn2643(m, a+2416, a+1776, 320, 1163816)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eO
	Fn750(m, a+2352, l1, a+1760, a+1744, a+1728, a+1712, a+1696, a+1680, a+1664, a+1648)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eQ
	Fn2643(m, a+2352, a+1632, 320, 1163888)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ax
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eS
	Fn2643(m, a+2352, a+1616, 68448, 1163960)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = az
	co = Fn2624(m, a+1600, 94152, 5)
	b = m.M
	if co == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if N == 0 {
		goto b
	}
	iE = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	U = base.I32_trunc_sat_f64_u(iE)
	if N != 7 {
		goto at
	}
	if U == 0 {
		goto b
	}
at:
	eT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eU
au:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eW
	Fn2643(m, a+2352, a+1584, 91752, 1164032)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = O
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = eX
	if 1 < uint64(O+-1) {
		goto av
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+2592))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto h
	}
aw:
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = e1
	Fn2643(m, a+2576, a+1552, 91752, 1164104)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = e3
	goto au
av:
	if O == 0 {
		goto h
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eZ
	cq = Fn2518(m, a+1568)
	b = m.M
	if cq == 0 {
		goto h
	}
	goto aw
as:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fh
	cv = Fn2518(m, a+64)
	b = m.M
	B = cv
	goto D
i:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fq
	goto af
j:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fy
	goto ag
k:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fG
	goto ah
aj:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fS
	Fn1721(m, a+2352, a+1264)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fU
	goto ak
E:
	iJ = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	V = base.I32_trunc_sat_f64_u(iJ)
	u = e + V
	cL = base.B2i32(g != 72)
	j = float64(0)
ax:
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = j
	aY = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aY
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = f0
	if g != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 1
	cM = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(cM)
az:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if f5 != 1 {
		goto aA
	}
	iK = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	if base.F64_lt(j, iK) != 0 {
		goto H
	}
	goto b
al:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fZ
	cJ = Fn2637(m, a+1248, a+1232)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == -1 {
		goto am
	}
	goto E
ay:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f2
	Fn1721(m, a+2352, a+1216)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = f4
	goto az
H:
	if g != 72 {
		goto aB
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto I
	}
	k = base.I32_trunc_sat_f64_u(j)
aC:
	if 2147483646 < uint32(k) {
		goto J
	}
	if base.F64_ne(j, base.F64_convert_i32_u(k)) != 0 {
		goto J
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(cQ) <= uint32(k) {
		goto o
	}
	cR = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(cR) <= uint32(k) {
		goto o
	}
	cS = *(*int32)(unsafe.Add(b, uint32(u)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+cS+k<<3)))
	if o == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(o) {
		goto aD
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = o
p:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a0
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gt
	if base.I32_wrap_i64(a0) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(V)
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a1
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gu
	Fn1614(m, a+2352, a+1072, k)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gw
aE:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gy
q:
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gA
	Fn2643(m, a+2352, a+1056, 94240, 1164896)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = a2
	gB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gC
	Fn2643(m, a+2352, a+1040, 94240, 1164968)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = P
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = gD
	bM = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	bN = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if a4 != 1 {
		goto aF
	}
	v = base.B2i32(P == 1) & base.F64_eq(bM, bN)
K:
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_s(v)
	if v == 0 {
		goto L
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if 1 < uint64(a5+-1) {
		goto aG
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto r
	}
aH:
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gL
	Fn749(m, a+2352, l1, a+976)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
aI:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = gN
L:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = gP
	iL = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	j = base.F64_add(iL, float64(1))
	goto ax
aA:
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = f9
	cO = Fn2637(m, a+1200, a+1184)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != -1 {
		goto b
	}
	goto H
o:
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aZ
	goto p
aB:
	if g&-129 != 67 {
		goto aJ
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gj
	Fn1117(m, a+2352, a+1136, a+1120)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gl
	goto q
I:
	if base.F64_gt(j, float64(0)) != 0 {
		goto aK
	}
	W = 0
aL:
	k = W
	goto aC
aK:
	W = -1
	goto aL
J:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gd
	Fn1714(m, a+2352, a+1104, a+1088)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gf
	goto q
aD:
	if o&4398046511104 != 0 {
		X = a + 2352
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto p
aJ:
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gq
	Fn1714(m, a+2352, a+1168, a+1152)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gs
	goto q
aF:
	Y = base.I32_wrap_i64(P)
	Z = base.I32_wrap_i64(a4)
	if Z&-129 != 67 {
		goto aM
	}
	if Y&-129 == 67 {
		gE = *(*int64)(unsafe.Add(b, uint32(a)+2552))
		*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gE
		gF = *(*int64)(unsafe.Add(b, uint32(a)+2544))
		*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gF
		gG = *(*int64)(unsafe.Add(b, uint32(a)+2512))
		*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gG
		gH = *(*int64)(unsafe.Add(b, uint32(a)+2520))
		*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gH
		cZ = Fn2625(m, a+1024, a+1008)
		b = m.M
		v = cZ
		goto K
	}
aM:
	if Z != Y {
		*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 2
		*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 0
		goto L
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(bM) == base.I32_trunc_sat_f64_u(bN))
	goto K
r:
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 0
	goto aI
aG:
	if a5 == 0 {
		goto r
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gJ
	c0 = Fn2518(m, a+992)
	b = m.M
	if c0 != 0 {
		goto aH
	}
	goto r
l:
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = a6
	goto m
an:
	if g&-129 != 67 {
		goto aN
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gZ
	Fn1117(m, a+2352, a+928, a+912)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = g1
	goto n
F:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aO
	}
	aa = 0
aP:
	l = aa
	goto ao
aO:
	aa = -1
	goto aP
G:
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gT
	Fn1714(m, a+2352, a+896, a+880)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gV
	goto n
ap:
	if p&4398046511104 != 0 {
		ac = a + 2352
		*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
aN:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = g5
	Fn1714(m, a+2352, a+960, a+944)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = g7
	goto n
d:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hk
	Fn2643(m, a+2352, a+816, 94240, 1164248)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ba
	hl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hm
	Fn2643(m, a+2352, a+800, 94240, 1164320)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = R
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hn
	bS = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	bT = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if bc != 1 {
		goto aQ
	}
	if R != 1 {
		goto c
	}
	if base.F64_eq(bS, bT) != 0 {
		goto s
	}
	goto c
ar:
	ad = base.I32_wrap_i64(a9)
	ae = base.I32_wrap_i64(Q)
	if ae&-129 != 67 {
		goto aR
	}
	if ad&-129 == 67 {
		goto aS
	}
aR:
	if ae != ad {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bR) != base.I32_trunc_sat_f64_u(bQ) {
		goto d
	}
	goto c
aS:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hi
	c9 = Fn2625(m, a+848, a+832)
	b = m.M
	if c9 != 0 {
		goto c
	}
	goto d
s:
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(l1)
	G = int32(*(*uint8)(unsafe.Add(b, uint32(t)+704)))
	r = *(*float64)(unsafe.Add(b, uint32(t)+696))
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = base.I64_extend_i32_u(G) & 255
	ah = *(*int32)(unsafe.Add(b, uint32(a)+2408))
	if ah != 72 {
		goto aT
	}
	if G&255 != 1 {
		goto t
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto M
	}
	n = base.I32_trunc_sat_f64_u(r)
aU:
	if 2147483646 < uint32(n) {
		goto N
	}
	if base.F64_ne(r, base.F64_convert_i32_u(n)) != 0 {
		goto N
	}
	iN = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	aj = base.I32_trunc_sat_f64_u(iN)
	H = e + aj
	dd = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(dd) <= uint32(n) {
		goto u
	}
	de = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(de) <= uint32(n) {
		goto u
	}
	df = *(*int32)(unsafe.Add(b, uint32(H)+4))
	q = *(*int64)(unsafe.Add(b, uint32(e+df+n<<3)))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto aV
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = q
v:
	be = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = be
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hK
	if base.I32_wrap_i64(be) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(aj)
	bf = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bf
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hL
	Fn1614(m, a+2352, a+656, n)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hN
aW:
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hP
w:
	S = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = S
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = hQ
	if 1 < uint64(S+-1) {
		goto aX
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+2528))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto x
	}
O:
	T = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = T
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = hT
	if 1 < uint64(T+-1) {
		goto aY
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto P
	}
	goto e
aQ:
	af = base.I32_wrap_i64(R)
	ag = base.I32_wrap_i64(bc)
	if ag&-129 != 67 {
		goto aZ
	}
	if af&-129 == 67 {
		goto a0
	}
aZ:
	if ag != af {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bS) == base.I32_trunc_sat_f64_u(bT) {
		goto s
	}
	goto c
a0:
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hr
	dc = Fn2625(m, a+784, a+768)
	b = m.M
	if dc == 0 {
		goto c
	}
	goto s
u:
	bd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bd
	goto v
t:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hH
	Fn1714(m, a+2352, a+720, a+704)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hJ
	goto w
aT:
	if ah&-129 != 67 {
		goto t
	}
	if G&255 != 1 {
		goto t
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hB
	Fn1117(m, a+2352, a+752, a+736)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hD
	goto w
M:
	if base.F64_gt(r, float64(0)) != 0 {
		goto a1
	}
	ai = 0
a2:
	n = ai
	goto aU
a1:
	ai = -1
	goto a2
N:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = hv
	Fn1714(m, a+2352, a+688, a+672)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hx
	goto w
aV:
	if q&4398046511104 != 0 {
		ak = a + 2352
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto v
x:
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 0
	goto O
aX:
	if S == 0 {
		goto x
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hS
	dk = Fn2518(m, a+640)
	b = m.M
	if dk != 0 {
		goto O
	}
	goto x
P:
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hX
	Fn2643(m, a+2352, a+608, 4392, 1164392)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bg
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hZ
	Fn2643(m, a+2352, a+592, 93024, 1164464)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bi
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h1
	Fn2643(m, a+2352, a+576, 93024, 1164536)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bk
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = h3
	Fn2643(m, a+2352, a+560, 94136, 1164608)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bm
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = h5
	Fn2643(m, a+2352, a+544, 93072, 1164680)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h9
	Fn2643(m, a+2352, a+528, 68448, 1164752)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = id
	Fn2643(m, a+2368, a+512, 320, 1164824)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = iu
	Fn750(m, a+2352, l1, a+496, a+480, a+464, a+448, a+432, a+416, a+400, a+384)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
aY:
	if T == 0 {
		goto e
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hV
	dl = Fn2518(m, a+624)
	b = m.M
	if dl == 0 {
		goto e
	}
	goto P
S:
	dw = Fn2534(m, an, al)
	b = m.M
	s = dw
	goto T
f:
	A = br<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto A
U:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
a3:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	ar = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a4:
	A = base.I64_extend_i32_u(ar) | -2212217395085312
	goto A
V:
	bu = 9221120237041090560
	goto W
Q:
	dx = 0
	ap = Fn2512(m, dx, 4)
	b = m.M
	dy = *(*int32)(unsafe.Add(b, _consts[3]))
	J = ap + dy
	bv = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(J)+8)) = bv
	*(*int32)(unsafe.Add(b, uint32(J))) = base.F64_lt(f, float64(0))
	if uint64(bv) < 4294967296 {
		goto a5
	}
	aq = 2
a6:
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = aq
	ar = ap
	goto a4
a5:
	aq = 1
	goto a6
X:
	bw = -2243003720663040
	goto Y
}
func Fn186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var gJ, b, gK, gL, e, L, gM, gN, gO, gP, ae, F, gQ, gR, gS, bZ int32
	var gT, gU, b0, gV, gW, b1, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, b2, ha, b3, b4, aS, af, hb, hc, hd, he, ag, hf, hg int32
	var ah, b5, b6, b7, G, hh, b8, hi, hj, t, hk, U, aT, b9, aU, hl int32
	var hm, hn, aV, aW, aX, ho, hp, ca, cb, hq, hr, hs, cc, cd, aY, ai int32
	var ht, hu, hv, hw, aj, hx, hy, ak, ce, cf, cg, H, hz, ch, hA, hB int32
	var u, hC, V, aZ, ci, a0, hD, hE, hF, a1, a2, a3, hG, hH, cj, ck int32
	var hI, N, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, cl int32
	var hW, cm, cn, a4, al, hX, hY, hZ, h0, am, h1, h2, an, co, cp, cq int32
	var W, h3, h4, cr, h5, h6, v, h7, X, a5, cs, a6, h8, h9, ia, a7 int32
	var a8, a9, ib, ic, ct, cu, id, cv, ie, cw, cx, ba, ao, ig, ih, ii int32
	var ij, ap, ik, il, aq, cy, cz, cA, k, im, in, io, cB, ip, iq, w int32
	var ir, Y, bb, cC, bc, is, it, iu, bd, be, bf, iv, iw, cD, cE, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, bg, O int32
	var iM, iN, d, cF, bh, iO, iP, iQ, cG, cH, iR, iS, iT, iU, iV, iW int32
	var cI, cJ, bi, ar, iX, iY, iZ, i0, as, i1, i2, at, cK, cL, cM, I int32
	var i3, cN, i4, i5, x, i6, Z, bj, cO, bk, i7, i8, i9, bl, bm, bn int32
	var ja, jb, cP, cQ, jc, jd, je, cR, cS, cT, bo, au, jf, jg, jh, P int32
	var av, cU, ji, cV, jj, bp, cW, cX, jk, jl, cY, cZ, jm, c0, jn, bq int32
	var c1, c2, jo, c3, jp, jq, jr, js, c4, c5, c6, br, aw, jt, ju, jv int32
	var Q, ax, c7, jw, c8, jx, bs, c9, da, jy, jz, db, dc, jA, dd, jB int32
	var bt, de, df, jC, dg, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int32
	var dh, jO, di, dj, bu, ay, jP, jQ, jR, jS, az, jT, jU, aA, dk, dl int32
	var dm, f, jV, jW, dn, jX, jY, y, jZ, aa, bv, do, bw, j0, j1, j2 int32
	var bx, by, bz, j3, j4, dp, dq, j5, j6, j7, j8, j9, ab, R, ka, z int32
	var dr, ds, kb, aB, dt, du, dv, bA, aC, kc, kd, ke, S, aD, dw, kf int32
	var dx, kg, bB, dy, dz, kh, ki, dA, dB, kj, dC, kk, bC, dD, dE, kl int32
	var dF, km, kn, ko, dG, kp, dH, dI, bD, aE, kq, kr, ks, kt, aF, ku int32
	var kv, aG, dJ, dK, dL, J, kw, dM, kx, ky, A, kz, ac, bE, dN, bF int32
	var kA, kB, kC, bG, bH, bI, kD, kE, dO, dP, kF, T, dQ, dR, dS, bJ int32
	var aH, kG, kH, kI, ad, aI, dT, kJ, dU, kK, bK, dV, dW, kL, kM, dX int32
	var kN, kO, kP int32
	var c, dY, kQ, dZ, kR, kS, kT, kU, bL, kV, kW, kX, d0, d1, kY, kZ int64
	var k0, k1, d2, d3, k2, k3, bM, d4, d5, d6, d7, k4, k5, d8, d9, k6 int64
	var k7, k8, k9, la, lb, lc, ld, le, lf, ea, eb, lg, lh, ec, ed, li int64
	var lj, lk, ll, bN, lm, ln, bO, ee, ef, lo, eg, lp, lq, lr, ls, lt int64
	var lu, lv, lw, lx, ly, lz, lA, lB, bP, eh, ei, lC, ej, lD, lE, lF int64
	var ek, el, em, en, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, eo int64
	var lR, lS, lT, ep, eq, lU, lV, lW, lX, bQ, bR, lY, lZ, bS, l6, l7 int64
	var l8, l9, ma, aJ, er, mb, mc, md, me, mf, mg, es, et, eu, mh, ev int64
	var mi, mj, mk, ml, ew, ex, ey, mm, ez, mn, mo, mp, eA, eB, mq, mr int64
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, eC, mE, mF, mG int64
	var mH, bT, mI, mJ, mK, mL, mM, mN, mO, mP, eD, mQ, mR, eE, eF, mS int64
	var mT, mU, mV, mW, mX, eG, K, eH, eI, mY, mZ, m0, m1, m2, m3, m4 int64
	var m5, m6, eJ, eK, eL, eM, m7, m8, bU, m9, na, nb, nc, bV, eN, eO int64
	var nd, eP, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, eQ, eR, np int64
	var nq, eS, eT, eU, eV, eW, eX, eY, aK, eZ, nr, ns, e0, e1, e2, e3 int64
	var e4, aL, e5, B, e6, e7, e8, nt, e9, fa, g, nu, nv, fb, fc, fd int64
	var fe, ff, fg, fh, aM, fi, fj, fk, fl, fm, fn, fo, fp, aN, fq, C int64
	var fr, fs, ft, nw, fu, fv, h, nx, ny, fw, nz, nA, nB, aO, fx, nC int64
	var nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int64
	var nT, nU, nV, nW, nX, fy, fz, nY, fA, nZ, n0, n1, fB, fC, fD, n2 int64
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, fE, oh int64
	var oi, fF, fG, oj, ok, fH, ol, om, on, oo, op, oq, or, fI, fJ, fK int64
	var fL, fM, fN, fO, aP, fP, fQ, fR, fS, fT, fU, fV, fW, aQ, fX, D int64
	var fY, fZ, f0, os, f1, f2, i, ot, ou, bW, f3, f4, ov, f5, ow, ox int64
	var oy, f6, f7, f8, f9, ga, gb, gc, gd, ge, aR, gf, E, gg, gh, gi int64
	var oz, j, oA, oB, oC, oD int64
	var oE, gj, gk, gl, gm, oF, gn, gp, bX, gq, oG, oH, gr, gs, gt, gu float64
	var gv, oI, gw, gx, oJ, gy, gz, gA, gB, oK, gC, oL, oM, gD, bY, gE float64
	var oN, l, n, o, p, oO, gF, gG, oP, oQ, oR, oS, oT, oU, oV, oW float64
	var gH, gI, oX, oY, oZ, o0, q, r, o1, s float64
	gJ = m.G0
	b = gJ - 5536
	m.G0 = b
	if 33030144 <= uint32(b+3472) {
		goto A
	}
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gK-(b+3472)) < 131073 {
		goto A
	}
	Fn935(m, b+3472)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
A:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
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
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	L = e + l1
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(L)+400)))
	oE = *(*float64)(unsafe.Add(a, uint32(L)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dY
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = kQ
	Fn2643(m, b+3408, b+2336, 69792, 1447496)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if 1 < uint64(dZ+-1) {
		goto ad
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) == 1 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = 0
ae:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bL
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = kV
	if 1 < uint64(bL+-1) {
		goto af
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) == 1 {
		goto D
	}
E:
	dQ = 72
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR<<1)+uint32(_consts[5]))))
	bJ = dR * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[6])))
	kG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[7])))
	if uint32(kG) <= uint32(aH) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[6]))) = aH + dS
	kH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(kH+int32(uint32(aH)>>4)))) = uint8(dQ)
	ad = aH
ah:
	aI = e + ad
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ad + 16
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	f8 = 4646553731167420416
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = f8
	f9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f8
	dT = b + 144
	s = *(*float64)(unsafe.Add(a, uint32(dT)))
	ga = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	gb = ga + -1
	if 3 < uint64(gb) {
		goto i
	}
	switch base.I32_wrap_i64(gb) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ai
	}
	gc = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(gc) {
		goto aj
	}
	gd = gc
ak:
	aR = gd
F:
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[3]))
	dX = kM + ad
	*(*int32)(unsafe.Add(a, uint32(dX))) = 1
	if aR == 0 {
		goto al
	}
	gf = aR
am:
	*(*int64)(unsafe.Add(a, uint32(dX+kL)+16)) = gf
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = E
	gg = 4646553731167420416
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = E
	gh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gh
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(ad)
	gi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gi
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oz
	Fn798(m, b+3440, b+128, b+112, b+96, b+80)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oB
	Fn1015(m, b+3104, b+64, b+48, b+32, b+16)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b))) = oD
	Fn2530(m, b)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
B:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kU
	Fn177(m, b+3392, b+2304)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto ae
ad:
	if dZ == 0 {
		goto C
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kS
	gN = Fn2518(m, b+2320)
	a = m.M
	if gN == 0 {
		goto C
	}
	goto B
D:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae|128 != 195 {
		goto b
	}
	oF = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = e + base.I32_trunc_sat_f64_u(oF)
	gQ = *(*int32)(unsafe.Add(a, uint32(F)))
	switch gQ + -4 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
b:
	cR = 72
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[5]))))
	bo = cS * 12
	au = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	jf = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	if uint32(jf) <= uint32(au) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6]))) = au + cT
	jg = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(jg+int32(uint32(au)>>4)))) = uint8(cR)
	P = au
ar:
	av = e + P
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	eS = 4646518546795331584
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eS
	eT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eS
	cU = b + 320
	l = *(*float64)(unsafe.Add(a, uint32(cU)))
	eU = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	eV = eU + -1
	if 3 < uint64(eV) {
		goto j
	}
	switch base.I32_wrap_i64(eV) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto as
	}
	eW = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(eW) {
		goto at
	}
	eX = eW
au:
	aK = eX
G:
	jk = 0
	jl = *(*int32)(unsafe.Add(a, _consts[3]))
	cY = jl + P
	*(*int32)(unsafe.Add(a, uint32(cY))) = 1
	if aK == 0 {
		goto av
	}
	eZ = aK
aw:
	*(*int64)(unsafe.Add(a, uint32(cY+jk)+16)) = eZ
	nr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ns
	cZ = b + 304
	n = *(*float64)(unsafe.Add(a, uint32(cZ)))
	e0 = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	e1 = e0 + -1
	if 3 < uint64(e1) {
		goto k
	}
	switch base.I32_wrap_i64(e1) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ax
	}
	e2 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(e2) {
		goto ay
	}
	e3 = e2
az:
	aL = e3
H:
	jo = *(*int32)(unsafe.Add(a, _consts[3]))
	c3 = jo + P
	*(*int32)(unsafe.Add(a, uint32(c3))) = 2
	if aL == 0 {
		goto aA
	}
	e5 = aL
aB:
	*(*int64)(unsafe.Add(a, uint32(c3+8)+16)) = e5
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = B
	e6 = 4646518546795331584
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e6
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e7
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(P)
	e8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e8
	nt = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nt
	Fn798(m, b+5520, b+288, b+272, b+256, b+240)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = fa
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	Fn1015(m, b+2400, b+224, b+208, b+192, b+176)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nv
	Fn2530(m, b+160)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if bL == 0 {
		goto E
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kX
	gP = Fn2518(m, b+2288)
	a = m.M
	if gP == 0 {
		goto E
	}
	goto D
e:
	m.G0 = b + 5536
	return
f:
	f6 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = f6
	goto e
c:
	dG = b + 3392
	kp = 4
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(dH<<1)+uint32(_consts[5]))))
	bD = dH * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	kq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[7])))
	if uint32(kq) <= uint32(aE) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6]))) = aE + dI
	kr = *(*int32)(unsafe.Add(a, _consts[8]))
	ks = 7
	*(*uint8)(unsafe.Add(a, uint32(kr+int32(uint32(aE)>>4)))) = uint8(ks)
	aF = aE
aD:
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dG))) = base.F64_convert_i32_u(aF)
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = kv + aF
	*(*uint16)(unsafe.Add(a, uint32(aG)+2)) = uint16(kp)
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(ku)
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = 65536
	dJ = aF + 16
	dK = 2147483647
	if uint32(dJ) < uint32(dK) {
		goto aE
	}
	dL = dK
aF:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dL
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	J = e + base.I32_trunc_sat_f64_u(o1)
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 117508035
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = bW
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = 4681470372174888960
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = bW
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = bW
	kw = 4
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(kw)
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if dM != 0 {
		goto aG
	}
	kx = 0
	ky = m.G0
	A = ky - 32
	m.G0 = A
	kz = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[25])))
	bE = Fn2603(m, ac, ac)
	a = m.M
	dN = ac << 3
	if dN == kx {
		goto aH
	}
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	kA = *(*int32)(unsafe.Add(a, uint32(bF+bE)+4))
	base.MemoryCopy(m, bF+kA, bF+111592, dN)
aH:
	if ac < 1 {
		goto aI
	}
	kB = 0
	kC = *(*int32)(unsafe.Add(a, _consts[3]))
	bG = 111592
	bH = kB
	bI = kC
aJ:
	f3 = *(*int64)(unsafe.Add(a, uint32(bI+bG)))
	if f3&-8796093022208 != -1618481116086272 {
		dO = bI
		goto aK
	}
	kD = Fn2612(m, base.I32_wrap_i64(f3))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(kD)
	f4 = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = f4
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = f4
	ov = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = ov
	Fn2609(m, bE, bH, A)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, _consts[3]))
	dO = kE
aK:
	dP = bH + 1
	if ac != dP {
		bG = bG + 8
		bH = dP
		bI = dO
		goto aJ
	}
aI:
	m.G0 = A + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(bE)
	f5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f5
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = oy
	Fn1487(m, b+5520, b+1984, 1073816, b+1968)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	T = b + 3392
	goto f
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
d:
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(fE+-1) {
		goto aL
	}
	gH = *(*float64)(unsafe.Add(a, uint32(l3)))
	gI = float64(0)
	if base.F64_gt(gH, gI)|base.F64_lt(gH, gI) == 1 {
		goto J
	}
l:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = or
	goto e
m:
	oO = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = oO
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fw
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nB
	Fn1711(m, b+5520, b+1072, b+1056)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aO
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aO
	if 1 < uint64(aO+-1) {
		goto aM
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	gG = float64(0)
	if base.F64_gt(gF, gG)|base.F64_lt(gF, gG) != 1 {
		goto n
	}
K:
	n5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n8
	Fn2643(m, b+3232, b+848, 97256, 1073672)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	oc = *(*int64)(unsafe.Add(a, uint32(l2)))
	od = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ob
	Fn405(m, b+5520, l1, b+832, b+816, b+800, b+784)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto d
L:
	c4 = 72
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5<<1)+uint32(_consts[5]))))
	br = c5 * 12
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6])))
	jt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[7])))
	if uint32(jt) <= uint32(aw) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6]))) = aw + c6
	ju = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ju+int32(uint32(aw)>>4)))) = uint8(c4)
	Q = aw
aO:
	ax = e + Q
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = Q + 16
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	fb = 4647864349027729408
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fb
	fc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fb
	c7 = b + 528
	o = *(*float64)(unsafe.Add(a, uint32(c7)))
	fd = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	fe = fd + -1
	if 3 < uint64(fe) {
		goto o
	}
	switch base.I32_wrap_i64(fe) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aP
	}
	ff = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ff) {
		goto aQ
	}
	fg = ff
aR:
	aM = fg
M:
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[3]))
	db = jz + Q
	*(*int32)(unsafe.Add(a, uint32(db))) = 1
	if aM == 0 {
		goto aS
	}
	fi = aM
aT:
	*(*int64)(unsafe.Add(a, uint32(db+jy)+16)) = fi
	fj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fj
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fj
	dc = b + 512
	p = *(*float64)(unsafe.Add(a, uint32(dc)))
	fl = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	fm = fl + -1
	if 3 < uint64(fm) {
		goto p
	}
	switch base.I32_wrap_i64(fm) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aU
	}
	fn = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(fn) {
		goto aV
	}
	fo = fn
aW:
	aN = fo
N:
	jC = *(*int32)(unsafe.Add(a, _consts[3]))
	dg = jC + Q
	*(*int32)(unsafe.Add(a, uint32(dg))) = 2
	if aN == 0 {
		goto aX
	}
	fq = aN
aY:
	*(*int64)(unsafe.Add(a, uint32(dg+8)+16)) = fq
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = C
	fr = 4647864349027729408
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fr
	fs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fs
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(Q)
	ft = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ft
	nw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nw
	Fn798(m, b+5520, b+496, b+480, b+464, b+448)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = fv
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	Fn1015(m, b+2592, b+432, b+416, b+400, b+384)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ny
	Fn2530(m, b+368)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn2532(m, 42, 67560)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	eQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = eQ
	eR = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = eR
	np = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	je = Fn2625(m, b+352, b+336)
	a = m.M
	if je != 0 {
		goto I
	}
	goto b
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg == 33 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	if bg != 6 {
		goto a2
	}
	gC = float64(0)
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = gC
	if 4294967294 <= uint32(bg+-7) {
		goto c
	}
a4:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = m4
	Fn187(m, l4, l1, b+2160)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = m6
	Fn165(m, b+5520, l1, b+2144)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eJ
	Fn2643(m, b+5520, b+2128, 104480, 1450016)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eL
	m7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = m8
	Fn1711(m, l5, b+2112, b+2096)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l5)))
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bY
	if 1 < uint64(bU+-1) {
		goto a5
	}
	gE = float64(0)
	if base.F64_gt(bY, gE)|base.F64_lt(bY, gE) != 1 {
		goto q
	}
	T = l5
	goto f
a6:
	if d5 == 0 {
		goto c
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = mV
	iL = Fn2518(m, b+2208)
	a = m.M
	if iL == 0 {
		goto c
	}
	goto O
a7:
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = em
	en = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = en
	lG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = em
	hJ = Fn2625(m, b+1632, b+1616)
	a = m.M
	if hJ == 0 {
		goto b
	}
	lI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lJ
	Fn2643(m, b+3440, b+1600, 88160, 1447856)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lL
	hL = Fn2624(m, b+1584, 88200, 10)
	a = m.M
	if hL == 0 {
		goto r
	}
	lM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lN
	Fn2643(m, b+3424, b+1568, 88152, 1447928)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if lO&4294967167 != 67 {
		goto r
	}
	lP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lQ
	Fn2643(m, b+5520, b+1552, 72968, 1448000)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eo
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = lR
	if eo&4294967167 != 67 {
		goto r
	}
	lS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = lT
	Fn2643(m, b+5520, b+1536, 88152, 1448072)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ep
	Fn178(m, l2, l1, b+1520)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lV
	Fn165(m, b+3424, l1, b+1504)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lX
	Fn2643(m, b+5520, b+1488, 104456, 1448144)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bQ
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lZ
	Fn1711(m, b+3328, b+1472, b+1456)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bS
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = l6
	if 1 < uint64(bS+-1) {
		goto a8
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	gs = float64(0)
	if base.F64_gt(gr, gs)|base.F64_lt(gr, gs) != 1 {
		goto s
	}
	goto d
a9:
	d8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d8
	d9 = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d9
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d8
	g1 = Fn2625(m, b+1952, b+1936)
	a = m.M
	if g1 == 0 {
		goto b
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = k9
	Fn2643(m, b+3440, b+1920, 72968, 1447568)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if la&4294967167 != 67 {
		goto P
	}
	lb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lc
	Fn2643(m, b+3424, b+1904, 88152, 1447640)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if ld&4294967167 != 67 {
		goto P
	}
	le = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lf
	Fn2643(m, b+5520, b+1856, 88152, 1447712)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ea
	Fn178(m, l4, l1, b+1840)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lh
	Fn165(m, b+5520, l1, b+1824)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ec
	Fn2643(m, b+3376, b+1808, 104456, 1447784)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ll
	Fn1711(m, l5, b+1792, b+1776)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bX
	if 1 < uint64(bN+-1) {
		goto ba
	}
	gq = float64(0)
	if base.F64_gt(bX, gq)|base.F64_lt(bX, gq) != 1 {
		goto t
	}
	N = l5
g:
	ek = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ek
	goto e
bb:
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d6
	d7 = 4680793073012178944
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d7
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d6
	g0 = Fn2625(m, b+1664, b+1648)
	a = m.M
	if g0 == 0 {
		goto b
	}
	goto I
ap:
	if ae != 195 {
		goto bc
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	b1 = gV
bd:
	if b1 != 115 {
		goto b
	}
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d0
	d1 = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d1
	kY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d0
	gX = Fn2625(m, b+2272, b+2256)
	a = m.M
	if gX == 0 {
		goto b
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k1
	Fn2643(m, b+5520, b+2240, 88232, 1449872)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d3
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = d2
	*(*int64)(unsafe.Add(a, uint32(l3))) = d3
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k3
	Fn2643(m, b+5520, b+2224, 88248, 1449944)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bM
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = d4
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l4))) = d4
	if bM&4294967167 != 67 {
		goto c
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(d5+-1) {
		goto a6
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	gp = float64(0)
	if base.F64_gt(gn, gp)|base.F64_lt(gn, gp) == 1 {
		goto O
	}
	goto c
ao:
	if ae != 195 {
		goto be
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	b0 = gT
bf:
	switch b0&65535 + -115 {
	case 0:
		goto a9
	case 1:
		goto bb
	default:
		goto b
	}
an:
	if ae != 195 {
		goto bg
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	bZ = gR
bh:
	switch bZ&65535 + -108 {
	case 0:
		goto a7
	case 1:
		goto a0
	default:
		goto b
	}
bg:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	bZ = gS
	goto bh
be:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	b0 = gU
	goto bf
bc:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	b1 = gW
	goto bd
P:
	hs = 4
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[5]))))
	aY = cc * 12
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6])))
	ht = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	if uint32(ht) <= uint32(ai) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6]))) = ai + cd
	hu = *(*int32)(unsafe.Add(a, _consts[8]))
	hv = 7
	*(*uint8)(unsafe.Add(a, uint32(hu+int32(uint32(ai)>>4)))) = uint8(hv)
	aj = ai
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(aj)
	hx = 0
	hy = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = hy + aj
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(hs)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(hx)
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = 65536
	ce = aj + 16
	cf = 2147483647
	if uint32(ce) < uint32(cf) {
		goto bk
	}
	cg = cf
bl:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cg
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = lB
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	H = e + base.I32_trunc_sat_f64_u(oH)
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 117508035
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 4681470372174888960
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = bP
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = bP
	hz = 4
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(hz)
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if ch != 0 {
		goto bm
	}
	hA = 0
	hB = m.G0
	u = hB - 32
	m.G0 = u
	hC = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[29])))
	aZ = Fn2603(m, V, V)
	a = m.M
	ci = V << 3
	if ci == hA {
		goto bn
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	hD = *(*int32)(unsafe.Add(a, uint32(a0+aZ)+4))
	base.MemoryCopy(m, a0+hD, a0+111280, ci)
bn:
	if V < 1 {
		goto bo
	}
	hE = 0
	hF = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = 111280
	a2 = hE
	a3 = hF
bp:
	eh = *(*int64)(unsafe.Add(a, uint32(a3+a1)))
	if eh&-8796093022208 != -1618481116086272 {
		cj = a3
		goto bq
	}
	hG = Fn2612(m, base.I32_wrap_i64(eh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(hG)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ei
	lC = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = lC
	Fn2609(m, aZ, a2, u)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, _consts[3]))
	cj = hH
bq:
	ck = a2 + 1
	if V != ck {
		a1 = a1 + 8
		a2 = ck
		a3 = cj
		goto bp
	}
bo:
	m.G0 = u + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(aZ)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ej
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lF
	Fn1487(m, b+5520, b+1888, 1073240, b+1872)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	N = b + 3408
	goto g
t:
	b2 = b + 3360
	ha = 4
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<1)+uint32(_consts[5]))))
	aS = b3 * 12
	af = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6])))
	hb = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	if uint32(hb) <= uint32(af) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6]))) = af + b4
	hc = *(*int32)(unsafe.Add(a, _consts[8]))
	hd = 7
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(af)>>4)))) = uint8(hd)
	ag = af
bs:
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_convert_i32_u(ag)
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = hg + ag
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(ha)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(hf)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 65536
	b5 = ag + 16
	b6 = 2147483647
	if uint32(b5) < uint32(b6) {
		goto bt
	}
	b7 = b6
bu:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b7
	oG = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	G = e + base.I32_trunc_sat_f64_u(oG)
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 117508035
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bO
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = bO
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = bO
	hh = 4
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(hh)
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if b8 != 0 {
		goto bv
	}
	hi = 0
	hj = m.G0
	t = hj - 32
	m.G0 = t
	hk = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[31])))
	aT = Fn2603(m, U, U)
	a = m.M
	b9 = U << 3
	if b9 == hi {
		goto bw
	}
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	hl = *(*int32)(unsafe.Add(a, uint32(aU+aT)+4))
	base.MemoryCopy(m, aU+hl, aU+111232, b9)
bw:
	if U < 1 {
		goto bx
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = 111232
	aW = hm
	aX = hn
by:
	ee = *(*int64)(unsafe.Add(a, uint32(aX+aV)))
	if ee&-8796093022208 != -1618481116086272 {
		ca = aX
		goto bz
	}
	ho = Fn2612(m, base.I32_wrap_i64(ee))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = base.F64_convert_i32_u(ho)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ef
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ef
	lo = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = lo
	Fn2609(m, aT, aW, t)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, _consts[3]))
	ca = hp
bz:
	cb = aW + 1
	if U != cb {
		aV = aV + 8
		aW = cb
		aX = ca
		goto by
	}
bx:
	m.G0 = t + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(aT)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eg
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lr
	Fn1487(m, b+5520, b+1744, 1073168, b+1728)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
bA:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l5))) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lx = *(*int64)(unsafe.Add(a, uint32(l4)))
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lw
	Fn1718(m, b+5520, b+1712, b+1696, b+1680)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	N = l5
	goto g
ba:
	if bN == 0 {
		goto t
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ln
	g9 = Fn2518(m, b+1760)
	a = m.M
	if g9 != 0 {
		N = l5
		goto g
	}
	goto t
br:
	he = Fn2534(m, b4, 7)
	a = m.M
	ag = he
	goto bs
bt:
	b7 = b5
	goto bu
bv:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(b8)
	goto bA
bi:
	hw = Fn2534(m, cd, 7)
	a = m.M
	aj = hw
	goto bj
bk:
	cg = ce
	goto bl
bm:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(ch)
	N = b + 3408
	goto g
r:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(eF+-1) {
		goto bB
	}
	gA = *(*float64)(unsafe.Add(a, uint32(l3)))
	gB = float64(0)
	if base.F64_gt(gA, gB)|base.F64_lt(gA, gB) == 1 {
		goto Q
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
s:
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ma
	Fn2643(m, b+5520, b+1424, 94816, 1448216)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aJ
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aJ
	if 1 < uint64(aJ+-1) {
		goto bC
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	gu = float64(0)
	if base.F64_gt(gt, gu)|base.F64_lt(gt, gu) != 1 {
		goto v
	}
R:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = mg
	cl = b + 3376
	hW = 2
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[5]))))
	a4 = cm * 12
	al = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6])))
	hX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	if uint32(hX) <= uint32(al) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6]))) = al + cn
	hY = *(*int32)(unsafe.Add(a, _consts[8]))
	hZ = 7
	*(*uint8)(unsafe.Add(a, uint32(hY+int32(uint32(al)>>4)))) = uint8(hZ)
	am = al
bE:
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cl))) = base.F64_convert_i32_u(am)
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[3]))
	an = h2 + am
	*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(hW)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(h1)
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = 65536
	co = am + 16
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto bF
	}
	cq = cp
bG:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cq
	gv = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	W = e + base.I32_trunc_sat_f64_u(gv)
	h3 = 1793
	*(*uint16)(unsafe.Add(a, uint32(W)+16)) = uint16(h3)
	es = 0
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = es
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = es
	h4 = 2
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(h4)
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if cr != 0 {
		goto bH
	}
	h5 = 0
	h6 = m.G0
	v = h6 - 32
	m.G0 = v
	h7 = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[33])))
	a5 = Fn2603(m, X, X)
	a = m.M
	cs = X << 3
	if cs == h5 {
		goto bI
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	h8 = *(*int32)(unsafe.Add(a, uint32(a6+a5)+4))
	base.MemoryCopy(m, a6+h8, a6+111328, cs)
bI:
	if X < 1 {
		goto bJ
	}
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, _consts[3]))
	a7 = 111328
	a8 = h9
	a9 = ia
bK:
	et = *(*int64)(unsafe.Add(a, uint32(a9+a7)))
	if et&-8796093022208 != -1618481116086272 {
		ct = a9
		goto bL
	}
	ib = Fn2612(m, base.I32_wrap_i64(et))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(ib)
	eu = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = eu
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eu
	mh = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = mh
	Fn2609(m, a5, a8, v)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = ic
bL:
	cu = a8 + 1
	if X != cu {
		a7 = a7 + 8
		a8 = cu
		a9 = ct
		goto bK
	}
bJ:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(a5)
	ev = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ev
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mk
	Fn1487(m, b+5520, b+1392, 1073312, b+1376)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
bM:
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	cv = b + 3360
	ie = 4
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[5]))))
	ba = cw * 12
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
	ig = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7])))
	if uint32(ig) <= uint32(ao) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6]))) = ao + cx
	ih = *(*int32)(unsafe.Add(a, _consts[8]))
	ii = 7
	*(*uint8)(unsafe.Add(a, uint32(ih+int32(uint32(ao)>>4)))) = uint8(ii)
	ap = ao
bO:
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cv))) = base.F64_convert_i32_u(ap)
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = il + ap
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(ie)
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(ik)
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = 65536
	cy = ap + 16
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto bP
	}
	cA = cz
bQ:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cA
	oI = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	k = e + base.I32_trunc_sat_f64_u(oI)
	im = 263
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(im)
	in = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(in)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(ml)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4680797471058690048
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ew
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = ew
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = gv
	io = 4
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(io)
	cB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if cB != 0 {
		goto bR
	}
	ip = 0
	iq = m.G0
	w = iq - 32
	m.G0 = w
	ir = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[35])))
	bb = Fn2603(m, Y, Y)
	a = m.M
	cC = Y << 3
	if cC == ip {
		goto bS
	}
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	is = *(*int32)(unsafe.Add(a, uint32(bc+bb)+4))
	base.MemoryCopy(m, bc+is, bc+111360, cC)
bS:
	if Y < 1 {
		goto bT
	}
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = 111360
	be = it
	bf = iu
bU:
	ex = *(*int64)(unsafe.Add(a, uint32(bf+bd)))
	if ex&-8796093022208 != -1618481116086272 {
		cD = bf
		goto bV
	}
	iv = Fn2612(m, base.I32_wrap_i64(ex))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(iv)
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ey
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ey
	mm = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = mm
	Fn2609(m, bb, be, w)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, _consts[3]))
	cD = iw
bV:
	cE = be + 1
	if Y != cE {
		bd = bd + 8
		be = cE
		bf = cD
		goto bU
	}
bT:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(bb)
	ez = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ez
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mp
	Fn1487(m, b+5520, b+1360, 1073384, b+1344)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
bW:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = eB
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ms
	Fn1718(m, b+5520, b+1328, b+1312, b+1296)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = mv
	Fn2643(m, b+3312, b+1280, 97888, 1448288)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = mx
	Fn179(m, b+3296, b+1264)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = mD
	Fn1713(m, b+3344, b+1248, b+1232, b+1216)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(eC+-1) {
		goto bX
	}
	gw = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	gx = float64(0)
	if base.F64_gt(gw, gx)|base.F64_lt(gw, gx) == 1 {
		goto S
	}
	goto m
a8:
	if bS == 0 {
		goto s
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l8
	hT = Fn2518(m, b+1440)
	a = m.M
	if hT != 0 {
		goto d
	}
	goto s
v:
	md = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = me
	goto R
bC:
	if aJ == 0 {
		goto v
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mc
	hV = Fn2518(m, b+1408)
	a = m.M
	if hV != 0 {
		goto R
	}
	goto v
bD:
	h0 = Fn2534(m, cn, 7)
	a = m.M
	am = h0
	goto bE
bF:
	cq = co
	goto bG
bH:
	*(*uint16)(unsafe.Add(a, uint32(W)+6)) = uint16(cr)
	goto bM
bN:
	ij = Fn2534(m, cx, 7)
	a = m.M
	ap = ij
	goto bO
bP:
	cA = cy
	goto bQ
bR:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(cB)
	goto bW
S:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mH
	Fn2643(m, b+5520, b+1184, 98312, 1448360)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bT
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = oJ
	if 1 < uint64(bT+-1) {
		goto bY
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	gz = float64(0)
	if base.F64_gt(gy, gz)|base.F64_lt(gy, gz) != 1 {
		goto w
	}
	goto d
bX:
	if eC == 0 {
		goto m
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mF
	iC = Fn2518(m, b+1200)
	a = m.M
	if iC == 0 {
		goto m
	}
	goto S
w:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mN
	Fn1562(m, b+5520, b+1152, 92000, b+1136, 1073456, 1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mP
	Fn2643(m, b+3264, b+1120, 97256, 1073528)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if iH == 0 {
		goto aZ
	}
	eD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eD
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mR
	eE = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eD
	Fn1562(m, b+3248, b+1104, 98264, b+1088, 1448432, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto d
bY:
	if bT == 0 {
		goto w
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mJ
	iE = Fn2518(m, b+1168)
	a = m.M
	if iE != 0 {
		goto d
	}
	goto w
Q:
	iK = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if iK != 7 {
		goto L
	}
	oK = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(oK) != 0 {
		goto L
	}
	goto u
bB:
	if eF == 0 {
		goto u
	}
	mS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mT
	iJ = Fn2518(m, b+544)
	a = m.M
	if iJ == 0 {
		goto u
	}
	goto Q
a1:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mX
	O = b + 2528
	iM = 0
	iN = m.G0
	d = iN - 48
	m.G0 = d
	cF = *(*int32)(unsafe.Add(a, _consts[3]))
	oL = *(*float64)(unsafe.Add(a, uint32(b+2192)))
	bh = cF + base.I32_trunc_sat_f64_u(oL)
	iO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if iO == iM {
		goto bZ
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if iP != 0 {
		goto b0
	}
bZ:
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = eG
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eG
h:
	eI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eI
	mY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = mY
	cG = base.I32_wrap_i64(eI)
	if cG == 33 {
		goto b1
	}
	if cG != 6 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(O))) = 4665034322607079424
T:
	m.G0 = d + 48
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = m2
	cH = Fn2624(m, b+2176, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	if cH != 0 {
		goto b3
	}
	gD = float64(1)
b4:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = gD
	if cH != 0 {
		goto c
	}
	goto a4
a2:
	gC = float64(1)
	goto a3
b0:
	iQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	K = *(*int64)(unsafe.Add(a, uint32(cF+iQ)))
	if K == 0 {
		eH = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = eH
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = eH
		goto h
	}
	if !(18444492273895866367 < uint64(K)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
		goto h
	}
	if K&4398046511104 != 0 {
		Fn2513(m, d+32, K)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto h
b2:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(O))) = 4665051914793123840
	goto T
b1:
	mZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = m0
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 195
	oM = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(oM))
	goto T
b3:
	gD = float64(0)
	goto b4
q:
	iW = 4
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI<<1)+uint32(_consts[5]))))
	bi = cI * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	iX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[7])))
	if uint32(iX) <= uint32(ar) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6]))) = ar + cJ
	iY = *(*int32)(unsafe.Add(a, _consts[8]))
	iZ = 7
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(ar)>>4)))) = uint8(iZ)
	as = ar
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(as)
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[3]))
	at = i2 + as
	*(*uint16)(unsafe.Add(a, uint32(at)+2)) = uint16(iW)
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(i1)
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = 65536
	cK = as + 16
	cL = 2147483647
	if uint32(cK) < uint32(cL) {
		goto b7
	}
	cM = cL
b8:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cM
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = nc
	oN = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	I = e + base.I32_trunc_sat_f64_u(oN)
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 117508035
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = bV
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = bV
	*(*int64)(unsafe.Add(a, uint32(I)+48)) = bV
	i3 = 4
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(i3)
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if cN != 0 {
		goto b9
	}
	i4 = 0
	i5 = m.G0
	x = i5 - 32
	m.G0 = x
	i6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[37])))
	bj = Fn2603(m, Z, Z)
	a = m.M
	cO = Z << 3
	if cO == i4 {
		goto ca
	}
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	i7 = *(*int32)(unsafe.Add(a, uint32(bk+bj)+4))
	base.MemoryCopy(m, bk+i7, bk+111544, cO)
ca:
	if Z < 1 {
		goto cb
	}
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = 111544
	bm = i8
	bn = i9
cc:
	eN = *(*int64)(unsafe.Add(a, uint32(bn+bl)))
	if eN&-8796093022208 != -1618481116086272 {
		cP = bn
		goto cd
	}
	ja = Fn2612(m, base.I32_wrap_i64(eN))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(ja)
	eO = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = eO
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eO
	nd = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = nd
	Fn2609(m, bj, bm, x)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, _consts[3]))
	cP = jb
cd:
	cQ = bm + 1
	if Z != cQ {
		bl = bl + 8
		bm = cQ
		bn = cP
		goto cc
	}
cb:
	m.G0 = x + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(bj)
	eP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eP
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ng
	Fn1487(m, b+5520, b+2064, 1073744, b+2048)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
ce:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	nm = *(*int64)(unsafe.Add(a, uint32(l4)))
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = nl
	Fn1718(m, b+5520, b+2032, b+2016, b+2000)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	T = l5
	goto f
a5:
	if bU == 0 {
		goto q
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = na
	iV = Fn2518(m, b+2080)
	a = m.M
	if iV != 0 {
		T = l5
		goto f
	}
	goto q
b5:
	i0 = Fn2534(m, cJ, 7)
	a = m.M
	as = i0
	goto b6
b7:
	cM = cK
	goto b8
b9:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(cN)
	goto ce
aq:
	jh = Fn2534(m, cT, cR)
	a = m.M
	P = jh
	goto ar
j:
	aK = eU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto G
as:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cf
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto j
	}
cf:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	cX = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cg:
	aK = base.I64_extend_i32_u(cX) | -2212217395085312
	goto G
at:
	eX = 9221120237041090560
	goto au
U:
	ji = 0
	cV = Fn2512(m, ji, 4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = cV + jj
	eY = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(l, float64(0))
	if uint64(eY) < 4294967296 {
		goto ch
	}
	cW = 2
ci:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cW
	cX = cV
	goto cg
ch:
	cW = 1
	goto ci
av:
	eZ = -2243003720663040
	goto aw
k:
	aL = e0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto H
ax:
	if base.F64_ge(n, float64(0)) == 0 {
		goto cj
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto k
	}
cj:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	c2 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ck:
	aL = base.I64_extend_i32_u(c2) | -2212217395085312
	goto H
ay:
	e3 = 9221120237041090560
	goto az
V:
	jm = 0
	c0 = Fn2512(m, jm, 4)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = c0 + jn
	e4 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(n, float64(0))
	if uint64(e4) < 4294967296 {
		goto cl
	}
	c1 = 2
cm:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = c1
	c2 = c0
	goto ck
cl:
	c1 = 1
	goto cm
aA:
	e5 = -2243003720663040
	goto aB
aN:
	jv = Fn2534(m, c6, c4)
	a = m.M
	Q = jv
	goto aO
o:
	aM = fd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto M
aP:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cn
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto o
	}
cn:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	da = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
co:
	aM = base.I64_extend_i32_u(da) | -2212217395085312
	goto M
aQ:
	fg = 9221120237041090560
	goto aR
W:
	jw = 0
	c8 = Fn2512(m, jw, 4)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[3]))
	bs = c8 + jx
	fh = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.F64_lt(o, float64(0))
	if uint64(fh) < 4294967296 {
		goto cp
	}
	c9 = 2
cq:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = c9
	da = c8
	goto co
cp:
	c9 = 1
	goto cq
aS:
	fi = -2243003720663040
	goto aT
p:
	aN = fl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto N
aU:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cr
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto p
	}
cr:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	df = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cs:
	aN = base.I64_extend_i32_u(df) | -2212217395085312
	goto N
aV:
	fo = 9221120237041090560
	goto aW
X:
	jA = 0
	dd = Fn2512(m, jA, 4)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, _consts[3]))
	bt = dd + jB
	fp = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(bt))) = base.F64_lt(p, float64(0))
	if uint64(fp) < 4294967296 {
		goto ct
	}
	de = 2
cu:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = de
	df = dd
	goto cs
ct:
	de = 1
	goto cu
aX:
	fq = -2243003720663040
	goto aY
n:
	nE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nF
	Fn2643(m, b+3248, b+1024, 88152, 1448504)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nJ
	Fn2643(m, b+5520, b+1008, 72824, 1448576)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	oP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	nL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = nM
	Fn2643(m, b+5520, b+992, 72912, 1448648)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	nO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = nP
	Fn2643(m, b+5520, b+976, 73248, 1448720)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	nR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nS
	Fn2643(m, b+5520, b+960, 111392, 1448792)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	oS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	nU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nV
	Fn2643(m, b+5520, b+944, 73192, 1448864)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	oT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	dh = b + 3216
	jO = 8
	di = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[5]))))
	bu = di * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6])))
	jP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7])))
	if uint32(jP) <= uint32(ay) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6]))) = ay + dj
	jQ = *(*int32)(unsafe.Add(a, _consts[8]))
	jR = 7
	*(*uint8)(unsafe.Add(a, uint32(jQ+int32(uint32(ay)>>4)))) = uint8(jR)
	az = ay
cw:
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dh))) = base.F64_convert_i32_u(az)
	jT = 0
	jU = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = jU + az
	*(*uint16)(unsafe.Add(a, uint32(aA)+2)) = uint16(jO)
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(jT)
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = 65536
	dk = az + 16
	dl = 2147483647
	if uint32(dk) < uint32(dl) {
		goto cx
	}
	dm = dl
cy:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dm
	oU = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	f = e + base.I32_trunc_sat_f64_u(oU)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679765029640208384
	jV = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(jV)
	oV = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = oV
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(nT)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(nX)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(nK)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(nN)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(nQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(nW)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = oP
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = oQ
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = oR
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = oS
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = oT
	jW = 8
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(jW)
	dn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if dn != 0 {
		goto cz
	}
	jX = 0
	jY = m.G0
	y = jY - 32
	m.G0 = y
	jZ = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[40])))
	bv = Fn2603(m, aa, aa)
	a = m.M
	do = aa << 3
	if do == jX {
		goto cA
	}
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	j0 = *(*int32)(unsafe.Add(a, uint32(bw+bv)+4))
	base.MemoryCopy(m, bw+j0, bw+111424, do)
cA:
	if aa < 1 {
		goto cB
	}
	j1 = 0
	j2 = *(*int32)(unsafe.Add(a, _consts[3]))
	bx = 111424
	by = j1
	bz = j2
cC:
	fy = *(*int64)(unsafe.Add(a, uint32(bz+bx)))
	if fy&-8796093022208 != -1618481116086272 {
		dp = bz
		goto cD
	}
	j3 = Fn2612(m, base.I32_wrap_i64(fy))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(j3)
	fz = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = fz
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = fz
	nY = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = nY
	Fn2609(m, bv, by, y)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, _consts[3]))
	dp = j4
cD:
	dq = by + 1
	if aa != dq {
		bx = bx + 8
		by = dq
		bz = dp
		goto cC
	}
cB:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(bv)
	fA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fA
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n1
	Fn1487(m, b+5520, b+928, 1073600, b+912)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
cE:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = fC
	oW = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = oW
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = fD
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fB
	Fn1718(m, b+3264, b+896, b+880, b+864)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto K
aM:
	if aO == 0 {
		goto n
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nD
	jH = Fn2518(m, b+1040)
	a = m.M
	if jH != 0 {
		goto K
	}
	goto n
cv:
	jS = Fn2534(m, dj, 7)
	a = m.M
	az = jS
	goto cw
cx:
	dm = dk
	goto cy
cz:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(dn)
	goto cE
cF:
	dt = 72
	du = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du<<1)+uint32(_consts[5]))))
	bA = du * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6])))
	kc = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[7])))
	if uint32(kc) <= uint32(aC) {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6]))) = aC + dv
	kd = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(kd+int32(uint32(aC)>>4)))) = uint8(dt)
	S = aC
cH:
	aD = e + S
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = S + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	fI = 4647855552934707200
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fI
	fJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fI
	dw = b + 720
	q = *(*float64)(unsafe.Add(a, uint32(dw)))
	fK = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	fL = fK + -1
	if 3 < uint64(fL) {
		goto x
	}
	switch base.I32_wrap_i64(fL) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cI
	}
	fM = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(fM) {
		goto cJ
	}
	fN = fM
cK:
	aP = fN
Y:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[3]))
	dA = ki + S
	*(*int32)(unsafe.Add(a, uint32(dA))) = 1
	if aP == 0 {
		goto cL
	}
	fP = aP
cM:
	*(*int64)(unsafe.Add(a, uint32(dA+kh)+16)) = fP
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fQ
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fQ
	dB = b + 704
	r = *(*float64)(unsafe.Add(a, uint32(dB)))
	fS = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	fT = fS + -1
	if 3 < uint64(fT) {
		goto y
	}
	switch base.I32_wrap_i64(fT) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cN
	}
	fU = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(fU) {
		goto cO
	}
	fV = fU
cP:
	aQ = fV
Z:
	kl = *(*int32)(unsafe.Add(a, _consts[3]))
	dF = kl + S
	*(*int32)(unsafe.Add(a, uint32(dF))) = 2
	if aQ == 0 {
		goto cQ
	}
	fX = aQ
cR:
	*(*int64)(unsafe.Add(a, uint32(dF+8)+16)) = fX
	*(*int32)(unsafe.Add(a, uint32(aD))) = 2
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = D
	fY = 4647855552934707200
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fY
	fZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(S)
	f0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f0
	os = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = os
	Fn798(m, b+5520, b+688, b+672, b+656, b+640)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = f2
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	Fn1015(m, b+2752, b+624, b+608, b+592, b+576)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ou
	Fn2530(m, b+560)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	fF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fF
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fF
	oj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ok
	ab = b + 752
	R = b + 736
	ka = m.G0
	z = ka - 32
	m.G0 = z
	fH = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if fH != 1 {
		goto cS
	}
	ol = *(*int64)(unsafe.Add(a, uint32(R)+8))
	oX = *(*float64)(unsafe.Add(a, uint32(ab)))
	oY = *(*float64)(unsafe.Add(a, uint32(R)))
	aB = base.B2i32(ol == 1) & base.F64_eq(oX, oY)
z:
	m.G0 = z + 32
	if aB != 0 {
		goto cF
	}
	goto l
aL:
	if fE == 0 {
		goto l
	}
	oh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = oi
	j9 = Fn2518(m, b+768)
	a = m.M
	if j9 == 0 {
		goto l
	}
	goto J
cS:
	dr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ds = base.I32_wrap_i64(fH)
	if ds&-129 != 67 {
		goto cT
	}
	if dr&-129 == 67 {
		om = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = om
		on = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = on
		oo = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(z))) = oo
		op = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = op
		kb = Fn2625(m, z+16, z)
		a = m.M
		aB = kb
		goto z
	}
cT:
	if ds != dr {
		aB = 0
		goto z
	}
	oZ = *(*float64)(unsafe.Add(a, uint32(ab)))
	o0 = *(*float64)(unsafe.Add(a, uint32(R)))
	aB = base.B2i32(base.I32_trunc_sat_f64_u(oZ) == base.I32_trunc_sat_f64_u(o0))
	goto z
cG:
	ke = Fn2534(m, dv, dt)
	a = m.M
	S = ke
	goto cH
x:
	aP = fK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto Y
cI:
	if base.F64_ge(q, float64(0)) == 0 {
		goto cU
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto x
	}
cU:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	dz = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cV:
	aP = base.I64_extend_i32_u(dz) | -2212217395085312
	goto Y
cJ:
	fN = 9221120237041090560
	goto cK
aa:
	kf = 0
	dx = Fn2512(m, kf, 4)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, _consts[3]))
	bB = dx + kg
	fO = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(bB))) = base.F64_lt(q, float64(0))
	if uint64(fO) < 4294967296 {
		goto cW
	}
	dy = 2
cX:
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = dy
	dz = dx
	goto cV
cW:
	dy = 1
	goto cX
cL:
	fP = -2243003720663040
	goto cM
y:
	aQ = fS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto Z
cN:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cY
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto y
	}
cY:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	dE = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cZ:
	aQ = base.I64_extend_i32_u(dE) | -2212217395085312
	goto Z
cO:
	fV = 9221120237041090560
	goto cP
ab:
	kj = 0
	dC = Fn2512(m, kj, 4)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, _consts[3]))
	bC = dC + kk
	fW = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(bC))) = base.F64_lt(r, float64(0))
	if uint64(fW) < 4294967296 {
		goto c0
	}
	dD = 2
c1:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = dD
	dE = dC
	goto cZ
c0:
	dD = 1
	goto c1
cQ:
	fX = -2243003720663040
	goto cR
aC:
	kt = Fn2534(m, dI, 7)
	a = m.M
	aF = kt
	goto aD
aE:
	dL = dJ
	goto aF
aG:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(dM)
	T = b + 3392
	goto f
ag:
	kI = Fn2534(m, dS, dQ)
	a = m.M
	ad = kI
	goto ah
i:
	aR = ga<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto F
ai:
	if base.F64_ge(s, float64(0)) == 0 {
		goto c2
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto i
	}
c2:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	dW = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
c3:
	aR = base.I64_extend_i32_u(dW) | -2212217395085312
	goto F
aj:
	gd = 9221120237041090560
	goto ak
ac:
	kJ = 0
	dU = Fn2512(m, kJ, 4)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, _consts[3]))
	bK = dU + kK
	ge = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(bK))) = base.F64_lt(s, float64(0))
	if uint64(ge) < 4294967296 {
		goto c4
	}
	dV = 2
c5:
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dV
	dW = dU
	goto c3
c4:
	dV = 1
	goto c5
al:
	gf = -2243003720663040
	goto am
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cu, b, cv, cw, t, Z, cx, cy, cz, cA, aa, ab, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, ac, cL, cM, x, cN, cO, cP, cQ, cR, cS int32
	var ad, ae, cT, y, af, ag, e, ah, z, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, u, f, c2, c3, c4, ai, c5, c6, aj, c7, c8, c9, da, db, ak int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, al, am, do, dp int32
	var dq, dr, ds, an, dt, du, ao, ap, dv, dw, dx, dy, dz, aq, ar, dA int32
	var dB, dC, dD, dE, l, h, dF, d, as, at, dG, v, dH, dI, au, av int32
	var dJ, dK, dL, dM, dN, aw, ax, dO, dP, dQ, dR, dS, ay, az, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var c, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aA, aB, ej, ek int64
	var el, em, aC, en, eo, ep, eq, er, es, et, eu, ev, ew, aD, ex, ey int64
	var ez, eA, eB, eC, aE, aF, eD, eE, A, eF, eG, eH, aG, eI, eJ, aH int64
	var eK, eL, aI, aJ, eM, eN, eO, eP, eQ, eR, eS, eT, aK, aL, eU, eV int64
	var eW, eX, B, C, aM, aN, eY, eZ, aO, aP, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, g, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, aQ, aR, fq, aS, fr, fs, ft, fu, fv, aT, fw int64
	var fx, aU, aV, fy, fz, fA, fB, fC, fD, aW, aX, aY, fE, fF, fG, aZ int64
	var a0, a1, fH, fI, fJ, fK, fL, fM, a2, a3, a4, fN, fO, fP, a5, a6 int64
	var fQ, fR, a7, a8, a9, fS, fT, fU, fV, fW, fX, ba, bb, bc, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, bd, be, bf, f7, f8, f9, bg, ga, gb int64
	var gc, gd, ge, gf, D, bh, gg, gh, gi, gj, gk, gl, gm, gn, bi, bj int64
	var bk, bl, gp, gq, gr, gs, E, bm, gt, gu, gv, gw, gx, gy, gz, i int64
	var bn, gA, gB, gC, gD, gE, gF, gG, gH, F, G, bo, bp, gI, gJ, gK int64
	var gL, gM, gN, bq, br, gO, gP, gQ, n, bs, gR, gS, gT, gU, gV, gW int64
	var gX, gY, H, I, bt, bu, gZ, g0, g1, g2, g3, g4, bv, bw, g5, g6 int64
	var g7, w, g8, g9, ha, bx, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, by, bz, bA, bB, ho, hp, hq, hr, hs, ht, hu, hv, bC int64
	var bD, bE, bF, hw, hx, hy, hz, J, K, hA, bG, hB, hC, hD, o, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, L, N, bH, bI, hM, hN, hO, hP, O int64
	var P, hQ, bJ, hR, hS, hT, p, hU, hV, hW, hX, bK, hY, hZ, h0, h1 int64
	var h2, h3, Q, R, bL, bM, h4, h5, bN, h6, h7, h8, h9, ia, ib, S int64
	var T, bO, bP, ic, id, bQ, ie, ig, ih, ii, bR, bS, ij, ik, il, im int64
	var in, io, ip, iq, bT, bU, bV, ir, is, it, bW, iu, iv, iw, ix, iy int64
	var iz, bX, bY int64
	var iA, bZ, b0, b1, b2, b3, b4, iB, iC, b5, b6, j, iD, b7, b8, iE float64
	var iF, b9, ca, iG, iH, iI, iJ, cb, cc, U, cd, V, iK, iL, k, ce float64
	var cf, iM, iN, q, cg, ch, iO, iP, W, iQ, iR, iS, iT, ci, cj, X float64
	var ck, iU, iV, r, Y, cl, iW, iX, s, cm, cn, co, cp, cq, cr, iY float64
	var cs, ct, iZ float64
	cu = m.G0
	b = cu - 4816
	m.G0 = b
	if 33030144 <= uint32(b+2736) {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cv-(b+2736)) < 131073 {
		goto y
	}
	Fn935(m, b+2736)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
y:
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
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = t + l1
z:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d9
	Fn2643(m, b+4800, b+2080, 72672, 1451672)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if ea != 1 {
		goto g
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.F64_ne(iA, float64(1)) != 0 {
		goto g
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ee
	Fn2643(m, b+2704, b+2064, 94288, 1451744)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eg
	Fn1730(m, b+2688, b+2048)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ei
	Fn1730(m, b+2512, b+2032)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if aB != 1 {
		goto Q
	}
	if aA != 1 {
		goto h
	}
	if base.F64_eq(bZ, b0) != 0 {
		goto i
	}
h:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aC+-1) {
		goto R
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) != 1 {
		goto j
	}
b:
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iz
	Fn2643(m, b+4800, b+16, 97008, 1454192)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bY
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn658(m, l2, b)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d7 != 7 {
		goto z
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iZ) != 0 {
		goto z
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 4816
	return
a:
	return
i:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aD+-1) {
		goto S
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto k
	}
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(l1)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+784)))
	j = *(*float64)(unsafe.Add(a, uint32(Z)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(y) & 255
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af != 72 {
		goto U
	}
	if y&255 != 1 {
		goto l
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto A
	}
	e = base.I32_trunc_sat_f64_u(j)
V:
	if 2147483646 < uint32(e) {
		goto B
	}
	if base.F64_ne(j, base.F64_convert_i32_u(e)) != 0 {
		goto B
	}
	iD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = base.I32_trunc_sat_f64_u(iD)
	z = t + ah
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cU) <= uint32(e) {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(cV) <= uint32(e) {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = *(*int64)(unsafe.Add(a, uint32(t+cW+e<<3)))
	if g == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(g) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = g
n:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aR
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fq
	if base.I32_wrap_i64(aR) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ah)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aS
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fr
	Fn1614(m, b+4800, b+1872, e)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ft
X:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fv
o:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(aT+-1) {
		goto Y
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		goto p
	}
	goto b
Q:
	aa = base.I32_wrap_i64(aA)
	ab = base.I32_wrap_i64(aB)
	if ab&-129 != 67 {
		goto Z
	}
	if aa&-129 == 67 {
		goto aa
	}
Z:
	if ab != aa {
		goto h
	}
	if base.I32_trunc_sat_f64_u(bZ) != base.I32_trunc_sat_f64_u(b0) {
		goto h
	}
	goto i
aa:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = em
	cB = Fn2625(m, b+2016, b+2000)
	a = m.M
	if cB != 0 {
		goto i
	}
	goto h
j:
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eq
	Fn2643(m, b+2672, b+80, 94288, 1451816)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = es
	cE = Fn2624(m, b+64, 109808, 5)
	a = m.M
	if cE == 0 {
		goto g
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eu
	Fn2643(m, b+2656, b+48, 68448, 1451888)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ew
	cG = Fn2624(m, b+32, 92728, 6)
	a = m.M
	if cG != 0 {
		goto b
	}
	goto g
R:
	if aC == 0 {
		goto j
	}
	en = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	cC = Fn2518(m, b+96)
	a = m.M
	if cC != 0 {
		goto b
	}
	goto j
k:
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eA
	cI = Fn2624(m, b+368, 30872, 5)
	a = m.M
	if cI == 0 {
		goto C
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eC
	Fn2643(m, b+4800, b+352, 68448, 1451960)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	cK = Fn2624(m, b+336, 92728, 6)
	a = m.M
	if cK == 0 {
		goto C
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eE
	ac = 320
	Fn2643(m, b+4800, b+ac, ac, 1452032)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = A
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eF
	if A == 0 {
		goto ab
	}
	if A != 7 {
		goto D
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.I32_trunc_sat_f64_u(iB) != 0 {
		goto D
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
ac:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	Fn2643(m, b+4800, b+224, 68448, 1452176)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	cQ = Fn2624(m, b+208, 92728, 6)
	a = m.M
	if cQ == 0 {
		goto b
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eX
	Fn2643(m, b+4800, b+192, 95928, 1452248)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = C
	aM = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eY
	Fn1713(m, b+2464, b+176, b+160, b+144)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if aP != 1 {
		goto ad
	}
	if aO != 1 {
		goto b
	}
	if base.F64_eq(b5, b6) != 0 {
		goto q
	}
	goto b
S:
	if aD == 0 {
		goto k
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ey
	cH = Fn2518(m, b+1984)
	a = m.M
	if cH != 0 {
		goto T
	}
	goto k
C:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	goto f
D:
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eH
	Fn2643(m, b+2624, b+304, 320, 1452104)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if x < 6 {
		goto r
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iC) == 0) != 0 {
		goto r
	}
	if x|128 == 195 {
		goto r
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aG
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eJ
	aH = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	Fn1158(m, b+2608, b+288, b+272)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
ae:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eN
	Fn1199(m, b+4800, b+256, b+240)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eP
	goto ac
r:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eL
	goto ae
q:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	goto f
ad:
	ad = base.I32_wrap_i64(aO)
	ae = base.I32_wrap_i64(aP)
	if ae&-129 != 67 {
		goto af
	}
	if ad&-129 == 67 {
		goto ag
	}
af:
	if ae != ad {
		goto b
	}
	if base.I32_trunc_sat_f64_u(b5) == base.I32_trunc_sat_f64_u(b6) {
		goto q
	}
	goto b
ag:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e3
	cT = Fn2625(m, b+128, b+112)
	a = m.M
	if cT == 0 {
		goto b
	}
	goto q
m:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aQ
	goto n
l:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fn
	Fn1714(m, b+4800, b+1936, b+1920)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fp
	goto o
U:
	if af&-129 != 67 {
		goto l
	}
	if y&255 != 1 {
		goto l
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fh
	Fn1117(m, b+4800, b+1968, b+1952)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fj
	goto o
A:
	if base.F64_gt(j, float64(0)) != 0 {
		goto ah
	}
	ag = 0
ai:
	e = ag
	goto V
ah:
	ag = -1
	goto ai
B:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fb
	Fn1714(m, b+4800, b+1904, b+1888)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fd
	goto o
W:
	if g&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto n
p:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u|128 != 195 {
		goto e
	}
	iE = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = t + base.I32_trunc_sat_f64_u(iE)
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	switch c2 + -4 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
e:
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = im
	goto f
Y:
	if aT == 0 {
		goto p
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fx
	c1 = Fn2518(m, b+1856)
	a = m.M
	if c1 != 0 {
		goto b
	}
	goto p
am:
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iq
	Fn2643(m, b+4800, b+448, 97112, 1452320)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	iY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iY
	bT = 4681462125837680640
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bV
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	it = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = is
	Fn1713(m, b+2352, b+432, b+416, b+400)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(bW+-1) {
		goto an
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) != 1 {
		goto b
	}
E:
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ix
	goto f
ao:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bR
	bS = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bS
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	d1 = Fn2625(m, b+480, b+464)
	a = m.M
	if d1 != 0 {
		goto am
	}
	goto e
F:
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if bB != 1 {
		goto ap
	}
	if bA != 1 {
		goto c
	}
	if base.F64_eq(ci, cj) != 0 {
		goto s
	}
c:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(bK+-1) {
		goto aq
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto G
	}
d:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ii
	goto f
H:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hn
	Fn2643(m, b+4800, b+1728, 88248, 1453544)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = by
	goto F
t:
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hl
	goto f
ar:
	if aZ == 0 {
		goto t
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hj
	dH = Fn2518(m, b+1152)
	a = m.M
	if dH != 0 {
		goto b
	}
	goto t
as:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a8
	a9 = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a9
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a8
	dg = Fn2625(m, b+1136, b+1120)
	a = m.M
	if dg == 0 {
		goto e
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fX
	Fn2643(m, b+4800, b+1104, 95928, 1452392)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iI
	ba = 4680794722279620608
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bc
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fZ
	Fn1713(m, b+2640, b+1088, b+1072, b+1056)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f2
	dj = Fn2624(m, b+1040, 88200, 10)
	a = m.M
	if dj == 0 {
		goto u
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f6
	Fn2643(m, b+4800, b+1024, 97112, 1452464)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iJ
	bd = 4681474220465586176
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bf
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f8
	Fn1713(m, b+2304, b+1008, b+992, b+976)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(bg+-1) {
		goto at
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto b
	}
u:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gf
	Fn2643(m, b+4800, b+944, 88160, 1452536)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = U
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if bh != 1 {
		goto au
	}
	if D != 1 {
		goto b
	}
	if base.F64_ne(cd, U) != 0 {
		goto b
	}
I:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gn
	Fn2643(m, b+2576, b+896, 95928, 1452608)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bi = 4680794172523806720
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gp
	Fn1713(m, b+2544, b+880, b+864, b+848)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gs
	Fn2643(m, b+4800, b+832, 88152, 1452680)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	V = float64(0)
	E = 7
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if bm == 0 {
		k = V
		i = E
		goto v
	}
	if bm != 7 {
		goto av
	}
	iK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(iK) == 0 {
		k = V
		i = E
		goto v
	}
av:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gu
	Fn2643(m, b+2528, b+816, 88152, 1452752)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gw
	an = 0
	dt = Fn2624(m, b+800, an, an)
	a = m.M
	if dt != 0 {
		k = V
		i = E
		goto v
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gy
	Fn2643(m, b+4800, b+784, 88152, 1452824)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	k = iL
	i = gz
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = k
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if bn != 1 {
		goto aw
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(ce, k) != 0 {
		goto b
	}
J:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gH
	Fn2643(m, b+4800, b+736, 95928, 1452896)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = F
	bo = 4679937103209955328
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gI
	Fn1713(m, b+4800, b+720, b+704, b+688)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gN
	Fn2643(m, b+4800, b+672, 72824, 1452968)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cf = float64(0)
	bq = 7
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if br == 0 {
		q = cf
		n = bq
		goto K
	}
	if br != 7 {
		goto ax
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(iM) == 0 {
		q = cf
		n = bq
		goto K
	}
ax:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gP
	Fn2643(m, b+4800, b+656, 72824, 1453040)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	q = iN
	n = gQ
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = q
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if bs != 1 {
		goto ay
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(cg, q) != 0 {
		goto b
	}
L:
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gY
	Fn2643(m, b+4800, b+608, 95928, 1453112)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = H
	bt = 4680793073012178944
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gZ
	Fn1713(m, b+4800, b+592, b+576, b+560)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g4
	Fn2643(m, b+4800, b+544, 88136, 1453184)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ch = float64(0)
	bv = 7
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if bw == 0 {
		W = ch
		w = bv
		goto M
	}
	if bw != 7 {
		goto az
	}
	iO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(iO) == 0 {
		W = ch
		w = bv
		goto M
	}
az:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g6
	Fn2643(m, b+4800, b+528, 88136, 1453256)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	W = iP
	w = g7
M:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = w
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ha
	l = b + 512
	h = b + 496
	dF = m.G0
	d = dF - 32
	m.G0 = d
	bx = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if bx != 1 {
		goto aA
	}
	hb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	iQ = *(*float64)(unsafe.Add(a, uint32(l)))
	iR = *(*float64)(unsafe.Add(a, uint32(h)))
	v = base.B2i32(hb == 1) & base.F64_eq(iQ, iR)
w:
	m.G0 = d + 32
	if v == 0 {
		goto b
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hh
	goto f
al:
	if u != 195 {
		goto aB
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ak = da
aC:
	if ak != 115 {
		goto e
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a0
	a1 = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a1
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a0
	dc = Fn2625(m, b+1840, b+1824)
	a = m.M
	if dc == 0 {
		goto e
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fM
	Fn2643(m, b+4800, b+1808, 95928, 1453400)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iG
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a3
	a4 = 4680800769593573376
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a2
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fO
	Fn1713(m, b+4800, b+1792, b+1776, b+1760)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a5
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fR
	Fn2643(m, b+4800, b+1744, 88248, 1453472)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if a7 == 0 {
		goto aD
	}
	if a7 != 7 {
		goto H
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(iH) != 0 {
		goto H
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	goto F
ak:
	if u != 195 {
		goto aE
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aj = c5
aF:
	if aj != 115 {
		goto e
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aU
	aV = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aV
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aU
	c7 = Fn2625(m, b+1248, b+1232)
	a = m.M
	if c7 == 0 {
		goto e
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fD
	Fn2643(m, b+4800, b+1216, 97112, 1453328)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iF
	aW = 4681474220465586176
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aY
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fF
	Fn1713(m, b+2224, b+1200, b+1184, b+1168)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(aZ+-1) {
		goto ar
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto b
	}
	goto t
aj:
	if u != 195 {
		goto aG
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ai = c3
aH:
	switch ai&65535 + -108 {
	case 0:
		goto as
	case 1:
		goto ao
	default:
		goto e
	}
aG:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ai = c4
	goto aH
aE:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aj = c6
	goto aF
aB:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ak = db
	goto aC
at:
	if bg == 0 {
		goto u
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gb
	dm = Fn2518(m, b+960)
	a = m.M
	if dm != 0 {
		goto b
	}
	goto u
au:
	al = base.I32_wrap_i64(D)
	am = base.I32_wrap_i64(bh)
	if am&-129 != 67 {
		goto aI
	}
	if al&-129 == 67 {
		goto aJ
	}
aI:
	if am != al {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cd) != base.I32_trunc_sat_f64_u(U) {
		goto b
	}
	goto I
aJ:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gj
	do = Fn2625(m, b+928, b+912)
	a = m.M
	if do == 0 {
		goto b
	}
	goto I
aw:
	ao = base.I32_wrap_i64(i)
	ap = base.I32_wrap_i64(bn)
	if ap&-129 != 67 {
		goto aK
	}
	if ao&-129 == 67 {
		goto aL
	}
aK:
	if ap != ao {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ce) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto J
aL:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gD
	dv = Fn2625(m, b+768, b+752)
	a = m.M
	if dv == 0 {
		goto b
	}
	goto J
ay:
	aq = base.I32_wrap_i64(n)
	ar = base.I32_wrap_i64(bs)
	if ar&-129 != 67 {
		goto aM
	}
	if aq&-129 == 67 {
		goto aN
	}
aM:
	if ar != aq {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cg) != base.I32_trunc_sat_f64_u(q) {
		goto b
	}
	goto L
aN:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gU
	dA = Fn2625(m, b+640, b+624)
	a = m.M
	if dA == 0 {
		goto b
	}
	goto L
aA:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = base.I32_wrap_i64(bx)
	if at&-129 != 67 {
		goto aO
	}
	if as&-129 == 67 {
		hc = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hd
		he = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(d))) = he
		hf = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = hf
		dG = Fn2625(m, d+16, d)
		a = m.M
		v = dG
		goto w
	}
aO:
	if at != as {
		v = 0
		goto w
	}
	iS = *(*float64)(unsafe.Add(a, uint32(l)))
	iT = *(*float64)(unsafe.Add(a, uint32(h)))
	v = base.B2i32(base.I32_trunc_sat_f64_u(iS) == base.I32_trunc_sat_f64_u(iT))
	goto w
s:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hv
	Fn2643(m, b+2560, b+1680, 95928, 1453616)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bE
	bF = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bC
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hw
	Fn1713(m, b+4800, b+1664, b+1648, b+1632)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hz
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	X = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	Fn2643(m, b+4800, b+1616, 68448, 1453688)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = K
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hA
	ck = float64(0)
	bG = 7
	if K == 0 {
		r = ck
		o = bG
		goto N
	}
	if K != 7 {
		goto aP
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(iU) == 0 {
		r = ck
		o = bG
		goto N
	}
aP:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hC
	Fn2643(m, b+4800, b+1600, 68448, 1453760)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	r = iV
	o = hD
N:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = J
	if J != 1 {
		goto aQ
	}
	if o != 1 {
		goto c
	}
	if base.F64_eq(X, r) != 0 {
		goto x
	}
	goto c
ap:
	au = base.I32_wrap_i64(bA)
	av = base.I32_wrap_i64(bB)
	if av&-129 != 67 {
		goto aR
	}
	if au&-129 == 67 {
		goto aS
	}
aR:
	if av != au {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ci) == base.I32_trunc_sat_f64_u(cj) {
		goto s
	}
	goto c
aS:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hr
	dJ = Fn2625(m, b+1712, b+1696)
	a = m.M
	if dJ == 0 {
		goto c
	}
	goto s
x:
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hL
	Fn2643(m, b+4800, b+1552, 95928, 1453832)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = L
	bH = 4679937103209955328
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = L
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hM
	Fn1713(m, b+4800, b+1536, b+1520, b+1504)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hP
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	Fn2643(m, b+4800, b+1488, 72824, 1453904)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = P
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hQ
	cl = float64(0)
	bJ = 7
	if P == 0 {
		s = cl
		p = bJ
		goto O
	}
	if P != 7 {
		goto aT
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(iW) == 0 {
		s = cl
		p = bJ
		goto O
	}
aT:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hS
	Fn2643(m, b+4800, b+1472, 72824, 1453976)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	iX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	s = iX
	p = hT
O:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = O
	if O != 1 {
		goto aU
	}
	if p != 1 {
		goto c
	}
	if base.F64_ne(Y, s) != 0 {
		goto c
	}
	goto d
aQ:
	aw = base.I32_wrap_i64(o)
	ax = base.I32_wrap_i64(J)
	if ax&-129 != 67 {
		goto aV
	}
	if aw&-129 == 67 {
		goto aW
	}
aV:
	if ax != aw {
		goto c
	}
	if base.I32_trunc_sat_f64_u(X) == base.I32_trunc_sat_f64_u(r) {
		goto x
	}
	goto c
aW:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hH
	dO = Fn2625(m, b+1584, b+1568)
	a = m.M
	if dO == 0 {
		goto c
	}
	goto x
aU:
	ay = base.I32_wrap_i64(p)
	az = base.I32_wrap_i64(O)
	if az&-129 != 67 {
		goto aX
	}
	if ay&-129 == 67 {
		goto aY
	}
aX:
	if az != ay {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(s) {
		goto c
	}
	goto d
aY:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hX
	dT = Fn2625(m, b+1456, b+1440)
	a = m.M
	if dT != 0 {
		goto d
	}
	goto c
G:
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h3
	Fn2643(m, b+4800, b+1408, 97112, 1454048)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = R
	bL = 4680799670081945600
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Q
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h4
	Fn1713(m, b+2144, b+1392, b+1376, b+1360)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(bN+-1) {
		goto aZ
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto P
	}
	goto d
aq:
	if bK == 0 {
		goto d
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hZ
	dU = Fn2518(m, b+1424)
	a = m.M
	if dU == 0 {
		goto d
	}
	goto G
P:
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ib
	Fn2643(m, b+4800, b+1328, 97112, 1454120)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = T
	bO = 4681462125837680640
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ic
	Fn1713(m, b+2112, b+1312, b+1296, b+1280)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(bQ+-1) {
		goto a0
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) != 1 {
		goto b
	}
	goto d
aZ:
	if bN == 0 {
		goto d
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h7
	dX = Fn2518(m, b+1344)
	a = m.M
	if dX == 0 {
		goto d
	}
	goto P
a0:
	if bQ == 0 {
		goto b
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ig
	d0 = Fn2518(m, b+1264)
	a = m.M
	if d0 == 0 {
		goto b
	}
	goto d
an:
	if bW == 0 {
		goto b
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iv
	d4 = Fn2518(m, b+384)
	a = m.M
	if d4 == 0 {
		goto b
	}
	goto E
	goto E
}
func Fn1391(m *base.Module) int32 {
	b := m.M
	var cB, cC, a, cD, cE, v, cF, j, w, x, cG, y, cH, k, z, A int32
	var cI, cJ, cK, cL, B, C, D, l, h, cM, cN, cO, g, n, E, F int32
	var G, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, H, eU, o, I, J, eV, K, eW, p, L, N, eX, eY, eZ int32
	var e0, e1, e2 int32
	var c, d, e, f float64
	var O, P, Q, R, S, q, T, U, V, W, X, r, Y, Z, aa, e3 int64
	var e4, e5, ab, s, ac, ad, ae, af, ag, ah, e6, e7, ai, aj, ak, al int64
	var e8, e9, am, an, i, fa, fb, ao, ap, fc, fd, fe, ff, aq, ar, as int64
	var at, fg, fh, fi, fj, fk, au, av, fl, fm, fn, fo, aw, ax, fp, fq int64
	var fr, fs, ay, az, ft, fu, fv, fw, aA, aB, fx, fy, fz, fA, aC, aD int64
	var fB, fC, fD, fE, aE, aF, fF, fG, fH, fI, aG, aH, fJ, fK, fL, fM int64
	var aI, aJ, fN, fO, fP, fQ, aK, aL, fR, fS, fT, fU, aM, aN, aO, aP int64
	var fV, fW, fX, fY, fZ, aQ, aR, f0, f1, f2, f3, aS, aT, aU, aV, f4 int64
	var f5, aW, aX, aY, aZ, f6, f7, a0, a1, f8, f9, ga, gb, a2, a3, gc int64
	var gd, ge, gf, a4, a5, gg, gh, gi, gj, a6, a7, a8, a9, gk, gl, ba int64
	var bb, gm, gn, gp, gq, bc, bd, be, bf, gr, gs, bg, bh, bi, bj, gt int64
	var gu, bk, bl, gv, gw, gx, gy, bm, bn, bo, bp, gz, gA, bq, br, bs int64
	var bt, gB, gC, bu, bv, bw, bx, gD, gE, by, bz, bA, bB, gF, gG, bC int64
	var bD, bE, bF, gH, gI, bG, bH, bI, bJ, gJ, gK, bK, bL, bM, bN, gL int64
	var gM, gN, gO, bO, bP, gP, gQ, gR, gS, bQ, bR, gT, gU, gV, gW, bS int64
	var bT, gX, gY, gZ, g0, bU, bV, g1, g2, g3, g4, bW, bX, bY, bZ, g5 int64
	var g6, b0, b1, b2, b3, g7, g8, b4, b5, b6, b7, g9, ha, hb, hc, hd int64
	var b8, b9, he, hf, hg, hh, ca, cb, cc, cd, hi, hj, hk, hl, hm, ce int64
	var cf, hn, ho, hp, hq, cg, ch, ci, cj, hr, hs, ht, hu, hv, ck, cl int64
	var hw, hx, hy, hz, cm, hA, hB, hC, hD, hE, cn, hF, hG, hH, hI, hJ int64
	var co, cp, cq, cr, cs, t, ct, cu, cv, cw, cx, u, cy, cz, cA, hK int64
	var hL, hM, hN, hO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cI, cU, c4, c8, dc, dg, dk, do, ds, dw, dI, dM, dQ, dV, d1, ee
	_, _, _, _, _, _ = ei, em, eq, eX, e0, e1
	cB = 0
	cC = m.G0
	a = cC - 4016
	m.G0 = a
	cD = *(*int32)(unsafe.Add(b, _consts[45]))
	if cD == cB {
		goto o
	}
	c = *(*float64)(unsafe.Add(b, _consts[47]))
	O = *(*int64)(unsafe.Add(b, _consts[48]))
	P = O + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	Q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Q) {
		goto q
	}
	R = Q
r:
	q = R
f:
	d = *(*float64)(unsafe.Add(b, _consts[49]))
	T = *(*int64)(unsafe.Add(b, _consts[50]))
	U = T + -1
	if 3 < uint64(U) {
		goto c
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	V = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(V) {
		goto t
	}
	W = V
u:
	r = W
g:
	if q == r {
		goto h
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(b, _consts[45]))
	*(*float64)(unsafe.Add(b, uint32(a)+3904)) = base.F64_convert_i32_u(cJ)
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = Y
	Z = 4675957970629033984
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = Z
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aa
	e3 = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = e3
	e4 = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = e5
	Fn1191(m, a+4000, a+2480, a+2464, a+2448)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
v:
	e0 = 8
	hN = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, _consts[50])) = hN
	e1 = 0
	hO = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, _consts[49])) = hO
h:
	e2 = *(*int32)(unsafe.Add(b, _consts[45]))
	m.G0 = a + 4016
	return e2
o:
	cL = *(*int32)(unsafe.Add(b, _consts[3]))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[46])))
	C = 7
	D = int32(*(*uint16)(unsafe.Add(b, uint32(B<<1)+uint32(_consts[5]))))
	l = B * 12
	h = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[6])))
	cM = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[7])))
	if uint32(cM) <= uint32(h) {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[6]))) = h + D
	cN = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(cN+int32(uint32(h)>>4)))) = uint8(C)
	g = h
x:
	n = cL + g
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 281474984050688
	E = g + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto y
	}
	G = F
z:
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(b, _consts[45])) = g
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(g)
	ab = 4675959070140661760
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = ab
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = s
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = s
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ad
	Fn1343(m, a+4000, a+2432, a+2416, a+2400, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ae = 4675961269163917312
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = af
	ag = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = ag
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ah
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = e7
	Fn1343(m, a+4000, a+2384, a+2368, a+2352, 0)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ai = 4675963468187172864
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aj
	ak = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ak
	al = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = al
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = e9
	Fn1343(m, a+4000, a+2336, a+2320, a+2304, 0)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	am = 4657900691166068736
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = an
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = i
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fb
	Fn1343(m, a+4000, a+2288, a+2272, a+2256, 0)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = 4674569287443152896
	cT = *(*int32)(unsafe.Add(b, _consts[51]))
	if cT != 0 {
		goto A
	}
	cU = Fn1345(m)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
A:
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = ao
	ap = 4678142700233424896
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ap
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ao
	Fn1343(m, a+4000, a+2240, a+2224, a+2208, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = 4674589078652452864
	cX = *(*int32)(unsafe.Add(b, _consts[52]))
	if cX != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(b, _consts[52])) = 1
	aq = 4678143799745052672
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = ar
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = as
	Fn1160(m, a+4000, a+2192)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	cZ = Fn1347(m)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(cZ)
	at = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = at
	fg = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fk
	Fn1547(m, a+3936, a+2176, a+2160, a+2144, 0)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
B:
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = au
	av = 4678143799745052672
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = av
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = au
	Fn1343(m, a+4000, a+2128, a+2112, a+2096, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 4674602272791986176
	c3 = *(*int32)(unsafe.Add(b, _consts[53]))
	if c3 != 0 {
		goto C
	}
	c4 = Fn1348(m)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
C:
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = aw
	ax = 4678144899256680448
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ax
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aw
	Fn1343(m, a+4000, a+2080, a+2064, a+2048, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = 4674584680605941760
	c7 = *(*int32)(unsafe.Add(b, _consts[54]))
	if c7 != 0 {
		goto D
	}
	c8 = Fn1342(m)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
D:
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ay
	az = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = az
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fw
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ay
	Fn1343(m, a+4000, a+2032, a+2016, a+2000, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = 4675964567698800640
	db = *(*int32)(unsafe.Add(b, _consts[55]))
	if db != 0 {
		goto E
	}
	dc = Fn1340(m)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
E:
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = aA
	aB = 4678141600721797120
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = aB
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fA
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aA
	Fn1343(m, a+4000, a+1984, a+1968, a+1952, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = 4675967866233683968
	df = *(*int32)(unsafe.Add(b, _consts[56]))
	if df != 0 {
		goto F
	}
	dg = Fn1377(m)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
F:
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aC
	aD = 4678162491442724864
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aD
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aC
	Fn1343(m, a+4000, a+1936, a+1920, a+1904, 10)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = 4675970065256939520
	dj = *(*int32)(unsafe.Add(b, _consts[57]))
	if dj != 0 {
		goto G
	}
	dk = Fn1364(m)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
G:
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aE
	aF = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aF
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fI
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aE
	Fn1343(m, a+4000, a+1888, a+1872, a+1856, 10)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = 4675973363791822848
	dn = *(*int32)(unsafe.Add(b, _consts[58]))
	if dn != 0 {
		goto H
	}
	do = Fn1375(m)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
H:
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aG
	aH = 4678161391931097088
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = aH
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fM
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aG
	Fn1343(m, a+4000, a+1840, a+1824, a+1808, 10)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = 4675975562815078400
	dr = *(*int32)(unsafe.Add(b, _consts[59]))
	if dr != 0 {
		goto I
	}
	ds = Fn1362(m)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
I:
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aI
	aJ = 4678154794861330432
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aJ
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aI
	Fn1343(m, a+4000, a+1792, a+1776, a+1760, 10)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = 4675977761838333952
	dv = *(*int32)(unsafe.Add(b, _consts[60]))
	if dv != 0 {
		goto J
	}
	dw = Fn1379(m)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
J:
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aK
	aL = 4678163590954352640
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aL
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fU
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aK
	Fn1343(m, a+4000, a+1744, a+1728, a+1712, 10)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = 4674580282559430656
	dz = *(*int32)(unsafe.Add(b, _consts[61]))
	if dz != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(b, _consts[61])) = 1
	aM = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = aM
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aN
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = aO
	Fn1160(m, a+4000, a+1696)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	dB = Fn1350(m)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(dB)
	aP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aP
	fV = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fZ
	Fn1547(m, a+3936, a+1680, a+1664, a+1648, 0)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
K:
	aQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = aQ
	aR = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = aR
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = f3
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aQ
	Fn1343(m, a+4000, a+1632, a+1616, a+1600, 10)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aS = 4675979960861589504
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = aT
	aU = 4678067933442736128
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = aU
	aV = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aV
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = f5
	Fn1343(m, a+4000, a+1584, a+1568, a+1552, 10)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aW = 4675983259396472832
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aX
	aY = 4678069032954363904
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aZ
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = f7
	Fn1343(m, a+4000, a+1536, a+1520, a+1504, 10)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = 4675878805791834112
	dH = *(*int32)(unsafe.Add(b, _consts[62]))
	if dH != 0 {
		goto L
	}
	dI = Fn1351(m)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
L:
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a0
	a1 = 4678148197791563776
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = a1
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gb
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a0
	Fn1343(m, a+4000, a+1488, a+1472, a+1456, 10)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = 4674608869861752832
	dL = *(*int32)(unsafe.Add(b, _consts[63]))
	if dL != 0 {
		goto M
	}
	dM = Fn1353(m)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
M:
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = a2
	a3 = 4678149297303191552
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = a3
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a2
	Fn1343(m, a+4000, a+1440, a+1424, a+1408, 10)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4674593476698963968
	dP = *(*int32)(unsafe.Add(b, _consts[64]))
	if dP != 0 {
		goto N
	}
	dQ = Fn1356(m)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
N:
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = a4
	a5 = 4678150396814819328
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = a5
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a4
	Fn1343(m, a+4000, a+1392, a+1376, a+1360, 10)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	a6 = 4675986557931356160
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = a7
	a8 = 4678993722233323520
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = a8
	a9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = a9
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gl
	Fn1343(m, a+4000, a+1344, a+1328, a+1312, 10)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 4674564889396641792
	dU = *(*int32)(unsafe.Add(b, _consts[65]))
	if dU != 0 {
		goto O
	}
	dV = Fn1358(m)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
O:
	ba = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ba
	bb = 4678151496326447104
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bb
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ba
	Fn1343(m, a+4000, a+1296, a+1280, a+1264, 10)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bc = 4675988756954611712
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bd
	be = 4678070132465991680
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = be
	bf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bf
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = gs
	Fn1343(m, a+4000, a+1248, a+1232, a+1216, 10)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bg = 4675992055489495040
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bh
	bi = 4678071231977619456
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bi
	bj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bj
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gu
	Fn1343(m, a+4000, a+1200, a+1184, a+1168, 10)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 4674626462047797248
	d0 = *(*int32)(unsafe.Add(b, _consts[66]))
	if d0 != 0 {
		goto P
	}
	d1 = Fn1360(m)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
P:
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bk
	bl = 4678152595838074880
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bl
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bk
	Fn1343(m, a+4000, a+1152, a+1136, a+1120, 10)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bm = 4675995354024378368
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bm
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bn
	bo = 4678072331489247232
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bo
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bp
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gA
	Fn1343(m, a+4000, a+1104, a+1088, a+1072, 10)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bq = 4675998652559261696
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bq
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = br
	bs = 4678073431000875008
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bs
	bt = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bt
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gC
	Fn1343(m, a+4000, a+1056, a+1040, a+1024, 10)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bu = 4676001951094145024
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bu
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bv
	bw = 4678074530512502784
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bw
	bx = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bx
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gE
	Fn1343(m, a+4000, a+1008, a+992, a+976, 10)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	by = 4676005249629028352
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = by
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bz
	bA = 4678075630024130560
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bA
	bB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bB
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gG
	Fn1343(m, a+4000, a+960, a+944, a+928, 10)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bC = 4676008548163911680
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bC
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bD
	bE = 4678076729535758336
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bE
	bF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bF
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gI
	Fn1343(m, a+4000, a+912, a+896, a+880, 10)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bG = 4676011846698795008
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bG
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bH
	bI = 4678077829047386112
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bI
	bJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bJ
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gK
	Fn1343(m, a+4000, a+864, a+848, a+832, 10)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4676015145233678336
	ea = *(*int32)(unsafe.Add(b, _consts[67]))
	if ea != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(b, _consts[67])) = 1
	bK = 4678153695349702656
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bK
	bL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bL
	Fn1160(m, a+4000, a+816)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
Q:
	bM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bM
	bN = 4678153695349702656
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bN
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bM
	Fn1343(m, a+4000, a+800, a+784, a+768, 10)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4674604471815241728
	ed = *(*int32)(unsafe.Add(b, _consts[68]))
	if ed != 0 {
		goto R
	}
	ee = Fn1367(m)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
R:
	bO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bO
	bP = 4678156993884585984
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bP
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bO
	Fn1343(m, a+4000, a+752, a+736, a+720, 10)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = 4674611068885008384
	eh = *(*int32)(unsafe.Add(b, _consts[69]))
	if eh != 0 {
		goto S
	}
	ei = Fn1369(m)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
S:
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bQ
	bR = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bR
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bQ
	Fn1343(m, a+4000, a+704, a+688, a+672, 10)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = 4674597874745475072
	el = *(*int32)(unsafe.Add(b, _consts[70]))
	if el != 0 {
		goto T
	}
	em = Fn1371(m)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
T:
	bS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bS
	bT = 4678159192907841536
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bT
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bS
	Fn1343(m, a+4000, a+656, a+640, a+624, 10)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4674630860094308352
	ep = *(*int32)(unsafe.Add(b, _consts[71]))
	if ep != 0 {
		goto U
	}
	eq = Fn1373(m)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
U:
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bU
	bV = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bV
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bU
	Fn1343(m, a+4000, a+608, a+592, a+576, 10)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bW = 4676017344256933888
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bW
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bX
	bY = 4678992622721695744
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bY
	bZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bZ
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = g6
	Fn1343(m, a+4000, a+560, a+544, a+528, 10)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b0 = 4676019543280189440
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b1
	b2 = 4678991523210067968
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = b2
	b3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b3
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = g8
	Fn1343(m, a+4000, a+512, a+496, a+480, 10)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 4674613267908263936
	ev = *(*int32)(unsafe.Add(b, _consts[72]))
	if ev != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(b, _consts[72])) = 1
	b4 = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = b4
	b5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b5
	b6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = b6
	Fn1160(m, a+4000, a+464)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	ex = Fn1382(m)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(ex)
	b7 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b7
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = hd
	Fn1547(m, a+3936, a+448, a+432, a+416, 0)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
V:
	b8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = b8
	b9 = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = b9
	he = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b8
	Fn1343(m, a+4000, a+400, a+384, a+368, 10)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4674622064001286144
	eB = *(*int32)(unsafe.Add(b, _consts[73]))
	if eB != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(b, _consts[73])) = 1
	ca = 4678165789977608192
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ca
	cb = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cb
	cc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = cc
	Fn1160(m, a+4000, a+352)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eD = Fn1383(m)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eD)
	cd = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cd
	hi = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hm
	Fn1547(m, a+3936, a+336, a+320, a+304, 0)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
W:
	ce = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ce
	cf = 4678165789977608192
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = cf
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hq
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ce
	Fn1343(m, a+4000, a+288, a+272, a+256, 10)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4674617665954775040
	eH = *(*int32)(unsafe.Add(b, _consts[74]))
	if eH != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(b, _consts[74])) = 1
	cg = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = cg
	ch = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ch
	ci = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ci
	Fn1160(m, a+4000, a+240)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eJ = Fn1385(m)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eJ)
	cj = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cj
	hr = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hv
	Fn1547(m, a+3936, a+224, a+208, a+192, 0)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
X:
	ck = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ck
	cl = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = cl
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hz
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ck
	Fn1343(m, a+4000, a+176, a+160, a+144, 10)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4674061313071120384
	eN = Fn1355(m)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(eN)
	cm = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cm
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hE
	Fn1343(m, a+4000, a+128, a+112, a+96, 10)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4675470886977929216
	eQ = Fn1366(m)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(eQ)
	cn = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cn
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hJ
	Fn1343(m, a+4000, a+80, a+64, a+48, 10)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, _consts[47]))
	co = *(*int64)(unsafe.Add(b, _consts[48]))
	cp = co + -1
	if 3 < uint64(cp) {
		goto d
	}
	switch base.I32_wrap_i64(cp) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Y
	}
	cq = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cq) {
		goto Z
	}
	cr = cq
aa:
	t = cr
i:
	f = *(*float64)(unsafe.Add(b, _consts[49]))
	ct = *(*int64)(unsafe.Add(b, _consts[50]))
	cu = ct + -1
	if 3 < uint64(cu) {
		goto e
	}
	switch base.I32_wrap_i64(cu) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ab
	}
	cv = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cv) {
		goto ac
	}
	cw = cv
ad:
	u = cw
j:
	if t == u {
		goto h
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(b, _consts[45]))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(eY)
	cy = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cy
	cz = 4675957970629033984
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cz
	cA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cA
	hK = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, uint32(a))) = hK
	hL = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hM
	Fn1191(m, a+4000, a+32, a+16, a)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto v
b:
	q = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
p:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
af:
	q = base.I64_extend_i32_u(x) | -2212217395085312
	goto f
q:
	R = 9221120237041090560
	goto r
k:
	cE = 0
	v = Fn2512(m, cE, 4)
	b = m.M
	cF = *(*int32)(unsafe.Add(b, _consts[3]))
	j = v + cF
	S = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(b, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(S) < 4294967296 {
		goto ag
	}
	w = 2
ah:
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = w
	x = v
	goto af
ag:
	w = 1
	goto ah
c:
	r = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
ai:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	A = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aj:
	r = base.I64_extend_i32_u(A) | -2212217395085312
	goto g
t:
	W = 9221120237041090560
	goto u
l:
	cG = 0
	y = Fn2512(m, cG, 4)
	b = m.M
	cH = *(*int32)(unsafe.Add(b, _consts[3]))
	k = y + cH
	X = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(b, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(X) < 4294967296 {
		goto ak
	}
	z = 2
al:
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = z
	A = y
	goto aj
ak:
	z = 1
	goto al
a:
	return 0
w:
	cO = Fn2534(m, D, C)
	b = m.M
	g = cO
	goto x
y:
	G = E
	goto z
d:
	t = co<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
Y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
am:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
an:
	t = base.I64_extend_i32_u(J) | -2212217395085312
	goto i
Z:
	cr = 9221120237041090560
	goto aa
m:
	eT = 0
	H = Fn2512(m, eT, 4)
	b = m.M
	eU = *(*int32)(unsafe.Add(b, _consts[3]))
	o = H + eU
	cs = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = cs
	*(*int32)(unsafe.Add(b, uint32(o))) = base.F64_lt(e, float64(0))
	if uint64(cs) < 4294967296 {
		goto ao
	}
	I = 2
ap:
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = I
	J = H
	goto an
ao:
	I = 1
	goto ap
e:
	u = ct<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
ab:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
aq:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ar:
	u = base.I64_extend_i32_u(N) | -2212217395085312
	goto j
ac:
	cw = 9221120237041090560
	goto ad
n:
	eV = 0
	K = Fn2512(m, eV, 4)
	b = m.M
	eW = *(*int32)(unsafe.Add(b, _consts[3]))
	p = K + eW
	cx = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = cx
	*(*int32)(unsafe.Add(b, uint32(p))) = base.F64_lt(f, float64(0))
	if uint64(cx) < 4294967296 {
		goto as
	}
	L = 2
at:
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = L
	N = K
	goto ar
as:
	L = 1
	goto at
}
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, u, aj, ak, al, am, an, ao, ap, aq, v, w, ar int32
	var as, at, au, av, aw, ax, x, y, ay, az, aA, aB, aC, aD, aE, aF int32
	var z, A, aG, aH, aI, aJ, aK, aL, aM, B, C, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, D, E, aX, aY, aZ, a0, a1, a2, a3, F, G int32
	var a4, a5, a6, a7, a8, a9, H, ba, bb, bc, bd, I, J, be, bf, bg int32
	var bh, bi, bj, bk, K, L, bl, bm, bn, l, bo, bp, bq, n, br, bs int32
	var bt, o, bu, bv, bw, p, bx, by, bz, q, bA, bB, bC, r, bD, bE int32
	var bF, s, bG, bH, bI, t, bJ, bK, N, bL, bM, bN, bO, bP, bQ int32
	var c, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, O, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, d, cb, cc, cd, ce, cf, cg, ch, ci, P int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, e, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, Q, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var f, cN, cO, cP, cQ, cR, cS, cT, cU, R, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, g, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, S, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var h, dv, dw, dx, dy, dz, dA, dB, dC, T, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, i, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, j, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, k, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY int64
	var U, V, eZ, W, X, e0, Y, Z, e1, aa, ab, e2, ac, ad, e3, ae float64
	var af, e4, e5, e6, e7, e8 float64
	_, _, _, _, _, _, _, _ = bp, bs, bv, by, bB, bE, bH, bK
	ag = m.G0
	b = ag - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+1856)) < 131073 {
		goto i
	}
	Fn935(m, b+1856)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch u + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2, 3, 6, 7, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 67, 68, 69, 70:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	case 11:
		goto E
	case 27:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 39:
		goto L
	case 66:
		goto M
	case 71:
		goto N
	default:
	}
	if u == 195 {
		goto O
	}
y:
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	Fn2643(m, b+1792, b+128, 2424, 1483064)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if bi == 6 {
		goto P
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	Fn1712(m, b+1744, b+112, b+96, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
j:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
b:
	m.G0 = b + 3952
	return
a:
	return
k:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eY
	goto b
c:
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eW
	Fn1175(m, b+1840, b+208)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto k
l:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	goto b
d:
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	Fn1244(m, b+1840, b+400)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto l
m:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
	goto b
e:
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eO
	Fn1653(m, b+1808, b+608)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
n:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eM
	goto b
f:
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eK
	Fn1504(m, b+1840, b+800)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto n
o:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
	goto b
g:
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eG
	Fn1412(m, b+1840, b+1056)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto o
p:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eE
	goto b
h:
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eC
	Fn1439(m, b+1840, b+1264, b+1248)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto p
O:
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ew
	N = b + 1648
	ex = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ey
	goto b
Q:
	bI = m.G0
	t = bI - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(t))) = 33561786
	bJ = *(*int32)(unsafe.Add(a, _consts[75]))
	bK = Fn2506(m, bJ, 33561804, t)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bF = m.G0
	s = bF - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(s))) = 33561786
	bG = *(*int32)(unsafe.Add(a, _consts[75]))
	bH = Fn2506(m, bG, 33561804, s)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bC = m.G0
	r = bC - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(r))) = 33561786
	bD = *(*int32)(unsafe.Add(a, _consts[75]))
	bE = Fn2506(m, bD, 33561804, r)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bz = m.G0
	q = bz - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(q))) = 33561786
	bA = *(*int32)(unsafe.Add(a, _consts[75]))
	bB = Fn2506(m, bA, 33561804, q)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bw = m.G0
	p = bw - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561786
	bx = *(*int32)(unsafe.Add(a, _consts[75]))
	by = Fn2506(m, bx, 33561804, p)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bt = m.G0
	o = bt - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561786
	bu = *(*int32)(unsafe.Add(a, _consts[75]))
	bv = Fn2506(m, bu, 33561804, o)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bq = m.G0
	n = bq - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561786
	br = *(*int32)(unsafe.Add(a, _consts[75]))
	bs = Fn2506(m, br, 33561804, n)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bn = m.G0
	l = bn - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561786
	bo = *(*int32)(unsafe.Add(a, _consts[75]))
	bp = Fn2506(m, bo, 33561804, l)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a9 = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	e6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(e6))+12))
	if ba == a9 {
		goto Y
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d0
	Fn2643(m, b+1824, b+1632, 2424, 1481768)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if bc == 6 {
		goto Z
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d6
	Fn1712(m, b+1744, b+1616, b+1600, b+1584)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
aa:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ec
ab:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
	goto b
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a7 != 36 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 67
	e5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e5))
ad:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
	goto b
L:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dU
	Fn1108(m, l0, b+1456)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
K:
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dC
	Fn1538(m, b+1664, b+1440)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(T+-1) {
		goto ae
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto q
	}
	goto h
J:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dk
	Fn1538(m, b+1680, b+1232)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(S+-1) {
		goto af
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto r
	}
	goto g
I:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = di
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674766100024524800
	goto b
H:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dg
	Fn1582(m, l0, b+1024)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
G:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = de
	Fn1475(m, l0, b+1008)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
F:
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dc
	Fn1658(m, l0, b+992)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
E:
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cU
	Fn1538(m, b+1696, b+976)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(R+-1) {
		goto ag
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto s
	}
	goto f
D:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cC
	Fn1538(m, b+1712, b+784)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(Q+-1) {
		goto ah
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto t
	}
	goto e
C:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	Fn1106(m, l0, b+592)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
B:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	Fn1538(m, b+1728, b+576)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(P+-1) {
		goto ai
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto u
	}
	goto d
A:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	Fn1538(m, b+1760, b+384)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(O+-1) {
		goto aj
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto v
	}
	goto c
z:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	Fn1245(m, l0, b+192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
x:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	Fn1412(m, l0, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
w:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	Fn1439(m, l0, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	Fn2643(m, b+1824, b+352, 2424, 1481408)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if ao == 6 {
		goto ak
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn1712(m, b+1744, b+336, b+320, b+304)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
al:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cg
	goto k
aj:
	if O == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	am = Fn2518(m, b+368)
	a = m.M
	if am == 0 {
		goto c
	}
	goto v
ak:
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	v = base.I32_trunc_sat_f64_u(eZ)
	w = *(*int32)(unsafe.Add(a, uint32(aq+v)))
	if 1843 <= uint32(w) {
		goto X
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[76])))
	m.T0[ar].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(v)|4294967296, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto al
u:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cm
	Fn2643(m, b+1824, b+544, 2424, 1481480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if av == 6 {
		goto am
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cs
	Fn1712(m, b+1744, b+528, b+512, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
an:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cy
	goto l
ai:
	if P == 0 {
		goto d
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	at = Fn2518(m, b+560)
	a = m.M
	if at == 0 {
		goto d
	}
	goto u
am:
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	x = base.I32_trunc_sat_f64_u(e0)
	y = *(*int32)(unsafe.Add(a, uint32(ax+x)))
	if 1843 <= uint32(y) {
		goto W
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = e
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	ay = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[76])))
	m.T0[ay].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(x)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto an
t:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cG
	Fn2643(m, b+1776, b+752, 2424, 1482992)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if aD == 6 {
		goto ao
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cM
	Fn1712(m, b+1744, b+736, b+720, b+704)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
ap:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cS
	goto m
ah:
	if Q == 0 {
		goto e
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
	aB = Fn2518(m, b+768)
	a = m.M
	if aB == 0 {
		goto e
	}
	goto t
ao:
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	z = base.I32_trunc_sat_f64_u(e1)
	A = *(*int32)(unsafe.Add(a, uint32(aF+z)))
	if 1843 <= uint32(A) {
		goto V
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	aG = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[76])))
	m.T0[aG].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(z)|4294967296, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto ap
s:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cY
	Fn2643(m, b+1824, b+944, 2424, 1481552)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if aK == 6 {
		goto aq
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c4
	Fn1712(m, b+1744, b+928, b+912, b+896)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
ar:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = da
	goto n
ag:
	if R == 0 {
		goto f
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cW
	aI = Fn2518(m, b+960)
	a = m.M
	if aI == 0 {
		goto f
	}
	goto s
aq:
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	B = base.I32_trunc_sat_f64_u(e2)
	C = *(*int32)(unsafe.Add(a, uint32(aM+B)))
	if 1843 <= uint32(C) {
		goto U
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = g
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[76])))
	m.T0[aN].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(B)|4294967296, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto ar
r:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = do
	Fn2643(m, b+1824, b+1200, 2424, 1481624)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if aU == 6 {
		goto as
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = du
	Fn1712(m, b+1744, b+1184, b+1168, b+1152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
at:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dA
	goto o
af:
	if S == 0 {
		goto g
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dm
	aS = Fn2518(m, b+1216)
	a = m.M
	if aS == 0 {
		goto g
	}
	goto r
as:
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	D = base.I32_trunc_sat_f64_u(e3)
	E = *(*int32)(unsafe.Add(a, uint32(aW+D)))
	if 1843 <= uint32(E) {
		goto T
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = h
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	aX = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[76])))
	m.T0[aX].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(D)|4294967296, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto at
q:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dG
	Fn2643(m, b+1824, b+1408, 2424, 1481696)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if a1 == 6 {
		goto au
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dM
	Fn1712(m, b+1744, b+1392, b+1376, b+1360)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
av:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dS
	goto p
ae:
	if T == 0 {
		goto h
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dE
	aZ = Fn2518(m, b+1424)
	a = m.M
	if aZ == 0 {
		goto h
	}
	goto q
au:
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	F = base.I32_trunc_sat_f64_u(e4)
	G = *(*int32)(unsafe.Add(a, uint32(a3+F)))
	if 1843 <= uint32(G) {
		goto S
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = i
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[76])))
	m.T0[a4].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(F)|4294967296, b+1344, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto av
ac:
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dW
	Fn1656(m, b+3936, b+1472)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto ad
Y:
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ee
	Fn1266(m, b+1840, b+1488)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto ab
Z:
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	I = base.I32_trunc_sat_f64_u(e7)
	J = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if 1843 <= uint32(J) {
		goto R
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = j
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	be = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[76])))
	m.T0[be].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(I)|4294967296, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto aa
P:
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	K = base.I32_trunc_sat_f64_u(e8)
	L = *(*int32)(unsafe.Add(a, uint32(bk+K)))
	if 1843 <= uint32(L) {
		goto Q
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = k
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	bl = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[76])))
	m.T0[bl].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(K)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fJ, mx, b, A, fK, fL, al, y, fM, fN, fO, g, j, k, l, e int32
	var fP, aA, fQ, fR, b8, de, my, fS, df, mz, T, dg, b9, fT, mA, mB int32
	var fU, fV, dh, fW, mC, mD, bi, bj, aB, bk, fX, fY, fZ, f0, bl, f1 int32
	var di, dj, f2, f3, f4, L, bm, U, mE, dk, mF, mG, f5, f6, f7, f8 int32
	var mH, dl, dm, ca, f9, ga, aC, aD, cb, cc, mI, dn, mJ, gb, gc, mK int32
	var gd, ge, mL, gf, gg, gh, gi, gj, gk, gl, gm, gn, N, do, mM, gp int32
	var s, h, am, c, mN, gq, mO, dp, mP, gr, gs, gt, gu, gv, gw, gx int32
	var gy, dq, dr, gz, gA, ds, gB, dt, mQ, gC, an, d, O, cd, ce, gD int32
	var n, aE, gE, gF, cf, cg, i, gG, du, gH, B, V, mR, mS, mT, mU int32
	var mV, mW, mX, gI, gJ, ch, bn, dv, dw, gK, gL, ci, mY, mZ, gM, dx int32
	var m0, cj, dy, gN, gO, gP, gQ, gR, bo, bp, gS, dz, m1, dA, ck, gT int32
	var dB, gU, gV, m2, W, X, G, Y, Z, dC, gW, gX, m3, m4, gY, gZ int32
	var g0, g1, g2, m5, m6, m7, g3, g4, bq, g5, cl, dD, cm, m8, g6, br int32
	var dE, g7, g8, m9, na, dF, nb, bs, aF, cn, nc, dG, g9, nd, ne, dH int32
	var ha, nf, ng, hb, dI, dJ, bt, dK, hc, hd, nh, co, dL, C, ni, bu int32
	var aG, cp, nj, dM, he, nk, nl, dN, hf, nm, nn, hg, dO, hh, hi, no int32
	var dP, dQ, np, nq, aa, nr, bv, aH, cq, ns, dR, hj, nt, nu, dS, hk int32
	var nv, nw, hl, nx, dT, hm, ab, cr, aI, hn, ho, hp, hq, hr, aJ, hs int32
	var ht, hu, hv, hw, aK, aL, cs, ny, dU, hx, nz, nA, dV, nB, hy, dW int32
	var nC, nD, bw, nE, nF, hz, hA, hB, hC, hD, nG, aM, ct, nH, dX, hE int32
	var nI, nJ, dY, hF, nK, nL, hG, hH, nM, bx, nN, hI, hJ, hK, hL, by int32
	var cu, nO, bz, hM, nP, hN, bA, hO, hP, hQ, hR, hS, aN, hT, hU, hV int32
	var hW, hX, nQ, hY, hZ, ao, ap, bB, cv, nR, h0, D, dZ, h1, nS, cw int32
	var h2, h3, nT, aq, h4, nU, bC, h5, h6, nV, h7, bD, d0, h8, h9, ia int32
	var ib, ic, aO, id, d1, aP, d2, ie, d3, ig, cx, ih, ii, bE, bF, ij int32
	var nW, nX, cy, d4, d5, d6, nY, ik, ar, aQ, il, im, in, bG, nZ, io int32
	var ip, cz, iq, ir, d7, is, n0, d8, cA, d9, n1, ea, eb, ec, it, ed int32
	var ac, H, iu, iv, iw, ix, iy, iz, aR, iA, n2, iB, ee, iC, iD, iE int32
	var iF, P, ef, iG, iH, iI, iJ, iK, eg, iL, iM, iN, iO, iP, iQ, as int32
	var iR, eh, iS, cB, n3, iT, n4, iU, iV, n5, iW, bH, iX, iY, iZ, i0 int32
	var i1, i2, i3, at, i4, i5, au, cC, i6, ei, n6, i7, bI, ej, i8, i9 int32
	var ja, jb, jc, jd, cD, cE, cF, je, jf, ek, I, z, J, el, n7, jg int32
	var jh, n8, ji, em, jj, jk, bJ, jl, cG, jm, jn, en, n9, jo, jp, jq int32
	var jr, oa, bK, js, eo, jt, ep, ju, eq, jv, er, jw, t, av, bL, es int32
	var jx, et, ob, jy, jz, jA, cH, jB, jC, jD, eu, jE, jF, oc, jG, ev int32
	var cI, ew, jH, cJ, ex, jI, jJ, jK, ey, jL, ad, ez, aS, cK, od, eA int32
	var jM, oe, of, eB, jN, og, oh, oi, oj, aT, cL, ok, eC, jO, ol, om int32
	var eD, jP, on, oo, cM, bM, jQ, cN, bN, jR, jS, op, jT, jU, jV, oq int32
	var eE, eF, jW, bO, jX, aU, or, os, cO, ot, ou, bP, eG, jY, cP, jZ int32
	var j0, j1, bQ, j2, j3, ov, j4, j5, eH, j6, eI, j7, eJ, ow, j8, j9 int32
	var ox, eK, ka, cQ, eL, kb, oy, bR, aV, cR, oz, eM, kc, oA, oB, eN int32
	var kd, oC, oD, ke, bS, cS, kf, cT, kg, eO, eP, kh, oE, oF, aW, ki int32
	var oG, oH, eQ, oI, oJ, aX, eR, oK, kj, oL, cU, kk, eS, eT, kl, oM int32
	var bT, aY, cV, oN, eU, km, oO, oP, eV, kn, oQ, oR, oS, oT, aZ, cW int32
	var oU, eW, ko, oV, oW, eX, kp, oX, oY, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, oZ, kC, o0, kD, bU, kE, o1, kF, bV, kG, o2 int32
	var kH, bW, kI, o3, kJ, bX, cX, kK, cY, kL, eY, eZ, kM, o4, o5, e0 int32
	var kN, e1, o6, kO, bY, o7, cZ, kP, kQ, kR, kS, aw, o8, o9, kT, pa int32
	var bZ, kU, kV, kW, kX, e2, kY, pb, b0, kZ, k0, k1, k2, k3, a0, k4 int32
	var k5, e3, pc, c0, k6, k7, k8, k9, la, a1, lb, lc, ld, b1, le, e4 int32
	var ae, e5, a2, c1, pd, e6, lf, pe, pf, e7, lg, pg, ph, pi, pj, a3 int32
	var c2, pk, e8, lh, pl, pm, e9, li, pn, po, pp, pq, ax, c3, pr, fa int32
	var lj, ps, pt, fb, lk, pu, pv, pw, px, a4, c4, py, fc, ll, pz, pA int32
	var fd, lm, pB, pC, ln, lo, a5, ay, af, ag, a6, a7, b2, c5, ah, Q int32
	var fe, a8, c6, pD, ff, lp, pE, pF, fg, lq, pG, pH, pI, pJ, a9, c7 int32
	var pK, fh, lr, pL, pM, fi, ls, pN, pO, ba, c8, pP, fj, lt, pQ, pR int32
	var fk, lu, pS, pT, pU, pV, bb, c9, pW, fl, lv, pX, pY, fm, lw, pZ int32
	var p0, bc int32
	var p1, p2, p3, lx, fn, ly, lz, fo, lA, da, lB, bd, db, lC, fp, fq int64
	var lD, lE, o, dc, f, be, R, fr, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, p4, lP, p5, lQ, b3, b4, lR, lS, p6, p7, E, u, v, fs int64
	var lT, lU, p8, p9, lV, lW, b5, ft, lX, qa, qb, lY, lZ, qc, qd, qe int64
	var qf, qg, qh, q, az, S, fu, l5, l6, l7, qi, fv, l8, fw, qj, fx int64
	var fy, K, bf, l9, ma, dd, mb, F, fz, qk, ql, bg, ai, fA, mc, fB int64
	var md, me, mf, mg, mh, mi, fC, fD, mj, mk, aj, ak, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, ml, mm, b6, b7, mn, qA int64
	var qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, fE int64
	var fF, bh, fG, mo, mp, qQ, mq, qR, mr, ms, qS, qT, qU, qV, qW, qX int64
	var r, w, p, fH, mt, mu, x, fI, mv, mw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mB, mI, m4, nc, ne, ng, nj, nl, nn, nq, ns, nu, nw, ny, nA, nC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nE, nG, nH, nJ, nL, nO, nR, n7, ob, od, of, oh, oj, ok, om, oo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ou, ox, oz, oB, oD, oH, oJ, oL, oN, oP, oR, oT, oU, oW, oY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pd, pf, ph, pj, pk, pm, po, pq, pr, pt, pv, px, py, pA, pC, pD
	_, _, _, _, _, _, _, _, _, _, _, _, _ = pF, pH, pJ, pK, pM, pO, pP, pR, pT, pV, pW, pY, p0
	fJ = 0
	mx = m.G0
	b = mx - 8128
	m.G0 = b
	A = b + 448
	fK = b + 447
	fL = A | 8
	al = A | 9
	y = b + 408
	fM = l1
	fN = fJ
	fO = fJ
ay:
	g = fM
	j = fN
	k = fO
	l = 0
a:
	if k^2147483647 < l {
		goto b
	}
	e = l + k
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fP == 0 {
		goto az
	}
	aA = g
	fQ = fP
aA:
	fR = fQ & 255
	if fR == 0 {
		goto aB
	}
	if fR != 37 {
		goto aC
	}
	b8 = aA
	de = aA
aD:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	if my != 37 {
		T = b8
		dg = de
		goto R
	}
	fS = de + 1
	df = b8 + 2
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if mz == 37 {
		b8 = df
		de = fS
		goto aD
	}
	T = df
	dg = fS
R:
	b9 = dg - g
	fT = e ^ 2147483647
	if fT < b9 {
		goto b
	}
	if l0 == 0 {
		goto S
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mA&32 != 0 {
		goto S
	}
	mB = Fn2484(m, g, b9, l0)
	a = m.M
S:
	if b9 != 0 {
		g = T
		k = e
		l = b9
		goto a
	}
	fU = T + 1
	fV = -1
	dh = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	fW = dh + -48
	if 9 < uint32(fW) {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if mC != 36 {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mD = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	bi = 1
	bj = T + 3
	aB = fW
	bk = mD
T:
	fX = 0
	fY = bk + -32
	if uint32(fY) <= 31 {
		goto aE
	}
	L = bj
	bm = bk
	U = fX
v:
	if bm != 42 {
		goto aF
	}
	mE = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	dk = mE + -48
	if 9 < uint32(dk) {
		goto U
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if mF != 36 {
		goto U
	}
	if l0 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dk<<2))) = 10
	f5 = 0
aH:
	dl = L + 3
	dm = 1
	ca = f5
aI:
	if -1 < ca {
		s = dl
		h = dm
		am = U
		c = ca
		goto p
	}
	s = dl
	h = dm
	am = U | 8192
	c = 0 - ca
p:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if mN == 46 {
		goto aJ
	}
	an = s
	d = -1
	O = 0
e:
	cd = an
	ce = 0
aK:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if uint32(gD+-123) < 4294967238 {
		goto f
	}
	n = cd + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ce*58+gD)+uint32(_consts[77]))))
	if uint32((aE+-1)&255) < 8 {
		cd = n
		ce = aE
		goto aK
	}
	if aE == 27 {
		goto aL
	}
	if aE == 0 {
		goto f
	}
	if aB < 0 {
		goto aM
	}
	if l0 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aB<<2))) = aE
	fM = n
	fN = h
	fO = e
	goto ay
g:
	m.G0 = b + 8128
	return bc
q:
	bc = -1
	goto g
aO:
	*(*int32)(unsafe.Add(a, _consts[78])) = 61
	goto q
b:
	goto aO
h:
	b2 = a5 - ay
	if b2 < ag {
		goto aP
	}
	c5 = b2
aQ:
	if af^2147483647 < c5 {
		goto b
	}
	ah = af + c5
	if ah < c {
		goto aR
	}
	Q = ah
aS:
	if uint32(fT) < uint32(Q) {
		goto b
	}
	fe = a6 & 73728
	if fe != 0 {
		goto w
	}
	if c <= ah {
		goto w
	}
	a8 = Q - ah
	c6 = 256
	pD = base.B2i32(uint32(a8) < uint32(c6))
	if uint32(a8) < uint32(c6) {
		goto aT
	}
	ff = c6
aU:
	if ff == 0 {
		goto aV
	}
	base.MemoryFill(m, b+496, int32(32), ff)
aV:
	if uint32(a8) < uint32(c6) {
		lq = a8
		goto aW
	}
	lp = a8
aX:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pE&32 != 0 {
		goto aY
	}
	pF = Fn2484(m, b+496, 256, l0)
	a = m.M
aY:
	fg = lp + -256
	if 255 < uint32(fg) {
		lp = fg
		goto aX
	}
	lq = fg
aW:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pG&32 != 0 {
		goto w
	}
	pH = Fn2484(m, b+496, lq, l0)
	a = m.M
w:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pI&32 != 0 {
		goto aZ
	}
	pJ = Fn2484(m, a7, af, l0)
	a = m.M
aZ:
	if fe != 65536 {
		goto x
	}
	if c <= ah {
		goto x
	}
	a9 = Q - ah
	c7 = 256
	pK = base.B2i32(uint32(a9) < uint32(c7))
	if uint32(a9) < uint32(c7) {
		goto a0
	}
	fh = c7
a1:
	if fh == 0 {
		goto a2
	}
	base.MemoryFill(m, b+496, int32(48), fh)
a2:
	if uint32(a9) < uint32(c7) {
		ls = a9
		goto a3
	}
	lr = a9
a4:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pL&32 != 0 {
		goto a5
	}
	pM = Fn2484(m, b+496, 256, l0)
	a = m.M
a5:
	fi = lr + -256
	if 255 < uint32(fi) {
		lr = fi
		goto a4
	}
	ls = fi
a3:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pN&32 != 0 {
		goto x
	}
	pO = Fn2484(m, b+496, ls, l0)
	a = m.M
x:
	if ag <= b2 {
		goto V
	}
	ba = c5 - b2
	c8 = 256
	pP = base.B2i32(uint32(ba) < uint32(c8))
	if uint32(ba) < uint32(c8) {
		goto a6
	}
	fj = c8
a7:
	if fj == 0 {
		goto a8
	}
	base.MemoryFill(m, b+496, int32(48), fj)
a8:
	if uint32(ba) < uint32(c8) {
		lu = ba
		goto a9
	}
	lt = ba
ba:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pQ&32 != 0 {
		goto bb
	}
	pR = Fn2484(m, b+496, 256, l0)
	a = m.M
bb:
	fk = lt + -256
	if 255 < uint32(fk) {
		lt = fk
		goto ba
	}
	lu = fk
a9:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pS&32 != 0 {
		goto V
	}
	pT = Fn2484(m, b+496, lu, l0)
	a = m.M
V:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pU&32 != 0 {
		goto bc
	}
	pV = Fn2484(m, ay, b2, l0)
	a = m.M
bc:
	if fe != 8192 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	if c <= ah {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	bb = Q - ah
	c9 = 256
	pW = base.B2i32(uint32(bb) < uint32(c9))
	if uint32(bb) < uint32(c9) {
		goto bd
	}
	fl = c9
be:
	if fl == 0 {
		goto bf
	}
	base.MemoryFill(m, b+496, int32(32), fl)
bf:
	if uint32(bb) < uint32(c9) {
		lw = bb
		goto bg
	}
	lv = bb
bh:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pX&32 != 0 {
		goto bi
	}
	pY = Fn2484(m, b+496, 256, l0)
	a = m.M
bi:
	fm = lv + -256
	if 255 < uint32(fm) {
		lv = fm
		goto bh
	}
	lw = fm
bg:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pZ&32 != 0 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	p0 = Fn2484(m, b+496, lw, l0)
	a = m.M
	g = n
	j = h
	k = e
	l = Q
	goto a
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(lo)
	a5 = y
	ay = b + 407
	af = 0
	ag = 1
	a6 = cg
	a7 = 33561443
	goto h
X:
	kr = 26
	ks = aI + B<<(uint(kr)%32)>>31&9
	if uint32(kr) < uint32(d) {
		fE = u
		fF = E
		goto Y
	}
	kt = 27 - d
	ku = kt & 7
	if ku != 0 {
		goto bj
	}
	kz = kt
	fC = 4612530443357519872
	fD = 0
bk:
	if 19 < uint32(d) {
		b6 = fC
		b7 = fD
		goto bl
	}
	kA = kz
	mj = fC
	mk = fD
bm:
	aj = 0
	ak = 4612530443357519872
	Fn2684(m, b+224, mk, mj, aj, ak)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn2684(m, b+208, qm, qn, aj, ak)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn2684(m, b+192, qo, qp, aj, ak)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2684(m, b+176, qq, qr, aj, ak)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn2684(m, b+160, qs, qt, aj, ak)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn2684(m, b+144, qu, qv, aj, ak)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2684(m, b+128, qw, qx, aj, ak)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Fn2684(m, b+112, qy, qz, aj, ak)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(b)+120))
	mm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kB = kA + -8
	if kB != 0 {
		kA = kB
		mj = ml
		mk = mm
		goto bm
	}
	b6 = ml
	b7 = mm
bl:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	if oZ != 45 {
		goto bn
	}
	kC = b + 64
	mn = int64(-9223372036854775807 - 1)
	o0 = m.G0
	kD = 16
	bU = o0 - kD
	m.G0 = bU
	Fn2686(m, bU, E, u^mn, b7, b6^mn)
	a = m.M
	qA = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	qB = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(kC))) = qB
	*(*int64)(unsafe.Add(a, uint32(kC)+8)) = qA
	m.G0 = bU + kD
	kE = b + 48
	qC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	o1 = m.G0
	kF = 16
	bV = o1 - kF
	m.G0 = bV
	Fn2686(m, bV, b7, b6, qC, qD)
	a = m.M
	qE = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	qF = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(kE))) = qF
	*(*int64)(unsafe.Add(a, uint32(kE)+8)) = qE
	m.G0 = bV + kF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	fE = qG ^ int64(-9223372036854775807-1)
	fF = qH
Y:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if cX == 0 {
		goto bo
	}
	kK = cX >> 31
	cY = cX ^ kK - kK
	kL = A
bp:
	eY = kL + -1
	eZ = 10
	kM = base.I32_div_u_s(cY, eZ)
	o4 = cY - kM*eZ | 48
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(o4)
	if base.B2i32(uint32(cY) < uint32(eZ)) == 0 {
		cY = kM
		kL = eY
		goto bp
	}
	e0 = eY
bq:
	kN = ab | 2
	e1 = e0 + -2
	o6 = B + 15
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(o6)
	if cX < 0 {
		goto br
	}
	kO = 43
bs:
	*(*uint8)(unsafe.Add(a, uint32(e0+-1))) = uint8(kO)
	bY = b + 448
	bh = fE
	fG = fF
bt:
	o7 = m.G0
	cZ = o7 - 16
	m.G0 = cZ
	kP = base.I32_wrap_i64(int64(uint64(bh) >> 48))
	kQ = kP & 32767
	if uint32(kQ) < 16383 {
		aw = 0
		goto Z
	}
	if 4294967264 < uint32(kQ+-16414) {
		goto bu
	}
	aw = base.I32_wrap_i64(bh>>63) ^ 2147483647
Z:
	m.G0 = cZ + 16
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[79]))))
	o9 = o8 | B&32
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(o9)
	kT = b + 32
	pa = m.G0
	bZ = pa - 16
	m.G0 = bZ
	if aw != 0 {
		goto bv
	}
	mo = 0
	mr = mo
	ms = mo
bw:
	*(*int64)(unsafe.Add(a, uint32(kT))) = mr
	*(*int64)(unsafe.Add(a, uint32(kT)+8)) = ms
	m.G0 = bZ + 16
	e2 = 16
	kY = b + e2
	qS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	pb = m.G0
	b0 = pb - e2
	m.G0 = b0
	Fn2686(m, b0, fG, bh, qS, qT^int64(-9223372036854775807-1))
	a = m.M
	qU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(kY))) = qV
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = qU
	m.G0 = b0 + e2
	qW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	Fn2684(m, b, qW, qX, r, 4612530443357519872)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fH = p & 9223372036854775807
	mt = 9223090561878065152
	if fH == mt {
		goto bx
	}
	kZ = base.B2i32(uint64(mt) < uint64(fH))
by:
	if kZ != 0 {
		a0 = 33775616
		goto j
	}
	if base.B2i32(r|w|(0|fH) == 0) == 0 {
		goto bz
	}
	a0 = 33775624
j:
	mu = *(*int64)(unsafe.Add(a, uint32(a0)))
	if mu&4294967296 == 0 {
		goto bA
	}
	k4 = base.I32_wrap_i64(mu)
bB:
	k5 = 1
	e3 = bY + k5
	if e3-(b+448) != k5 {
		c0 = e3
		goto aa
	}
	if base.B2i32(i&8 == 0)&base.B2i32(d < 1)&base.B2i32(k4 == 0) != 0 {
		c0 = e3
		goto aa
	}
	pc = 46
	*(*uint8)(unsafe.Add(a, uint32(bY)+1)) = uint8(pc)
	c0 = bY + 2
aa:
	x = 0
	fI = p & 9223372036854775807
	mv = 9223090561878065152
	if fI == mv {
		goto bC
	}
	k6 = base.B2i32(uint64(mv) < uint64(fI))
bD:
	if k6 != 0 {
		a1 = 33775616
		goto k
	}
	if base.B2i32(x|w|(0|fI) == 0) == 0 {
		goto bE
	}
	a1 = 33775624
k:
	mw = *(*int64)(unsafe.Add(a, uint32(a1)))
	if mw&4294967296 == 0 {
		goto bF
	}
	lb = base.I32_wrap_i64(mw)
bG:
	if lb != 0 {
		bY = c0
		bh = p
		fG = w
		goto bt
	}
	lc = A - e1
	ld = lc + kN
	if 2147483645-ld < d {
		goto b
	}
	b1 = c0 - (b + 448)
	if b1+-2 < d {
		goto bH
	}
	le = b1
bI:
	if d != 0 {
		goto bJ
	}
	e4 = b1
bK:
	ae = e4 + ld
	e5 = i & 73728
	if e5 != 0 {
		goto y
	}
	if c <= ae {
		goto y
	}
	a2 = c - ae
	c1 = 256
	pd = base.B2i32(uint32(a2) < uint32(c1))
	if uint32(a2) < uint32(c1) {
		goto bL
	}
	e6 = c1
bM:
	if e6 == 0 {
		goto bN
	}
	base.MemoryFill(m, b+7872, int32(32), e6)
bN:
	if uint32(a2) < uint32(c1) {
		lg = a2
		goto bO
	}
	lf = a2
bP:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pe&32 != 0 {
		goto bQ
	}
	pf = Fn2484(m, b+7872, 256, l0)
	a = m.M
bQ:
	e7 = lf + -256
	if 255 < uint32(e7) {
		lf = e7
		goto bP
	}
	lg = e7
bO:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pg&32 != 0 {
		goto y
	}
	ph = Fn2484(m, b+7872, lg, l0)
	a = m.M
y:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pi&32 != 0 {
		goto bR
	}
	pj = Fn2484(m, ks, kN, l0)
	a = m.M
bR:
	if e5 != 65536 {
		goto z
	}
	if c <= ae {
		goto z
	}
	a3 = c - ae
	c2 = 256
	pk = base.B2i32(uint32(a3) < uint32(c2))
	if uint32(a3) < uint32(c2) {
		goto bS
	}
	e8 = c2
bT:
	if e8 == 0 {
		goto bU
	}
	base.MemoryFill(m, b+7872, int32(48), e8)
bU:
	if uint32(a3) < uint32(c2) {
		li = a3
		goto bV
	}
	lh = a3
bW:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pl&32 != 0 {
		goto bX
	}
	pm = Fn2484(m, b+7872, 256, l0)
	a = m.M
bX:
	e9 = lh + -256
	if 255 < uint32(e9) {
		lh = e9
		goto bW
	}
	li = e9
bV:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pn&32 != 0 {
		goto z
	}
	po = Fn2484(m, b+7872, li, l0)
	a = m.M
z:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pp&32 != 0 {
		goto bY
	}
	pq = Fn2484(m, b+448, b1, l0)
	a = m.M
bY:
	ax = e4 - b1
	if ax < 1 {
		goto ab
	}
	c3 = 256
	pr = base.B2i32(uint32(ax) < uint32(c3))
	if uint32(ax) < uint32(c3) {
		goto bZ
	}
	fa = c3
b0:
	if fa == 0 {
		goto b1
	}
	base.MemoryFill(m, b+7872, int32(48), fa)
b1:
	if uint32(ax) < uint32(c3) {
		lk = ax
		goto b2
	}
	lj = ax
b3:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ps&32 != 0 {
		goto b4
	}
	pt = Fn2484(m, b+7872, 256, l0)
	a = m.M
b4:
	fb = lj + -256
	if 255 < uint32(fb) {
		lj = fb
		goto b3
	}
	lk = fb
b2:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pu&32 != 0 {
		goto ab
	}
	pv = Fn2484(m, b+7872, lk, l0)
	a = m.M
ab:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pw&32 != 0 {
		goto b5
	}
	px = Fn2484(m, e1, lc, l0)
	a = m.M
b5:
	if e5 != 8192 {
		goto A
	}
	if c <= ae {
		goto A
	}
	a4 = c - ae
	c4 = 256
	py = base.B2i32(uint32(a4) < uint32(c4))
	if uint32(a4) < uint32(c4) {
		goto b6
	}
	fc = c4
b7:
	if fc == 0 {
		goto b8
	}
	base.MemoryFill(m, b+7872, int32(32), fc)
b8:
	if uint32(a4) < uint32(c4) {
		lm = a4
		goto b9
	}
	ll = a4
ca:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pz&32 != 0 {
		goto cb
	}
	pA = Fn2484(m, b+7872, 256, l0)
	a = m.M
cb:
	fd = ll + -256
	if 255 < uint32(fd) {
		ll = fd
		goto ca
	}
	lm = fd
b9:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pB&32 != 0 {
		goto A
	}
	pC = Fn2484(m, b+7872, lm, l0)
	a = m.M
A:
	if ae < c {
		goto cc
	}
	ln = ae
cd:
	g = n
	j = h
	k = e
	l = ln
	goto a
B:
	if ez != 8192 {
		goto C
	}
	if c <= ad {
		goto C
	}
	aZ = c - ad
	cW = 256
	oU = base.B2i32(uint32(aZ) < uint32(cW))
	if uint32(aZ) < uint32(cW) {
		goto ce
	}
	eW = cW
cf:
	if eW == 0 {
		goto cg
	}
	base.MemoryFill(m, b+7872, int32(32), eW)
cg:
	if uint32(aZ) < uint32(cW) {
		kp = aZ
		goto ch
	}
	ko = aZ
ci:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oV&32 != 0 {
		goto cj
	}
	oW = Fn2484(m, b+7872, 256, l0)
	a = m.M
cj:
	eX = ko + -256
	if 255 < uint32(eX) {
		ko = eX
		goto ci
	}
	kp = eX
ch:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oX&32 != 0 {
		goto C
	}
	oY = Fn2484(m, b+7872, kp, l0)
	a = m.M
C:
	if ad < c {
		goto ck
	}
	kq = ad
cl:
	g = n
	j = h
	k = e
	l = kq
	goto a
cm:
	if t < 0 {
		eS = t
		goto ac
	}
	if uint32(I) < uint32(J) {
		goto cn
	}
	ke = I + 4
co:
	bS = t
	cS = I
cp:
	kf = *(*int32)(unsafe.Add(a, uint32(cS)))
	if kf == 0 {
		goto cq
	}
	cT = kf
	kg = al
cr:
	eO = kg + -1
	eP = 10
	kh = base.I32_div_u_s(cT, eP)
	oE = cT - kh*eP | 48
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(oE)
	if base.B2i32(uint32(cT) < uint32(eP)) == 0 {
		cT = kh
		kg = eO
		goto cr
	}
	aW = eO
cs:
	if cS == I {
		goto ct
	}
	if uint32(aW) <= uint32(b+448) {
		aX = aW
		goto r
	}
	ki = aW - (b + 448)
	if ki == 0 {
		goto cu
	}
	base.MemoryFill(m, b+448, int32(48), ki)
cu:
	aX = b + 448
r:
	eR = al - aX
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oK&32 != 0 {
		goto cv
	}
	if eR < bS {
		goto cw
	}
	kj = bS
cx:
	oL = Fn2484(m, aX, kj, l0)
	a = m.M
cv:
	cU = bS - eR
	kk = cS + 4
	if uint32(ke) <= uint32(kk) {
		eS = cU
		goto ac
	}
	if -1 < cU {
		bS = cU
		cS = kk
		goto cp
	}
	eS = cU
ac:
	eT = 18
	kl = eS + eT
	oM = m.G0
	bT = oM - 256
	m.G0 = bT
	if kl <= eT {
		goto ad
	}
	aY = kl - eT
	cV = 256
	oN = base.B2i32(uint32(aY) < uint32(cV))
	if uint32(aY) < uint32(cV) {
		goto cy
	}
	eU = cV
cz:
	if eU == 0 {
		goto cA
	}
	base.MemoryFill(m, bT, int32(48), eU)
cA:
	if uint32(aY) < uint32(cV) {
		kn = aY
		goto cB
	}
	km = aY
cC:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oO&32 != 0 {
		goto cD
	}
	oP = Fn2484(m, bT, 256, l0)
	a = m.M
cD:
	eV = km + -256
	if 255 < uint32(eV) {
		km = eV
		goto cC
	}
	kn = eV
cB:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oQ&32 != 0 {
		goto ad
	}
	oR = Fn2484(m, bT, kn, l0)
	a = m.M
ad:
	m.G0 = bT + 256
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 != 0 {
		goto B
	}
	oT = Fn2484(m, ey, A-ey, l0)
	a = m.M
	goto B
cE:
	a5 = y
	ay = g
	af = 0
	ag = d
	a6 = i
	a7 = 33561443
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
	goto q
az:
	if l0 != 0 {
		bc = e
		goto g
	}
	if j != 0 {
		goto cF
	}
	bc = 0
	goto g
aC:
	ge = aA + 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	aA = ge
	fQ = mL
	goto aA
aB:
	T = aA
	dg = aA
	goto R
aE:
	fZ = int32(1) << (uint(fY) % 32)
	if fZ&75913 == 0 {
		L = bj
		bm = bk
		U = fX
		goto v
	}
	f0 = fZ
	bl = bj + 1
	f1 = 0
cG:
	di = f0 | f1
	dj = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	f2 = dj + -32
	if 32 <= uint32(f2) {
		L = bl
		bm = dj
		U = di
		goto v
	}
	f3 = 1
	f4 = f3 << (uint(f2) % 32)
	if f4&75913 != 0 {
		f0 = f4
		bl = bl + f3
		f1 = di
		goto cG
	}
	L = bl
	bm = dj
	U = di
	goto v
aF:
	f9 = 0
	ga = bm + -48
	if 9 < uint32(ga) {
		s = L
		h = bi
		am = U
		c = f9
		goto p
	}
	aC = L
	aD = ga
	cb = f9
ae:
	if 214748364 < uint32(cb) {
		goto cH
	}
	cc = cb * 10
	mI = base.B2i32(uint32(cc^2147483647) < uint32(aD))
	if uint32(cc^2147483647) < uint32(aD) {
		goto cI
	}
	dn = cc + aD
cJ:
	mJ = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gb = aC + 1
	gc = mJ + -48
	if uint32(gc) < 10 {
		aC = gb
		aD = gc
		cb = dn
		goto ae
	}
	if uint32(cc^2147483647) < uint32(aD) {
		goto b
	}
	s = gb
	h = bi
	am = U
	c = dn
	goto p
U:
	if bi != 0 {
		goto f
	}
	f6 = L + 1
	if l0 != 0 {
		goto cK
	}
	f7 = 0
	s = f6
	h = f7
	am = U
	c = f7
	goto p
aG:
	mG = *(*int32)(unsafe.Add(a, uint32(l3+dk<<4)))
	f5 = mG
	goto aH
cK:
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f8 + 4
	mH = *(*int32)(unsafe.Add(a, uint32(f8)))
	dl = f6
	dm = 0
	ca = mH
	goto aI
cH:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gd = mK + -48
	if uint32(gd) < 10 {
		aC = aC + 1
		aD = gd
		cb = -1
		goto ae
	}
	goto b
cI:
	dn = -1
	goto cJ
cF:
	gf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if gf != 0 {
		goto cL
	}
	N = 1
c:
	do = N << 2
cM:
	mM = *(*int32)(unsafe.Add(a, uint32(l4+do)))
	if mM != 0 {
		goto f
	}
	gp = do + 4
	if gp != 40 {
		do = gp
		goto cM
	}
	bc = 1
	goto g
cL:
	Fn2493(m, l3+16, gf, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg == 0 {
		N = 2
		goto c
	}
	Fn2493(m, l3+32, gg, l2)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if gh == 0 {
		N = 3
		goto c
	}
	Fn2493(m, l3+48, gh, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if gi == 0 {
		N = 4
		goto c
	}
	Fn2493(m, l3+64, gi, l2)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gj == 0 {
		N = 5
		goto c
	}
	Fn2493(m, l3+80, gj, l2)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gk == 0 {
		N = 6
		goto c
	}
	Fn2493(m, l3+96, gk, l2)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gl == 0 {
		N = 7
		goto c
	}
	Fn2493(m, l3+112, gl, l2)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gm == 0 {
		N = 8
		goto c
	}
	Fn2493(m, l3+128, gm, l2)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gn == 0 {
		N = 9
		goto c
	}
	Fn2493(m, l3+144, gn, l2)
	a = m.M
	bc = 1
	goto g
aJ:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if gq != 42 {
		goto cN
	}
	mO = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	dp = mO + -48
	if 9 < uint32(dp) {
		goto af
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if mP != 36 {
		goto af
	}
	if l0 != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dp<<2))) = 10
	an = s + 4
	d = 0
	O = 1
	goto e
cN:
	gw = s + 1
	gx = gq + -48
	if uint32(gx) <= 9 {
		goto cP
	}
	an = gw
	d = 0
	O = 1
	goto e
af:
	if h != 0 {
		goto f
	}
	gt = s + 2
	if l0 != 0 {
		goto cQ
	}
	an = gt
	d = 0
	O = 1
	goto e
cO:
	gr = 4
	gs = *(*int32)(unsafe.Add(a, uint32(l3+dp<<(uint(gr)%32))))
	an = s + gr
	d = gs
	O = base.B2i32(-1 < gs)
	goto e
cQ:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 4
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	an = gt
	d = gv
	O = base.B2i32(-1 < gv)
	goto e
cP:
	gy = gw
	dq = 0
	dr = gx
cR:
	if 214748364 < uint32(dq) {
		ds = -1
		goto cS
	}
	gz = dq * 10
	if uint32(gz^2147483647) < uint32(dr) {
		goto cT
	}
	gA = gz + dr
cU:
	ds = gA
cS:
	gB = 1
	dt = gy + gB
	mQ = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	gC = mQ + -48
	if uint32(gC) < 10 {
		gy = dt
		dq = ds
		dr = gC
		goto cR
	}
	an = dt
	d = ds
	O = gB
	goto e
cT:
	gA = -1
	goto cU
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cf&32 != 0 {
		goto q
	}
	cg = am & -65537
	if am&8192 != 0 {
		goto cV
	}
	i = am
cW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cd+0))))
	du = base.I32_extend8_s(gG)
	if gG&15 == 3 {
		goto cX
	}
	gH = du
cY:
	if ce != 0 {
		goto cZ
	}
	B = du
c0:
	switch B + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto c1
	default:
		goto cE
	case 2:
		goto c2
	case 18:
		goto c3
	case 23, 55:
		ch = d
		bn = i
		dv = B
		goto ag
	case 34:
		goto c4
	case 35, 40:
		goto c5
	case 44:
		goto c6
	case 45:
		goto c7
	case 46:
		goto c8
	case 47:
		goto c9
	case 50:
		goto da
	case 52:
		goto db
	}
aL:
	if -1 < aB {
		goto f
	}
	gF = 0
	if l0 == gF {
		g = n
		j = h
		k = e
		l = gF
		goto a
	}
	goto D
aM:
	if l0 != 0 {
		goto dc
	}
	bc = 0
	goto g
aN:
	gE = l3 + aB<<4
	p1 = *(*int64)(unsafe.Add(a, uint32(gE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(gE)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p2
	goto D
dc:
	Fn2493(m, b+416, aE, l2)
	a = m.M
	goto D
cV:
	i = cg
	goto cW
c1:
	nx = base.B2i32(d < 0)
	if O&nx != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+416))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if -1 < dc {
		goto dd
	}
	f = dc ^ int64(-9223372036854775807-1)
	ab = 1
	cr = 0
	aI = 33561453
ah:
	be = 0
	R = 9223090561878065152
	fr = f & 9223372036854775807
	if fr == R {
		goto de
	}
	hn = base.B2i32(uint64(R) < uint64(fr))
df:
	if hn != 0 {
		aJ = 33775616
		goto l
	}
	if base.B2i32(be|o|(9223090561878065152|fr) == 0) == 0 {
		goto dg
	}
	aJ = 33775624
l:
	lF = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if lF&4294967296 == 0 {
		goto dh
	}
	hs = base.I32_wrap_i64(lF)
di:
	lG = 9223090561878065152
	lH = f & 9223372036854775807
	if lH == lG {
		goto dj
	}
	ht = base.B2i32(uint64(lG) < uint64(lH))
dk:
	hu = 0
	if base.B2i32(ht|0 == hu)&base.B2i32(hs != hu) != 0 {
		goto dl
	}
	lI = f & 9223372036854775807
	lJ = 9223090561878065152
	if lI == lJ {
		goto dm
	}
	hv = base.B2i32(uint64(lJ) < uint64(lI))
dn:
	lK = f & 9223372036854775807
	lL = 9223090561878065152
	if lK == lL {
		goto do
	}
	hw = base.B2i32(uint64(lL) < uint64(lK))
dp:
	aK = ab + 3
	if i&8192 != 0 {
		bw = cf
		goto E
	}
	if uint32(c) <= uint32(aK) {
		bw = cf
		goto E
	}
	aL = c - aK
	cs = 256
	ny = base.B2i32(uint32(aL) < uint32(cs))
	if uint32(aL) < uint32(cs) {
		goto dq
	}
	dU = cs
dr:
	if dU == 0 {
		goto ds
	}
	base.MemoryFill(m, b+7872, int32(32), dU)
ds:
	if uint32(aL) < uint32(cs) {
		hy = aL
		dW = cf
		goto dt
	}
	hx = aL
du:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nz&32 != 0 {
		goto dv
	}
	nA = Fn2484(m, b+7872, 256, l0)
	a = m.M
dv:
	dV = hx + -256
	if 255 < uint32(dV) {
		hx = dV
		goto du
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)))
	hy = dV
	dW = nB
dt:
	if dW&32 != 0 {
		bw = dW
		goto E
	}
	nC = Fn2484(m, b+7872, hy, l0)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = nD
E:
	if bw&32 != 0 {
		hz = bw
		goto dw
	}
	nE = Fn2484(m, aI, ab, l0)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = nF
dw:
	if hz&32 != 0 {
		goto dx
	}
	hA = B & 32
	if hA != 0 {
		goto dy
	}
	hB = 33561755
dz:
	if hA != 0 {
		goto dA
	}
	hC = 33561759
dB:
	if hv|hw != 0 {
		goto dC
	}
	hD = hC
dD:
	nG = Fn2484(m, hD, 3, l0)
	a = m.M
dx:
	if i&73728 != 8192 {
		goto F
	}
	if uint32(c) <= uint32(aK) {
		goto F
	}
	aM = c - aK
	ct = 256
	nH = base.B2i32(uint32(aM) < uint32(ct))
	if uint32(aM) < uint32(ct) {
		goto dE
	}
	dX = ct
dF:
	if dX == 0 {
		goto dG
	}
	base.MemoryFill(m, b+7872, int32(32), dX)
dG:
	if uint32(aM) < uint32(ct) {
		hF = aM
		goto dH
	}
	hE = aM
dI:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nI&32 != 0 {
		goto dJ
	}
	nJ = Fn2484(m, b+7872, 256, l0)
	a = m.M
dJ:
	dY = hE + -256
	if 255 < uint32(dY) {
		hE = dY
		goto dI
	}
	hF = dY
dH:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nK&32 != 0 {
		goto F
	}
	nL = Fn2484(m, b+7872, hF, l0)
	a = m.M
F:
	if uint32(aK) < uint32(c) {
		goto dK
	}
	hG = aK
dL:
	g = n
	j = h
	k = e
	l = hG
	goto a
m:
	nr = m.G0
	bv = nr - 256
	m.G0 = bv
	if c <= aa {
		goto G
	}
	if (i^8192)&73728 != 0 {
		goto G
	}
	aH = c - aa
	cq = 256
	ns = base.B2i32(uint32(aH) < uint32(cq))
	if uint32(aH) < uint32(cq) {
		goto dM
	}
	dR = cq
dN:
	if dR == 0 {
		goto dO
	}
	base.MemoryFill(m, bv, int32(32), dR)
dO:
	if uint32(aH) < uint32(cq) {
		hk = aH
		goto dP
	}
	hj = aH
dQ:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nt&32 != 0 {
		goto dR
	}
	nu = Fn2484(m, bv, 256, l0)
	a = m.M
dR:
	dS = hj + -256
	if 255 < uint32(dS) {
		hj = dS
		goto dQ
	}
	hk = dS
dP:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nv&32 != 0 {
		goto G
	}
	nw = Fn2484(m, bv, hk, l0)
	a = m.M
G:
	m.G0 = bv + 256
	if aa < c {
		goto dS
	}
	hl = aa
dT:
	g = n
	j = h
	k = e
	l = hl
	goto a
ai:
	bt = 0
	dK = dI
dU:
	hc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if hc == 0 {
		C = bt
		goto aj
	}
	hd = b + 372
	if hd != 0 {
		goto dV
	}
	co = 0
dW:
	if co < 0 {
		goto q
	}
	if uint32(dJ-bt) < uint32(co) {
		C = bt
		goto aj
	}
	dL = co + bt
	if uint32(dL) < uint32(dJ) {
		bt = dL
		dK = dK + 4
		goto dU
	}
	C = dL
aj:
	if C < 0 {
		goto b
	}
	ni = m.G0
	bu = ni - 256
	m.G0 = bu
	if c <= C {
		goto H
	}
	if i&73728 != 0 {
		goto H
	}
	aG = c - C
	cp = 256
	nj = base.B2i32(uint32(aG) < uint32(cp))
	if uint32(aG) < uint32(cp) {
		goto dX
	}
	dM = cp
dY:
	if dM == 0 {
		goto dZ
	}
	base.MemoryFill(m, bu, int32(32), dM)
dZ:
	if uint32(aG) < uint32(cp) {
		hf = aG
		goto d0
	}
	he = aG
d1:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nk&32 != 0 {
		goto d2
	}
	nl = Fn2484(m, bu, 256, l0)
	a = m.M
d2:
	dN = he + -256
	if 255 < uint32(dN) {
		he = dN
		goto d1
	}
	hf = dN
d0:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nm&32 != 0 {
		goto H
	}
	nn = Fn2484(m, bu, hf, l0)
	a = m.M
H:
	m.G0 = bu + 256
	if C != 0 {
		goto d3
	}
	aa = 0
	goto m
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*uint32)(unsafe.Add(a, uint32(b)+376)) = uint32(lE)
	hb = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hb
	dI = hb
	dJ = -1
	goto ai
c3:
	if d == 0 {
		goto d5
	}
	na = *(*int32)(unsafe.Add(a, uint32(b)+416))
	dI = na
	dJ = d
	goto ai
c2:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lE == 0) == 0 {
		goto d4
	}
	lo = 0
	goto W
ak:
	g5 = 2147483647
	if uint32(d) < uint32(g5) {
		goto d6
	}
	cl = g5
d7:
	dD = 0
	if cl == dD {
		br = dD
		goto al
	}
	cm = dD
d8:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+cm))))
	if m8 == 0 {
		br = cm
		goto al
	}
	g6 = cm + 1
	if cl != g6 {
		cm = g6
		goto d8
	}
	br = cl
al:
	dE = bq + br
	g7 = 0
	g8 = 33561443
	if -1 < d {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if m9 == 0 {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	goto b
da:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if g3 != 0 {
		goto d9
	}
	g4 = 33561769
ea:
	bq = g4
	goto ak
c6:
	m4 = 0
	gY = *(*int32)(unsafe.Add(a, _consts[78]))
	gZ = *(*int32)(unsafe.Add(a, _consts[80]))
	if gZ != 0 {
		g1 = gZ
		goto eb
	}
	g0 = 33776120
	*(*int32)(unsafe.Add(a, _consts[80])) = g0
	g1 = g0
eb:
	if 76 < uint32(gY) {
		goto ec
	}
	g2 = gY
ed:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<1)+uint32(_consts[81]))))
	m6 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	m7 = Fn2487(m, m5+33758704, m6)
	a = m.M
	bq = m7
	goto ak
c4:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+416)))
	lo = m3
	goto W
d:
	if O&base.B2i32(G < 0) != 0 {
		goto b
	}
	if O != 0 {
		goto ee
	}
	dC = Y
ef:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lD != 0 {
		goto am
	}
	if G != 0 {
		goto am
	}
	a5 = y
	ay = y
	af = X
	ag = 0
	a6 = dC
	a7 = Z
	goto h
s:
	if 4294967296 <= uint64(bd) {
		goto eg
	}
	dA = y
	fq = bd
eh:
	if fq == 0 {
		W = dA
		X = bo
		G = d
		Y = i
		Z = bp
		goto d
	}
	ck = base.I32_wrap_i64(fq)
	gT = dA
ei:
	dB = gT + -1
	gU = 10
	gV = base.I32_div_u_s(ck, gU)
	m2 = ck - gV*gU | 48
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(m2)
	if 9 < uint32(ck) {
		ck = gV
		gT = dB
		goto ei
	}
	W = dB
	X = bo
	G = d
	Y = i
	Z = bp
	goto d
c5:
	da = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if -1 < da {
		goto ej
	}
	lB = 0 - da
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lB
	bo = 1
	bp = 33561443
	bd = lB
	goto s
c8:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lz == 0 {
		cj = y
		goto ek
	}
	gM = y
	fo = lz
el:
	dx = gM + -1
	m0 = base.I32_wrap_i64(fo)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(m0)
	lA = int64(uint64(fo) >> 3)
	if lA != 0 {
		gM = dx
		fo = lA
		goto el
	}
	cj = dx
ek:
	dy = 0
	gN = 33561443
	if i&8 == dy {
		W = cj
		X = dy
		G = d
		Y = i
		Z = gN
		goto d
	}
	gO = b + 409 - cj
	if gO < d {
		goto em
	}
	gP = gO
en:
	W = cj
	X = dy
	G = gP
	Y = i
	Z = gN
	goto d
ag:
	dw = 0
	gK = 33561443
	lx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lx == 0) == dw {
		goto eo
	}
	W = y
	X = dw
	G = ch
	Y = bn
	Z = gK
	goto d
c9:
	gI = 8
	if uint32(gI) < uint32(d) {
		goto ep
	}
	gJ = gI
eq:
	ch = gJ
	bn = i | 8
	dv = 120
	goto ag
c7:
	V = 0
	switch ce {
	case 0:
		goto er
	case 1:
		goto es
	case 2:
		goto et
	case 3:
		goto eu
	case 4:
		goto ev
	default:
		g = n
		j = h
		k = e
		l = V
		goto a
	case 6:
		goto ew
	case 7:
		goto ex
	}
db:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	bo = 0
	bp = 33561443
	bd = p3
	goto s
cX:
	gH = du & -45
	goto cY
cZ:
	B = gH
	goto c0
ex:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mX))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
ew:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mW))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ev:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(mV))) = uint8(e)
	g = n
	j = h
	k = e
	l = V
	goto a
eu:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint16)(unsafe.Add(a, uint32(mU))) = uint16(e)
	g = n
	j = h
	k = e
	l = V
	goto a
et:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mT))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
es:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mS))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
er:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mR))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ep:
	gJ = d
	goto eq
eo:
	gL = y
	fn = lx
ey:
	ci = gL + -1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn)&15)+uint32(_consts[79]))))
	mZ = mY | dv&32
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(mZ)
	ly = int64(uint64(fn) >> 4)
	if ly != 0 {
		gL = ci
		fn = ly
		goto ey
	}
	if bn&8 == 0 {
		W = ci
		X = dw
		G = ch
		Y = bn
		Z = gK
		goto d
	}
	W = ci
	X = 2
	G = ch
	Y = bn
	Z = int32(uint32(dv)>>4) + 33561443
	goto d
em:
	gP = d
	goto en
ej:
	if i&2048 != 0 {
		bo = 1
		bp = 33561444
		bd = da
		goto s
	}
	gQ = i & 1
	if gQ != 0 {
		goto ez
	}
	gR = 33561443
eA:
	bo = gQ
	bp = gR
	bd = da
	goto s
ez:
	gR = 33561445
	goto eA
eg:
	gS = y
	db = bd
eB:
	dz = gS + -1
	lC = 10
	fp = base.I64_div_u_s(db, lC)
	m1 = base.I32_wrap_i64(db-fp*lC) | 48
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(m1)
	if 42949672959 < uint64(db) {
		gS = dz
		db = fp
		goto eB
	}
	dA = dz
	fq = fp
	goto eh
ee:
	dC = Y & -65537
	goto ef
am:
	gW = y - W + base.B2i32(lD == 0)
	if gW < G {
		goto eC
	}
	gX = gW
eD:
	a5 = y
	ay = W
	af = X
	ag = gX
	a6 = dC
	a7 = Z
	goto h
eC:
	gX = G
	goto eD
ec:
	g2 = 0
	goto ed
d9:
	g4 = g3
	goto ea
d6:
	cl = d
	goto d7
d5:
	dF = 0
	nb = m.G0
	bs = nb - 256
	m.G0 = bs
	if c <= dF {
		goto I
	}
	if i&73728 != 0 {
		goto I
	}
	aF = c - dF
	cn = 256
	nc = base.B2i32(uint32(aF) < uint32(cn))
	if uint32(aF) < uint32(cn) {
		goto eE
	}
	dG = cn
eF:
	if dG == 0 {
		goto eG
	}
	base.MemoryFill(m, bs, int32(32), dG)
eG:
	if uint32(aF) < uint32(cn) {
		ha = aF
		goto eH
	}
	g9 = aF
eI:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nd&32 != 0 {
		goto eJ
	}
	ne = Fn2484(m, bs, 256, l0)
	a = m.M
eJ:
	dH = g9 + -256
	if 255 < uint32(dH) {
		g9 = dH
		goto eI
	}
	ha = dH
eH:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nf&32 != 0 {
		goto I
	}
	ng = Fn2484(m, bs, ha, l0)
	a = m.M
I:
	m.G0 = bs + 256
	aa = dF
	goto m
eE:
	dG = aF
	goto eF
dV:
	nh = Fn2489(m, hd, hc, 0)
	a = m.M
	co = nh
	goto dW
dX:
	dM = aG
	goto dY
d3:
	hg = 0
	dO = dI
eK:
	hh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hh == 0 {
		aa = C
		goto m
	}
	hi = b + 372
	if hi != 0 {
		goto eL
	}
	dP = 0
eM:
	dQ = dP + hg
	if uint32(C) < uint32(dQ) {
		aa = C
		goto m
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if np&32 != 0 {
		goto eN
	}
	nq = Fn2484(m, b+372, dP, l0)
	a = m.M
eN:
	if uint32(dQ) < uint32(C) {
		hg = dQ
		dO = dO + 4
		goto eK
	}
	aa = C
	goto m
eL:
	no = Fn2489(m, hi, hh, 0)
	a = m.M
	dP = no
	goto eM
dM:
	dR = aH
	goto dN
dS:
	hl = c
	goto dT
dd:
	if i&2048 != 0 {
		f = dc
		ab = 1
		cr = 0
		aI = 33561456
		goto ah
	}
	dT = i & 1
	if dT != 0 {
		goto eO
	}
	hm = 33561454
eP:
	f = dc
	ab = dT
	cr = base.B2i32(dT == 0)
	aI = hm
	goto ah
eO:
	hm = 33561459
	goto eP
de:
	hn = base.B2i32(o != be)
	goto df
dg:
	if R&f < 0 {
		goto eQ
	}
	if f == R {
		goto eR
	}
	ho = base.B2i32(f < R)
eS:
	if ho == 0 {
		goto eT
	}
	aJ = 33775632
	goto l
eU:
	if o^be|(f^R) == 0 {
		goto eV
	}
	hr = 33775640
eW:
	aJ = hr
	goto l
eT:
	if o^be|(f^R) == 0 {
		goto eX
	}
	hq = 33775640
eY:
	aJ = hq
	goto l
eQ:
	if f == R {
		goto eZ
	}
	hp = base.B2i32(R < f)
e0:
	if hp == 0 {
		goto eU
	}
	aJ = 33775632
	goto l
eR:
	ho = base.B2i32(uint64(o) < uint64(be))
	goto eS
eZ:
	hp = base.B2i32(uint64(be) < uint64(o))
	goto e0
eX:
	hq = 33775624
	goto eY
eV:
	hr = 33775624
	goto eW
dh:
	hs = 1
	goto di
dl:
	hH = b + 352
	nM = m.G0
	bx = nM - 16
	m.G0 = bx
	nN = Fn2688(m, o, f, o, f)
	a = m.M
	if nN == 0 {
		goto e1
	}
	b3 = o
	b4 = f
	bz = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+492))) = bz
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(hH))) = b3
	m.G0 = bx + 16
	hM = b + 336
	lR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	lS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	nP = m.G0
	hN = 16
	bA = nP - hN
	m.G0 = bA
	Fn2686(m, bA, lR, lS, lR, lS)
	a = m.M
	p6 = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	p7 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(hM))) = p7
	*(*int64)(unsafe.Add(a, uint32(hM)+8)) = p6
	m.G0 = bA + hN
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	v = 0
	fs = u & 9223372036854775807
	lT = 9223090561878065152
	if fs == lT {
		goto e2
	}
	hO = base.B2i32(uint64(lT) < uint64(fs))
e3:
	if hO != 0 {
		aN = 33775616
		goto n
	}
	if base.B2i32(v|E|(0|fs) == 0) == 0 {
		goto e4
	}
	aN = 33775624
n:
	lU = *(*int64)(unsafe.Add(a, uint32(aN)))
	if lU&4294967296 == 0 {
		goto e5
	}
	hT = base.I32_wrap_i64(lU)
e6:
	if hT == 0 {
		goto e7
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hU + -1
	hV = B | 32
	if hV != 97 {
		goto e8
	}
	goto X
dj:
	ht = base.B2i32(o != 0)
	goto dk
dm:
	hv = base.B2i32(o != 0)
	goto dn
do:
	hw = base.B2i32(o != 0)
	goto dp
dq:
	dU = aL
	goto dr
dy:
	hB = 33561557
	goto dz
dA:
	hC = 33561593
	goto dB
dC:
	hD = hB
	goto dD
dE:
	dX = aM
	goto dF
dK:
	hG = c
	goto dL
e1:
	hI = 0
	hJ = base.I32_wrap_i64(int64(uint64(f) >> 48))
	hK = 32767
	hL = hJ & hK
	if hL == hK {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	if hL != 0 {
		goto e9
	}
	if o|f&281474976710655 == 0 {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	lM = 16
	lN = f<<(uint(lM)%64) | int64(uint64(o)>>48)
	if lN != 0 {
		goto fa
	}
	lO = base.I64_clz(o<<(uint(lM)%64)) + 64
fb:
	by = base.I32_wrap_i64(lO)
	cu = 127
	Fn2701(m, bx, o, f, (by+1)&cu)
	a = m.M
	p4 = *(*int64)(unsafe.Add(a, uint32(bx)))
	nO = base.B2i32(uint32(by&cu) < 111)
	if uint32(by&cu) < 111 {
		goto fc
	}
	lP = 0
fd:
	p5 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	if uint32(by&cu) < 111 {
		goto fe
	}
	lQ = 0
ff:
	b3 = lP
	b4 = f&int64(-9223372036854775807-1) | lQ | 4611123068473966592
	bz = -16382 - by
	goto t
e9:
	b3 = o
	b4 = f&-9223090561878065153 | 4611123068473966592
	bz = hJ&32767 + -16382
	goto t
fa:
	lO = base.I64_clz(lN)
	goto fb
fc:
	lP = p4
	goto fd
fe:
	lQ = p5 & 281474976710655
	goto ff
an:
	cv = 0
	nR = base.B2i32(ao < cv)
	if ao < cv {
		goto fg
	}
	h0 = 6912
fh:
	D = b + 496 + h0
	dZ = D
	b5 = lV
	ft = lW
fi:
	h1 = 0
	nS = m.G0
	cw = nS - 16
	m.G0 = cw
	if b5 < 0 {
		aq = h1
		goto J
	}
	h2 = base.I32_wrap_i64(int64(uint64(b5) >> 48))
	h3 = h2 & 32767
	if uint32(h3) < 16383 {
		aq = h1
		goto J
	}
	if uint32(h3+-16415) < 4294967264 {
		aq = -1
		goto J
	}
	Fn2700(m, cw, ft, b5&281474976710655|281474976710656, (111-h2)&127)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(cw)))
	aq = nT
J:
	m.G0 = cw + 16
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aq
	h4 = b + 304
	nU = m.G0
	bC = nU - 16
	m.G0 = bC
	if aq != 0 {
		goto fj
	}
	lX = 0
	lY = lX
	lZ = lX
fk:
	*(*int64)(unsafe.Add(a, uint32(h4))) = lY
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = lZ
	m.G0 = bC + 16
	h6 = b + 288
	qc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	qd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	nV = m.G0
	h7 = 16
	bD = nV - h7
	m.G0 = bD
	Fn2686(m, bD, ft, b5, qc, qd^int64(-9223372036854775807-1))
	a = m.M
	qe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(h6))) = qf
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = qe
	m.G0 = bD + h7
	qg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	Fn2684(m, b+272, qg, qh, q, 4619810130798575616)
	a = m.M
	d0 = dZ + 4
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	fu = S & 9223372036854775807
	l5 = 9223090561878065152
	if fu == l5 {
		goto fl
	}
	h8 = base.B2i32(uint64(l5) < uint64(fu))
fm:
	if h8 != 0 {
		aO = 33775616
		goto o
	}
	if base.B2i32(q|az|(0|fu) == 0) == 0 {
		goto fn
	}
	aO = 33775624
o:
	l6 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if l6&4294967296 == 0 {
		goto fo
	}
	id = base.I32_wrap_i64(l6)
fp:
	if id != 0 {
		dZ = d0
		b5 = S
		ft = az
		goto fi
	}
	if 1 <= ao {
		goto fq
	}
	d4 = d0
	d5 = D
	d6 = ao
fr:
	if -1 < d6 {
		ac = d4
		H = d5
		goto fs
	}
	nY = base.I32_div_u_s(ap+45, int32(9))
	ik = nY + 1
	ar = d4
	aQ = d5
	il = d6
ft:
	im = 0 - il
	in = 9
	if uint32(im) < uint32(in) {
		goto fu
	}
	bG = in
fv:
	if uint32(aQ) < uint32(ar) {
		goto fw
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if nZ != 0 {
		goto fx
	}
	io = 4
fy:
	cA = ar
	d9 = io
ao:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ea = n1 + bG
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ea
	eb = aQ + d9
	if bB == 102 {
		goto fz
	}
	ec = eb
fA:
	it = 2
	if ik < (cA-ec)>>(uint(it)%32) {
		goto fB
	}
	ed = cA
fC:
	if ea < 0 {
		ar = ed
		aQ = eb
		il = ea
		goto ft
	}
	ac = ed
	H = eb
fs:
	if uint32(ac) <= uint32(H) {
		aR = 0
		goto ap
	}
	iu = (D - H) >> 2 * 9
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(iv) < 10 {
		aR = iu
		goto ap
	}
	iw = 10
	ix = iu
fD:
	iy = ix + 1
	iz = iw * 10
	if uint32(iz) <= uint32(iv) {
		iw = iz
		ix = iy
		goto fD
	}
	aR = iy
ap:
	if bB == 102 {
		goto fE
	}
	iA = aR
fF:
	n2 = base.B2i32(bB == 103)
	iB = ap - iA - base.B2i32(ap != 0)&n2
	if (ac-D)>>2*9+-9 <= iB {
		ek = ac
		I = H
		z = aR
		goto fG
	}
	if ao < cv {
		goto fH
	}
	ee = -58620
fI:
	iC = iB + 147456
	iD = 9
	iE = base.I32_div_s(iC, iD)
	iF = iE << 2
	P = b + 496 + ee + iF
	ef = iC - iE*iD
	if 7 < ef {
		as = 10
		goto aq
	}
	iG = 8 - ef
	iH = 7
	iI = iG & iH
	if uint32(ef+-1) < uint32(iH) {
		iM = 10
		goto fJ
	}
	iJ = 10
	iK = iG & -8
fK:
	eg = iJ * 100000000
	iL = iK + -8
	if iL != 0 {
		iJ = eg
		iK = iL
		goto fK
	}
	if iI == 0 {
		as = eg
		goto aq
	}
	iM = eg
fJ:
	iN = iM
	iO = iI
fL:
	iP = iN * 10
	iQ = iO + -1
	if iQ != 0 {
		iN = iP
		iO = iQ
		goto fL
	}
	as = iP
aq:
	iR = P + 4
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	iS = base.I32_div_u_s(eh, as)
	cB = eh - iS*as
	if cB != 0 {
		goto fM
	}
	if iR == ac {
		cD = H
		cE = aR
		cF = P
		goto K
	}
fM:
	if iS&1 != 0 {
		goto fN
	}
	fx = 4643211215818981376
	fy = 0
	if as != 1000000000 {
		K = fy
		bf = fx
		goto L
	}
	if uint32(P) <= uint32(H) {
		K = fy
		bf = fx
		goto L
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(P+-4))))
	if n3&1 == 0 {
		K = fy
		bf = fx
		goto L
	}
fN:
	K = 1
	bf = 4643211215818981376
L:
	if iR == ac {
		goto fO
	}
	l9 = 4611545280939032576
fP:
	iT = int32(uint32(as) >> 1)
	if cB == iT {
		goto fQ
	}
	ma = 4611545280939032576
fR:
	if uint32(cB) < uint32(iT) {
		goto fS
	}
	dd = ma
fT:
	if cr != 0 {
		F = bf
		fz = dd
		goto ar
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if n4 != 45 {
		F = bf
		fz = dd
		goto ar
	}
	mb = int64(-9223372036854775807 - 1)
	F = bf ^ mb
	fz = dd | mb
ar:
	iU = eh - cB
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	iV = b + 256
	n5 = m.G0
	iW = 16
	bH = n5 - iW
	m.G0 = bH
	Fn2686(m, bH, K, F, 0, fz)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = ql
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = qk
	m.G0 = bH + iW
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	iX = 33775616
	fA = ai & 9223372036854775807
	mc = 9223090561878065152
	if fA == mc {
		goto fU
	}
	iY = base.B2i32(uint64(mc) < uint64(fA))
fV:
	if iY != 0 {
		at = iX
		goto i
	}
	fB = F & 9223372036854775807
	md = 9223090561878065152
	if fB == md {
		goto fW
	}
	iZ = base.B2i32(uint64(md) < uint64(fB))
fX:
	if iZ != 0 {
		at = iX
		goto i
	}
	if base.B2i32(K|bg|(fB|fA) == 0) == 0 {
		goto fY
	}
	at = 33775624
i:
	me = *(*int64)(unsafe.Add(a, uint32(at)))
	if me&4294967296 == 0 {
		goto fZ
	}
	i4 = base.I32_wrap_i64(me)
f0:
	if i4 == 0 {
		cD = H
		cE = aR
		cF = P
		goto K
	}
	i5 = iU + as
	*(*int32)(unsafe.Add(a, uint32(P))) = i5
	if uint32(i5) < 1000000000 {
		bI = H
		ej = P
		goto f1
	}
	au = b + 492 + (ee + iF)
	cC = H
f2:
	*(*int32)(unsafe.Add(a, uint32(au+4))) = 0
	if uint32(cC) <= uint32(au) {
		ei = cC
		goto f3
	}
	i6 = cC + -4
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	ei = i6
f3:
	n6 = *(*int32)(unsafe.Add(a, uint32(au)))
	i7 = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if 999999999 < uint32(i7) {
		au = au + -4
		cC = ei
		goto f2
	}
	bI = ei
	ej = au + 0
f1:
	i8 = (D - bI) >> 2 * 9
	i9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(i9) < 10 {
		cD = bI
		cE = i8
		cF = ej
		goto K
	}
	ja = 10
	jb = i8
f4:
	jc = jb + 1
	jd = ja * 10
	if uint32(jd) <= uint32(i9) {
		ja = jd
		jb = jc
		goto f4
	}
	cD = bI
	cE = jc
	cF = ej
K:
	je = cF + 4
	if uint32(je) < uint32(ac) {
		goto f5
	}
	jf = ac
f6:
	ek = jf
	I = cD
	z = cE
fG:
	J = ek
	el = ek - D
f7:
	n7 = base.B2i32(uint32(J) <= uint32(I))
	if uint32(J) <= uint32(I) {
		goto f8
	}
	jg = -4
	jh = J + jg
	n8 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if n8 == 0 {
		J = jh
		el = el + jg
		goto f7
	}
f8:
	if bB == 103 {
		goto f9
	}
	t = ap
	av = B
	bL = i & 8
M:
	es = t | bL
	if es != 0 {
		goto ga
	}
	jx = 2147483646
gb:
	if jx < t {
		goto b
	}
	et = t + base.B2i32(es != 0) + 1
	ob = base.B2i32(av&-33 != 70)
	if av&-33 != 70 {
		goto gc
	}
	if et^2147483647 < z {
		goto b
	}
	jy = 0
	if jy < z {
		goto gd
	}
	jz = jy
ge:
	jK = jz
	ey = cr
gf:
	jL = jK + et
	if ab^2147483647 < jL {
		goto b
	}
	ad = jL + ab
	ez = i & 73728
	if ez != 0 {
		goto N
	}
	if c <= ad {
		goto N
	}
	aS = c - ad
	cK = 256
	od = base.B2i32(uint32(aS) < uint32(cK))
	if uint32(aS) < uint32(cK) {
		goto gg
	}
	eA = cK
gh:
	if eA == 0 {
		goto gi
	}
	base.MemoryFill(m, b+7872, int32(32), eA)
gi:
	if uint32(aS) < uint32(cK) {
		jN = aS
		goto gj
	}
	jM = aS
gk:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oe&32 != 0 {
		goto gl
	}
	of = Fn2484(m, b+7872, 256, l0)
	a = m.M
gl:
	eB = jM + -256
	if 255 < uint32(eB) {
		jM = eB
		goto gk
	}
	jN = eB
gj:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if og&32 != 0 {
		goto N
	}
	oh = Fn2484(m, b+7872, jN, l0)
	a = m.M
N:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 != 0 {
		goto gm
	}
	oj = Fn2484(m, aI, ab, l0)
	a = m.M
gm:
	if ez != 65536 {
		goto O
	}
	if c <= ad {
		goto O
	}
	aT = c - ad
	cL = 256
	ok = base.B2i32(uint32(aT) < uint32(cL))
	if uint32(aT) < uint32(cL) {
		goto gn
	}
	eC = cL
gp:
	if eC == 0 {
		goto gq
	}
	base.MemoryFill(m, b+7872, int32(48), eC)
gq:
	if uint32(aT) < uint32(cL) {
		jP = aT
		goto gr
	}
	jO = aT
gs:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ol&32 != 0 {
		goto gt
	}
	om = Fn2484(m, b+7872, 256, l0)
	a = m.M
gt:
	eD = jO + -256
	if 255 < uint32(eD) {
		jO = eD
		goto gs
	}
	jP = eD
gr:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if on&32 != 0 {
		goto O
	}
	oo = Fn2484(m, b+7872, jP, l0)
	a = m.M
O:
	if av&-33 != 70 {
		goto cm
	}
	if uint32(D) < uint32(I) {
		goto gu
	}
	cM = I
gv:
	bM = cM
gw:
	jQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if jQ == 0 {
		goto gx
	}
	cN = jQ
	bN = 8
gy:
	jR = 10
	jS = base.I32_div_u_s(cN, jR)
	op = cN - jS*jR | 48
	*(*uint8)(unsafe.Add(a, uint32(b+448+bN))) = uint8(op)
	jT = bN + -1
	if 9 < uint32(cN) {
		cN = jS
		bN = jT
		goto gy
	}
	jU = bN + 0
	jV = jU + (b + 448)
	if bM == cM {
		goto gz
	}
	if bN+1 < 2 {
		aU = jV
		goto u
	}
	eE = jU
gA:
	eF = b + 448
	jW = fK + eE
	if uint32(eF) < uint32(jW) {
		goto gB
	}
	bO = jW
gC:
	jX = eE + eF - bO
	if jX == 0 {
		aU = bO
		goto u
	}
	base.MemoryFill(m, bO, int32(48), jX)
	aU = bO
u:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if or&32 != 0 {
		goto gD
	}
	os = Fn2484(m, aU, al-aU, l0)
	a = m.M
gD:
	cO = bM + 4
	if uint32(cO) <= uint32(D) {
		bM = cO
		goto gw
	}
	if es == 0 {
		goto as
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ot&32 != 0 {
		goto as
	}
	ou = Fn2484(m, 33561767, 1, l0)
	a = m.M
as:
	if 1 <= t {
		goto gE
	}
	cQ = t
P:
	eL = 9
	kb = cQ + eL
	oy = m.G0
	bR = oy - 256
	m.G0 = bR
	if kb <= eL {
		goto at
	}
	aV = kb - eL
	cR = 256
	oz = base.B2i32(uint32(aV) < uint32(cR))
	if uint32(aV) < uint32(cR) {
		goto gF
	}
	eM = cR
gG:
	if eM == 0 {
		goto gH
	}
	base.MemoryFill(m, bR, int32(48), eM)
gH:
	if uint32(aV) < uint32(cR) {
		kd = aV
		goto gI
	}
	kc = aV
gJ:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oA&32 != 0 {
		goto gK
	}
	oB = Fn2484(m, bR, 256, l0)
	a = m.M
gK:
	eN = kc + -256
	if 255 < uint32(eN) {
		kc = eN
		goto gJ
	}
	kd = eN
gI:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oC&32 != 0 {
		goto at
	}
	oD = Fn2484(m, bR, kd, l0)
	a = m.M
at:
	m.G0 = bR + 256
	goto B
e8:
	Fn2684(m, b+320, E, u, 0, 4619285842798575616)
	a = m.M
	hY = hU + -29
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hY
	if d < 0 {
		goto gL
	}
	hZ = d
gM:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	ao = hY
	ap = hZ
	lV = p8
	lW = p9
	bB = hV
	goto an
e7:
	hW = B | 32
	if hW == 97 {
		goto X
	}
	if d < 0 {
		goto gN
	}
	hX = d
gO:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ao = nQ
	ap = hX
	lV = u
	lW = E
	bB = hW
	goto an
e2:
	hO = base.B2i32(E != v)
	goto e3
e4:
	if v&u < 0 {
		goto gP
	}
	if u == v {
		goto gQ
	}
	hP = base.B2i32(u < v)
gR:
	if hP == 0 {
		goto gS
	}
	aN = 33775632
	goto n
gT:
	if E^v|(u^v) == 0 {
		goto gU
	}
	hS = 33775640
gV:
	aN = hS
	goto n
gS:
	if E^v|(u^v) == 0 {
		goto gW
	}
	hR = 33775640
gX:
	aN = hR
	goto n
gP:
	if u == v {
		goto gY
	}
	hQ = base.B2i32(v < u)
gZ:
	if hQ == 0 {
		goto gT
	}
	aN = 33775632
	goto n
gQ:
	hP = base.B2i32(uint64(E) < uint64(v))
	goto gR
gY:
	hQ = base.B2i32(uint64(v) < uint64(E))
	goto gZ
gW:
	hR = 33775624
	goto gX
gU:
	hS = 33775624
	goto gV
e5:
	hT = 1
	goto e6
gN:
	hX = 6
	goto gO
gL:
	hZ = 6
	goto gM
fg:
	h0 = cv
	goto fh
fj:
	h5 = base.I32_clz(aq) ^ 31
	Fn2701(m, bC, base.I64_extend_i32_u(aq), 0, 112-h5)
	a = m.M
	qa = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	qb = *(*int64)(unsafe.Add(a, uint32(bC)))
	lY = qb
	lZ = base.I64_extend_i32_u(h5)<<48 + (qa ^ 281474976710656) + 4611404543450677248
	goto fk
fl:
	h8 = base.B2i32(az != q)
	goto fm
fn:
	if q&S < 0 {
		goto g0
	}
	if S == q {
		goto g1
	}
	h9 = base.B2i32(S < q)
g2:
	if h9 == 0 {
		goto g3
	}
	aO = 33775632
	goto o
g4:
	if az^q|(S^q) == 0 {
		goto g5
	}
	ic = 33775640
g6:
	aO = ic
	goto o
g3:
	if az^q|(S^q) == 0 {
		goto g7
	}
	ib = 33775640
g8:
	aO = ib
	goto o
g0:
	if S == q {
		goto g9
	}
	ia = base.B2i32(q < S)
ha:
	if ia == 0 {
		goto g4
	}
	aO = 33775632
	goto o
g1:
	h9 = base.B2i32(uint64(az) < uint64(q))
	goto g2
g9:
	ia = base.B2i32(uint64(q) < uint64(az))
	goto ha
g7:
	ib = 33775624
	goto g8
g5:
	ic = 33775624
	goto g6
fo:
	id = 1
	goto fp
fq:
	d1 = d0
	aP = D
	d2 = ao
hb:
	ie = 29
	if uint32(d2) < uint32(ie) {
		goto hc
	}
	d3 = ie
hd:
	ig = d1 + -4
	if uint32(ig) < uint32(aP) {
		bE = aP
		goto au
	}
	cx = ig
	l7 = 0
he:
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(cx))))
	fv = qi<<(uint(base.I64_extend_i32_u(d3))%64) + l7
	l8 = 1000000000
	fw = base.I64_div_u_s(fv, l8)
	qj = fv - fw*l8
	*(*uint32)(unsafe.Add(a, uint32(cx))) = uint32(qj)
	ih = cx + -4
	if uint32(aP) <= uint32(ih) {
		cx = ih
		l7 = fw
		goto he
	}
	if uint64(fv) < 1000000000 {
		bE = aP
		goto au
	}
	ii = aP + -4
	*(*uint32)(unsafe.Add(a, uint32(ii))) = uint32(fw)
	bE = ii
au:
	bF = d1
hf:
	if uint32(bF) <= uint32(bE) {
		goto hg
	}
	ij = bF + -4
	nW = *(*int32)(unsafe.Add(a, uint32(ij)))
	if nW == 0 {
		bF = ij
		goto hf
	}
hg:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cy = nX - d3
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cy
	if 0 < cy {
		d1 = bF
		aP = bE
		d2 = cy
		goto hb
	}
	d4 = bF
	d5 = bE
	d6 = cy
	goto fr
hc:
	d3 = d2
	goto hd
fu:
	bG = im
	goto fv
fw:
	ip = -1
	cz = aQ
	iq = 0
hh:
	ir = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = int32(uint32(ir)>>(uint(bG)%32)) + iq
	d7 = ir & int32(int64(ip<<(uint(bG)%32))^int64(ip)) * int32(base.Ui32(int32(1000000000))>>(uint(bG)%32))
	is = cz + 4
	if uint32(is) < uint32(ar) {
		cz = is
		iq = d7
		goto hh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if n0 != 0 {
		goto hi
	}
	d8 = 4
hj:
	if d7 == 0 {
		cA = ar
		d9 = d8
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	cA = ar + 4
	d9 = d8
	goto ao
fx:
	io = 0
	goto fy
hi:
	d8 = 0
	goto hj
fz:
	ec = D
	goto fA
fB:
	ed = ec + ik<<(uint(it)%32)
	goto fC
fE:
	iA = 0
	goto fF
fH:
	ee = -65532
	goto fI
fO:
	l9 = 4611404543450677248
	goto fP
fQ:
	ma = l9
	goto fR
fS:
	dd = 4611123068473966592
	goto fT
fU:
	iY = base.B2i32(bg != 0)
	goto fV
fW:
	iZ = base.B2i32(K != 0)
	goto fX
fY:
	if F&ai < 0 {
		goto hk
	}
	if ai == F {
		goto hl
	}
	i0 = base.B2i32(ai < F)
hm:
	if i0 == 0 {
		goto hn
	}
	at = 33775632
	goto i
ho:
	if bg^K|(ai^F) == 0 {
		goto hp
	}
	i3 = 33775640
hq:
	at = i3
	goto i
hn:
	if bg^K|(ai^F) == 0 {
		goto hr
	}
	i2 = 33775640
hs:
	at = i2
	goto i
hk:
	if ai == F {
		goto ht
	}
	i1 = base.B2i32(F < ai)
hu:
	if i1 == 0 {
		goto ho
	}
	at = 33775632
	goto i
hl:
	i0 = base.B2i32(uint64(bg) < uint64(K))
	goto hm
ht:
	i1 = base.B2i32(uint64(K) < uint64(bg))
	goto hu
hr:
	i2 = 33775624
	goto hs
hp:
	i3 = 33775624
	goto hq
fZ:
	i4 = 1
	goto f0
f5:
	jf = je
	goto f6
f9:
	ji = -1
	if ap != 0 {
		goto hv
	}
	em = 1
hw:
	jj = base.B2i32(z < em) & base.B2i32(-5 < z)
	if jj != 0 {
		goto hx
	}
	jk = ji
hy:
	bJ = jk + em
	if jj != 0 {
		goto hz
	}
	jl = -2
hA:
	cG = jl + B
	jm = i & 8
	if jm != 0 {
		t = bJ
		av = cG
		bL = jm
		goto M
	}
	jn = -9
	if uint32(J) <= uint32(I) {
		bK = jn
		goto Q
	}
	en = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if en == 0 {
		bK = jn
		goto Q
	}
	n9 = base.I32_rem_u_s(en, int32(10))
	if n9 != 0 {
		bK = 0
		goto Q
	}
	jo = 0
	jp = 10
hB:
	jq = jo + -1
	jr = jp * 10
	oa = base.I32_rem_u_s(en, jr)
	if oa == 0 {
		jo = jq
		jp = jr
		goto hB
	}
	bK = jq
Q:
	js = el >> 2 * 9
	if cG&-33 != 70 {
		goto hC
	}
	eo = 0
	jt = js + bK + -9
	if eo < jt {
		goto hD
	}
	ep = eo
hE:
	if bJ < ep {
		goto hF
	}
	ju = ep
hG:
	t = ju
	av = cG
	bL = eo
	goto M
hv:
	em = ap
	goto hw
hx:
	jk = z ^ ji
	goto hy
hz:
	jl = -1
	goto hA
hC:
	eq = 0
	jv = z + js + bK + -9
	if eq < jv {
		goto hH
	}
	er = eq
hI:
	if bJ < er {
		goto hJ
	}
	jw = er
hK:
	t = jw
	av = cG
	bL = eq
	goto M
hD:
	ep = jt
	goto hE
hF:
	ju = bJ
	goto hG
hH:
	er = jv
	goto hI
hJ:
	jw = bJ
	goto hK
ga:
	jx = 2147483645
	goto gb
gc:
	if z != 0 {
		goto hL
	}
	ev = A
	cI = A
hM:
	if 1 < A-cI {
		cJ = ev
		goto av
	}
	ew = ev + (b + 446 - cI)
	jH = cI - (b + 436) + -10
	if jH == 0 {
		cJ = ew
		goto av
	}
	base.MemoryFill(m, ew, int32(48), jH)
	cJ = ew
av:
	ex = cJ + -2
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(av)
	if z < 0 {
		goto hN
	}
	jI = 43
hO:
	*(*uint8)(unsafe.Add(a, uint32(cJ+-1))) = uint8(jI)
	jJ = A - ex
	if et^2147483647 < jJ {
		goto b
	}
	jK = jJ
	ey = ex
	goto gf
gd:
	jz = z
	goto ge
hL:
	jA = z >> 31
	cH = z ^ jA - jA
	jB = A
	jC = A
hP:
	jD = -1
	eu = jB + jD
	jE = 10
	jF = base.I32_div_u_s(cH, jE)
	oc = cH - jF*jE | 48
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(oc)
	jG = jC + jD
	if 9 < uint32(cH) {
		cH = jF
		jB = eu
		jC = jG
		goto hP
	}
	ev = eu
	cI = jG
	goto hM
hN:
	jI = 45
	goto hO
gg:
	eA = aS
	goto gh
gn:
	eC = aT
	goto gp
gu:
	cM = D
	goto gv
aw:
	oq = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oq)
	aU = fL
	goto u
gx:
	if bM != cM {
		eE = 9
		goto gA
	}
	goto aw
gz:
	if jT != 8 {
		aU = jV
		goto u
	}
	goto aw
gB:
	bO = eF
	goto gC
gE:
	if !(uint32(cO) < uint32(J)) {
		cQ = t
		goto P
	}
	bP = t
	eG = cO
hQ:
	jY = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jY != 0 {
		goto hR
	}
	j5 = al
	eH = al
hS:
	j6 = b + 448
	eI = j5 + j6 - eH
	j7 = eH - j6
	if j7 == 0 {
		eJ = eI
		goto ax
	}
	base.MemoryFill(m, eI, int32(48), j7)
	eJ = eI
ax:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ow&32 != 0 {
		goto hT
	}
	j8 = 9
	if uint32(bP) < uint32(j8) {
		goto hU
	}
	j9 = j8
hV:
	ox = Fn2484(m, eJ, j9, l0)
	a = m.M
hT:
	eK = bP + -9
	ka = eG + 4
	if uint32(J) <= uint32(ka) {
		cQ = eK
		goto P
	}
	if 9 < bP {
		bP = eK
		eG = ka
		goto hQ
	}
	cQ = eK
	goto P
hR:
	cP = jY
	jZ = al
	j0 = al
hW:
	j1 = -1
	bQ = jZ + j1
	j2 = 10
	j3 = base.I32_div_u_s(cP, j2)
	ov = cP - j3*j2 | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(ov)
	j4 = j0 + j1
	if 9 < uint32(cP) {
		cP = j3
		jZ = bQ
		j0 = j4
		goto hW
	}
	if uint32(bQ) <= uint32(b+448) {
		eJ = bQ
		goto ax
	}
	j5 = bQ
	eH = j4
	goto hS
hU:
	j9 = bP
	goto hV
gF:
	eM = aV
	goto gG
cn:
	ke = J
	goto co
cq:
	oF = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oF)
	aW = fL
	goto cs
ct:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oG&32 != 0 {
		goto hX
	}
	oH = Fn2484(m, aW, 1, l0)
	a = m.M
hX:
	eQ = aW + 1
	if bS|bL == 0 {
		aX = eQ
		goto r
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oI&32 != 0 {
		aX = eQ
		goto r
	}
	oJ = Fn2484(m, 33561767, 1, l0)
	a = m.M
	aX = eQ
	goto r
cw:
	kj = eR
	goto cx
cy:
	eU = aY
	goto cz
ce:
	eW = aZ
	goto cf
ck:
	kq = c
	goto cl
bj:
	kv = d + -27
	kw = ku
	mf = 4612530443357519872
	mg = 0
hY:
	Fn2684(m, b+240, mg, mf, 0, 4612530443357519872)
	a = m.M
	kx = kv + 1
	mh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	mi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	ky = kw + -1
	if ky != 0 {
		kv = kx
		kw = ky
		mf = mh
		mg = mi
		goto hY
	}
	kz = 0 - kx
	fC = mh
	fD = mi
	goto bk
bn:
	kG = b + 96
	o2 = m.G0
	kH = 16
	bW = o2 - kH
	m.G0 = bW
	Fn2686(m, bW, E, u, b7, b6)
	a = m.M
	qI = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	qJ = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(kG))) = qJ
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = qI
	m.G0 = bW + kH
	kI = b + 80
	qK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	o3 = m.G0
	kJ = 16
	bX = o3 - kJ
	m.G0 = bX
	Fn2686(m, bX, qK, qL, b7, b6^int64(-9223372036854775807-1))
	a = m.M
	qM = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	qN = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(kI))) = qN
	*(*int64)(unsafe.Add(a, uint32(kI)+8)) = qM
	m.G0 = bX + kJ
	qO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	qP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	fE = qO
	fF = qP
	goto Y
bo:
	o5 = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+447)) = uint8(o5)
	e0 = fK
	goto bq
br:
	kO = 45
	goto bs
bu:
	Fn2700(m, cZ, fG, bh&281474976710655|281474976710656, (111-kP)&127)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if -1 < bh {
		goto hZ
	}
	kS = 0 - kR
h0:
	aw = kS
	goto Z
hZ:
	kS = kR
	goto h0
bv:
	kU = 31
	kV = aw >> (uint(kU) % 32)
	kW = aw ^ kV - kV
	mp = 0
	kX = base.I32_clz(kW) ^ kU
	Fn2701(m, bZ, base.I64_extend_i32_u(kW), mp, 112-kX)
	a = m.M
	qQ = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	if aw < 0 {
		goto h1
	}
	mq = mp
h2:
	qR = *(*int64)(unsafe.Add(a, uint32(bZ)))
	mr = qR
	ms = base.I64_extend_i32_u(kX)<<48 + (qQ ^ 281474976710656) + 4611404543450677248 | mq
	goto bw
h1:
	mq = int64(-9223372036854775807 - 1)
	goto h2
bx:
	kZ = base.B2i32(w != r)
	goto by
bz:
	if r&p < 0 {
		goto h3
	}
	if p == r {
		goto h4
	}
	k0 = base.B2i32(p < r)
h5:
	if k0 == 0 {
		goto h6
	}
	a0 = 33775632
	goto j
h7:
	if w^r|(p^r) == 0 {
		goto h8
	}
	k3 = 33775640
h9:
	a0 = k3
	goto j
h6:
	if w^r|(p^r) == 0 {
		goto ia
	}
	k2 = 33775640
ib:
	a0 = k2
	goto j
h3:
	if p == r {
		goto ic
	}
	k1 = base.B2i32(r < p)
id:
	if k1 == 0 {
		goto h7
	}
	a0 = 33775632
	goto j
h4:
	k0 = base.B2i32(uint64(w) < uint64(r))
	goto h5
ic:
	k1 = base.B2i32(uint64(r) < uint64(w))
	goto id
ia:
	k2 = 33775624
	goto ib
h8:
	k3 = 33775624
	goto h9
bA:
	k4 = 1
	goto bB
bC:
	k6 = base.B2i32(w != x)
	goto bD
bE:
	if x&p < 0 {
		goto ie
	}
	if p == x {
		goto ig
	}
	k7 = base.B2i32(p < x)
ih:
	if k7 == 0 {
		goto ii
	}
	a1 = 33775632
	goto k
ij:
	if w^x|(p^x) == 0 {
		goto ik
	}
	la = 33775640
il:
	a1 = la
	goto k
ii:
	if w^x|(p^x) == 0 {
		goto im
	}
	k9 = 33775640
in:
	a1 = k9
	goto k
ie:
	if p == x {
		goto io
	}
	k8 = base.B2i32(x < p)
ip:
	if k8 == 0 {
		goto ij
	}
	a1 = 33775632
	goto k
ig:
	k7 = base.B2i32(uint64(w) < uint64(x))
	goto ih
io:
	k8 = base.B2i32(uint64(x) < uint64(w))
	goto ip
im:
	k9 = 33775624
	goto in
ik:
	la = 33775624
	goto il
bF:
	lb = 1
	goto bG
bH:
	le = d + 2
	goto bI
bJ:
	e4 = le
	goto bK
bL:
	e6 = a2
	goto bM
bS:
	e8 = a3
	goto bT
bZ:
	fa = ax
	goto b0
b6:
	fc = a4
	goto b7
cc:
	ln = c
	goto cd
aP:
	c5 = ag
	goto aQ
aR:
	Q = c
	goto aS
aT:
	ff = a8
	goto aU
a0:
	fh = a9
	goto a1
a6:
	fj = ba
	goto a7
bd:
	fl = bb
	goto be
}
